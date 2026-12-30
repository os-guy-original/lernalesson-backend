package bundle

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/os-guy-original/lernalesson-backend/internal/course"
)

const (
	Format       = 1
	commonPackID = "common"
)

var packIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// Fixed timestamp keeps builds byte-for-byte reproducible.
var fixedTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

type Entry struct {
	Path           string `json:"path"`
	SHA256         string `json:"sha256"`
	Size           int    `json:"size"`
	CompressedSize int    `json:"compressedSize"`
	Method         string `json:"method"`
}

type PackInfo struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
	Assets int    `json:"assets"`
}

type AssetInfo struct {
	SHA256     string `json:"sha256"`
	Size       int    `json:"size"`
	Pack       string `json:"pack"`
	Codec      string `json:"codec,omitempty"`
	DurationMs int64  `json:"durationMs,omitempty"`
}

type Index struct {
	Format  int                  `json:"format"`
	Entries []Entry              `json:"entries"`
	Units   map[string]string    `json:"units"`
	Packs   []PackInfo           `json:"packs"`
	Assets  map[string]AssetInfo `json:"assets"`
}

// Pack is one .lernpack archive. Path is relative to the bundle.
type Pack struct {
	ID     string
	Path   string
	SHA256 string
	Size   int
	Assets int
	Bytes  []byte
}

type Result struct {
	Bundle []byte
	Packs  []Pack
}

type prepared struct {
	path   string
	raw    []byte
	stored []byte
	method uint16
	entry  Entry
}

type packManifest struct {
	Format int         `json:"format"`
	ID     string      `json:"id"`
	Assets []packAsset `json:"assets"`
}

type packAsset struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
	Entry  string `json:"entry"`
}

