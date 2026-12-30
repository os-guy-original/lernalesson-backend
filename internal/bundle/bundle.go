package bundle

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"time"

	"github.com/os-guy-original/lernalesson-backend/internal/course"
)

const Format = 1

// Fixed timestamp keeps builds byte-for-byte reproducible.
var fixedTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

type Entry struct {
	Path           string `json:"path"`
	SHA256         string `json:"sha256"`
	Size           int    `json:"size"`
	CompressedSize int    `json:"compressedSize"`
	Method         string `json:"method"`
}

type Index struct {
	Format  int               `json:"format"`
	Entries []Entry           `json:"entries"`
	Units   map[string]string `json:"units"`
}

type prepared struct {
	path   string
	raw    []byte
	stored []byte
	method uint16
	entry  Entry
}

// Bytes compiles a bundle archive for c.
func Bytes(c *course.Compiled) ([]byte, error) {
	if c == nil {
		return nil, errors.New("course is nil")
	}
	if c.Manifest.Format != Format {
		return nil, fmt.Errorf("unsupported course format %d", c.Manifest.Format)
	}

	manifest, err := marshalJSON(c.Manifest)
	if err != nil {
		return nil, err
	}

	var content []prepared
	seen := map[string]bool{"manifest.json": true, "index.json": true}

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
	for _, a := range c.Assets {
		if err := add(&content, seen, a.Path, a.Content, false); err != nil {
			return nil, err
		}
	}

	index := Index{
		Format:  Format,
		Entries: make([]Entry, 0, len(content)),
		Units:   make(map[string]string, len(c.Units)),
	}
	for _, p := range content {
		index.Entries = append(index.Entries, p.entry)
	}
	for _, u := range c.Units {
		index.Units[u.ID] = u.BundlePath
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
	return buf.Bytes(), nil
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