// Build returns the core bundle and its audio packs for c.
func Build(c *course.Compiled) (*Result, error) {
	if c == nil {
		return nil, errors.New("course is nil")
	}
	if c.Manifest.Format != Format {
		return nil, fmt.Errorf("unsupported course format %d", c.Manifest.Format)
	}

	content, err := buildContent(c)
	if err != nil {
		return nil, err
	}
	packs, assets, err := buildPacks(c)
	if err != nil {
		return nil, err
	}

	index := Index{
		Format:  Format,
		Entries: make([]Entry, 0, len(content)),
		Units:   make(map[string]string, len(c.Units)),
		Packs:   make([]PackInfo, 0, len(packs)),
		Assets:  assets,
	}
	for _, p := range content {
		index.Entries = append(index.Entries, p.entry)
	}
	for _, u := range c.Units {
		index.Units[u.ID] = u.BundlePath
	}
	for _, p := range packs {
		index.Packs = append(index.Packs, PackInfo{
			ID:     p.ID,
			Path:   p.Path,
			SHA256: p.SHA256,
			Size:   p.Size,
			Assets: p.Assets,
		})
	}

	manifest, err := marshalJSON(c.Manifest)
	if err != nil {
		return nil, err
	}
	indexBytes, err := marshalJSON(index)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if err := writeEntry(zw, "manifest.json", manifest, manifest, zip.Store); err != nil {
		return nil, err
	}
	if err := writeEntry(zw, "index.json", indexBytes, indexBytes, zip.Store); err != nil {
		return nil, err
	}
	for _, p := range content {
		if err := writeEntry(zw, p.path, p.raw, p.stored, p.method); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return &Result{Bundle: buf.Bytes(), Packs: packs}, nil
}

func buildContent(c *course.Compiled) ([]prepared, error) {
	seen := map[string]bool{"manifest.json": true, "index.json": true}
	var content []prepared

	lexemes, err := jsonLines(c.Lexemes)
	if err != nil {
		return nil, err
	}
	if err := add(&content, seen, "content/lexemes.jsonl", lexemes, true); err != nil {
		return nil, err
	}
	sentences, err := jsonLines(c.Sentences)
	if err != nil {
		return nil, err
	}
	if err := add(&content, seen, "content/sentences.jsonl", sentences, true); err != nil {
		return nil, err
	}
	for _, u := range c.Units {
		if u.BundlePath == "" {
			return nil, fmt.Errorf("unit %q has no bundle path", u.ID)
		}
		data, err := marshalJSON(u)
		if err != nil {
			return nil, err
		}
		if err := add(&content, seen, u.BundlePath, data, true); err != nil {
			return nil, err
		}
	}
	for _, g := range c.Guidebooks {
		if err := add(&content, seen, g.Path, g.Content, true); err != nil {
			return nil, err
		}
	}
	return content, nil
}

func buildPacks(c *course.Compiled) ([]Pack, map[string]AssetInfo, error) {
	audioByItem := make(map[string]string, len(c.Lexemes)+len(c.Sentences))
	for _, lx := range c.Lexemes {
		if lx.Audio != "" {
			audioByItem[lx.ID] = lx.Audio
		}
	}
	for _, sn := range c.Sentences {
		if sn.Audio != "" {
			audioByItem[sn.ID] = sn.Audio
		}
	}

	assetData := make(map[string][]byte, len(c.Assets))
	assetKeys := make([]string, 0, len(c.Assets))
	for _, a := range c.Assets {
		if err := validateAssetPath(a.Path); err != nil {
			return nil, nil, err
		}
		if _, dup := assetData[a.Path]; dup {
			return nil, nil, fmt.Errorf("duplicate asset %q", a.Path)
		}
		assetData[a.Path] = a.Content
		assetKeys = append(assetKeys, a.Path)
	}
	for id, key := range audioByItem {
		if _, ok := assetData[key]; !ok {
			return nil, nil, fmt.Errorf("item %q references missing asset %q", id, key)
		}
	}

	unitPacks := make(map[string]string, len(c.Units))
	usedPackIDs := make(map[string]string, len(c.Units))
	for _, u := range c.Units {
		if u.BundlePath == "" {
			return nil, nil, fmt.Errorf("unit %q has no bundle path", u.ID)
		}
		base := path.Base(u.BundlePath)
		stem := strings.TrimSuffix(base, path.Ext(base))
		if !packIDPattern.MatchString(stem) {
			return nil, nil, fmt.Errorf("unit %q has invalid bundle path %q", u.ID, u.BundlePath)
		}
		if prev, dup := usedPackIDs[stem]; dup {
			return nil, nil, fmt.Errorf("units %q and %q share pack id %q", prev, u.ID, stem)
		}
		usedPackIDs[stem] = u.ID
		unitPacks[u.ID] = stem
	}
	if owner, reserved := usedPackIDs[commonPackID]; reserved {
		return nil, nil, fmt.Errorf("unit %q uses reserved pack id %q", owner, commonPackID)
	}

	type packDef struct {
		id     string
		assets []string
	}
	defs := make(map[string]*packDef)
	var order []string
	ensure := func(id string) *packDef {
		if d, ok := defs[id]; ok {
			return d
		}
		d := &packDef{id: id}
		defs[id] = d
		order = append(order, id)
		return d
	}

	assigned := map[string]bool{}
	for _, u := range c.Units {
		packID := unitPacks[u.ID]
		for _, lesson := range u.Lessons {
			for _, id := range lesson.Introduces {
				key, ok := audioByItem[id]
				if !ok || assigned[key] {
					continue
				}
				assigned[key] = true
				d := ensure(packID)
				d.assets = append(d.assets, key)
			}
		}
	}

	var rest []string
	for _, key := range assetKeys {
		if !assigned[key] {
			rest = append(rest, key)
		}
	}
	sort.Strings(rest)
	if len(rest) > 0 {
		d := ensure(commonPackID)
		d.assets = append(d.assets, rest...)
	}

	packs := make([]Pack, 0, len(order))
	assets := make(map[string]AssetInfo, len(assetKeys))
	for _, id := range order {
		pack, infos, err := buildPack(id, defs[id].assets, assetData)
		if err != nil {
			return nil, nil, err
		}
		for key, info := range infos {
			assets[key] = info
		}
		packs = append(packs, pack)
	}
	return packs, assets, nil
}

func buildPack(id string, assetKeys []string, assetData map[string][]byte) (Pack, map[string]AssetInfo, error) {
	sorted := append([]string(nil), assetKeys...)
	sort.Strings(sorted)

	blobs := map[string][]byte{}
	packAssets := make([]packAsset, 0, len(sorted))
	infos := make(map[string]AssetInfo, len(sorted))
	for _, key := range sorted {
		data := assetData[key]
		sum := sha256.Sum256(data)
		hexSum := hex.EncodeToString(sum[:])
		entry := "blobs/" + hexSum + strings.ToLower(path.Ext(key))
		packAssets = append(packAssets, packAsset{
			Path:   key,
			SHA256: hexSum,
			Size:   len(data),
			Entry:  entry,
		})
		if _, ok := blobs[entry]; !ok {
			blobs[entry] = data
		}
		infos[key] = AssetInfo{
			SHA256:     hexSum,
			Size:       len(data),
			Pack:       id,
			Codec:      codecFor(key),
			DurationMs: mediaDurationMs(key, data),
		}
	}

	manifestBytes, err := marshalJSON(packManifest{Format: Format, ID: id, Assets: packAssets})
	if err != nil {
		return Pack{}, nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if err := writeEntry(zw, "pack.json", manifestBytes, manifestBytes, zip.Store); err != nil {
		return Pack{}, nil, err
	}
	blobNames := make([]string, 0, len(blobs))
	for name := range blobs {
		blobNames = append(blobNames, name)
	}
	sort.Strings(blobNames)
	for _, name := range blobNames {
		data := blobs[name]
		if err := writeEntry(zw, name, data, data, zip.Store); err != nil {
			return Pack{}, nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return Pack{}, nil, err
	}

	data := buf.Bytes()
	sum := sha256.Sum256(data)
	return Pack{
		ID:     id,
		Path:   "packs/" + id + ".lernpack",
		SHA256: hex.EncodeToString(sum[:]),
		Size:   len(data),
		Assets: len(sorted),
		Bytes:  data,
	}, infos, nil
}

func codecFor(key string) string {
	switch ext := strings.ToLower(strings.TrimPrefix(path.Ext(key), ".")); ext {
	case "opus", "ogg", "wav", "mp3", "m4a", "aac", "flac", "png", "jpg", "jpeg", "webp", "svg":
		return ext
	}
	return ""
}

func mediaDurationMs(key string, data []byte) int64 {
	switch codecFor(key) {
	case "opus":
		if ms, ok := oggOpusDuration(data); ok {
			return ms
		}
	case "wav":
		if ms, ok := wavDuration(data); ok {
			return ms
		}
	}
	return 0
}

// oggOpusDuration reads the final granule position minus the pre-skip from an Ogg Opus stream.
func oggOpusDuration(data []byte) (int64, bool) {
	const rate = 48000
	var preSkip uint16
	var lastGranule int64 = -1
	haveHead := false
	for off := 0; off+27 <= len(data); {
		if string(data[off:off+4]) != "OggS" {
			return 0, false
		}
		granule := int64(binary.LittleEndian.Uint64(data[off+6 : off+14]))
		nseg := int(data[off+26])
		hdrEnd := off + 27 + nseg
		if hdrEnd > len(data) {
			return 0, false
		}
		bodyLen := 0
		for _, b := range data[off+27 : hdrEnd] {
			bodyLen += int(b)
		}
		end := hdrEnd + bodyLen
		if end > len(data) {
			return 0, false
		}
		body := data[hdrEnd:end]
		if !haveHead && len(body) >= 12 && string(body[:8]) == "OpusHead" {
			preSkip = binary.LittleEndian.Uint16(body[10:12])
			haveHead = true
		}
		if granule >= 0 {
			lastGranule = granule
		}
		off = end
	}
	if !haveHead || lastGranule <= int64(preSkip) {
		return 0, false
	}
	samples := lastGranule - int64(preSkip)
	return (samples*1000 + rate/2) / rate, true
}

// wavDuration reads the data chunk size and byte rate from a RIFF WAVE header.
func wavDuration(data []byte) (int64, bool) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return 0, false
	}
	var byteRate, dataSize uint32
	haveFmt, haveData := false, false
	for off := 12; off+8 <= len(data); {
		id := string(data[off : off+4])
		size := binary.LittleEndian.Uint32(data[off+4 : off+8])
		body := off + 8
		if uint64(body)+uint64(size) > uint64(len(data)) {
			return 0, false
		}
		switch id {
		case "fmt ":
			if size >= 12 {
				byteRate = binary.LittleEndian.Uint32(data[body+8 : body+12])
				haveFmt = byteRate > 0
			}
		case "data":
			dataSize = size
			haveData = true
		}
		off = body + int(size) + int(size&1)
	}
	if !haveFmt || !haveData || dataSize == 0 {
		return 0, false
	}
	return (int64(dataSize)*1000 + int64(byteRate)/2) / int64(byteRate), true
}

func validateAssetPath(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return fmt.Errorf("invalid asset path %q", p)
	}
	clean := path.Clean(p)
	if clean != p || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("invalid asset path %q", p)
	}
	return nil
}

func add(content *[]prepared, seen map[string]bool, path string, raw []byte, compress bool) error {
	if path == "" {
		return errors.New("bundle entry path is empty")
	}
	if seen[path] {
		return fmt.Errorf("duplicate bundle entry %q", path)
	}
	seen[path] = true

	sum := sha256.Sum256(raw)
	p := prepared{
		path:   path,
		raw:    raw,
		method: zip.Store,
		entry: Entry{
			Path:   path,
			SHA256: hex.EncodeToString(sum[:]),
			Size:   len(raw),
			Method: "store",
		},
	}
	if compress {
		var zbuf bytes.Buffer
		fw, err := flate.NewWriter(&zbuf, flate.DefaultCompression)
		if err != nil {
			return err
		}
		if _, err := fw.Write(raw); err != nil {
			return err
		}
		if err := fw.Close(); err != nil {
			return err
		}
		p.stored = zbuf.Bytes()
		p.method = zip.Deflate
		p.entry.Method = "deflate"
	} else {
		p.stored = raw
	}
	p.entry.CompressedSize = len(p.stored)
	*content = append(*content, p)
	return nil
}

func writeEntry(zw *zip.Writer, name string, raw, stored []byte, method uint16) error {
	fh := &zip.FileHeader{
		Name:               name,
		Method:             method,
		Flags:              0,
		ReaderVersion:      20,
		CreatorVersion:     20,
		CRC32:              crc32.ChecksumIEEE(raw),
		CompressedSize64:   uint64(len(stored)),
		UncompressedSize64: uint64(len(raw)),
		Modified:           fixedTime,
		ModifiedDate:       33,
		ModifiedTime:       0,
	}
	w, err := zw.CreateRaw(fh)
	if err != nil {
		return err
	}
	_, err = w.Write(stored)
	return err
}

func marshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func jsonLines[T any](items []T) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, it := range items {
		if err := enc.Encode(it); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}
