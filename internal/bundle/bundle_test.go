package bundle

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/os-guy-original/lernalesson-backend/internal/course"
)

func buildExample(t *testing.T) (*Result, *course.Compiled) {
	t.Helper()
	c, err := course.Compile("../../examples/es-from-en")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	res, err := Build(c)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return res, c
}

func TestBuildExample(t *testing.T) {
	res, c := buildExample(t)
	names, files := readZip(t, res.Bundle)

	wantNames := []string{
		"manifest.json",
		"index.json",
		"content/lexemes.jsonl",
		"content/sentences.jsonl",
		"content/units/a1-u1-food.json",
		"content/guidebook/food.md",
	}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("zip names = %v, want %v", names, wantNames)
	}
	for _, name := range names {
		if strings.HasPrefix(name, "assets/") {
			t.Fatalf("content bundle must not embed %s", name)
		}
	}

	for _, name := range []string{"manifest.json", "index.json"} {
		if files[name].Method != zip.Store {
			t.Fatalf("%s method = %d, want Store", name, files[name].Method)
		}
	}

	var m course.Manifest
	if err := json.Unmarshal(readZipFile(t, files["manifest.json"]), &m); err != nil {
		t.Fatalf("manifest json: %v", err)
	}
	if m.Format != 1 || m.ID != "es-from-en" || m.Name != "Spanish" || m.Target != "es" || m.Base != "en" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if m.Version != "0.1.0" || m.License != "CC-BY-SA-4.0" {
		t.Fatalf("unexpected manifest version/license: %+v", m)
	}

	var idx Index
	if err := json.Unmarshal(readZipFile(t, files["index.json"]), &idx); err != nil {
		t.Fatalf("index json: %v", err)
	}
	if idx.Format != 1 {
		t.Fatalf("index format = %d", idx.Format)
	}
	if got, want := len(idx.Entries), len(wantNames)-2; got != want {
		t.Fatalf("index entries = %d, want %d", got, want)
	}
	if got, want := idx.Units, map[string]string{"es-from-en/a1/u1-food": "content/units/a1-u1-food.json"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("index units = %v, want %v", got, want)
	}

	for i, e := range idx.Entries {
		if want := wantNames[i+2]; e.Path != want {
			t.Fatalf("entry %d path = %q, want %q", i, e.Path, want)
		}
		f, ok := files[e.Path]
		if !ok {
			t.Fatalf("entry %q missing from zip", e.Path)
		}
		raw := readZipFile(t, f)
		sum := sha256.Sum256(raw)
		if e.SHA256 != hex.EncodeToString(sum[:]) {
			t.Fatalf("%s sha256 = %s, want %x", e.Path, e.SHA256, sum)
		}
		if e.Size != len(raw) {
			t.Fatalf("%s size = %d, want %d", e.Path, e.Size, len(raw))
		}
		if int(f.CompressedSize64) != e.CompressedSize {
			t.Fatalf("%s compressedSize = %d, zip says %d", e.Path, e.CompressedSize, f.CompressedSize64)
		}
		off, err := f.DataOffset()
		if err != nil {
			t.Fatalf("%s DataOffset: %v", e.Path, err)
		}
		if off+int64(e.CompressedSize) > int64(len(res.Bundle)) {
			t.Fatalf("%s data range %d+%d exceeds bundle size %d", e.Path, off, e.CompressedSize, len(res.Bundle))
		}
		switch e.Method {
		case "store":
			if f.Method != zip.Store {
				t.Fatalf("%s method = %d, want Store", e.Path, f.Method)
			}
			if e.CompressedSize != e.Size {
				t.Fatalf("%s store compressedSize %d != size %d", e.Path, e.CompressedSize, e.Size)
			}
			if got := res.Bundle[off : off+int64(e.CompressedSize)]; !bytes.Equal(got, raw) {
				t.Fatalf("%s stored bytes are not readable at offset", e.Path)
			}
		case "deflate":
			if f.Method != zip.Deflate {
				t.Fatalf("%s method = %d, want Deflate", e.Path, f.Method)
			}
		default:
			t.Fatalf("%s has unknown method %q", e.Path, e.Method)
		}
	}

	if len(res.Packs) != 1 {
		t.Fatalf("got %d packs, want 1", len(res.Packs))
	}
	pack := res.Packs[0]
	packSum := sha256.Sum256(pack.Bytes)
	if pack.SHA256 != hex.EncodeToString(packSum[:]) || pack.Size != len(pack.Bytes) {
		t.Fatalf("pack hash/size does not match its bytes: %+v", pack)
	}
	wantPack := PackInfo{
		ID:     "a1-u1-food",
		Path:   "packs/a1-u1-food.lernpack",
		SHA256: pack.SHA256,
		Size:   len(pack.Bytes),
		Assets: 4,
	}
	if len(idx.Packs) != 1 || idx.Packs[0] != wantPack {
		t.Fatalf("index packs = %+v, want [%+v]", idx.Packs, wantPack)
	}

	contents := assetContents(c)
	wantAssetKeys := []string{"audio/es/0001.opus", "audio/es/agua.opus", "audio/es/casa.opus", "audio/es/pan.opus"}
	if len(idx.Assets) != len(wantAssetKeys) {
		t.Fatalf("index assets = %v, want %d entries", idx.Assets, len(wantAssetKeys))
	}
	for _, key := range wantAssetKeys {
		info, ok := idx.Assets[key]
		if !ok {
			t.Fatalf("index assets missing %q", key)
		}
		sum := sha256.Sum256(contents[key])
		want := AssetInfo{
			SHA256:     hex.EncodeToString(sum[:]),
			Size:       len(contents[key]),
			Pack:       "a1-u1-food",
			Codec:      "opus",
			DurationMs: 150,
		}
		if info != want {
			t.Fatalf("index asset %q = %+v, want %+v", key, info, want)
		}
	}

	var unit course.Unit
	if err := json.Unmarshal(readZipFile(t, files["content/units/a1-u1-food.json"]), &unit); err != nil {
		t.Fatalf("unit json: %v", err)
	}
	if unit.ID != "es-from-en/a1/u1-food" || len(unit.Lessons) != 2 || unit.Guidebook != "content/guidebook/food.md" {
		t.Fatalf("unexpected unit json: %+v", unit)
	}
	if unit.BundlePath != "" {
		t.Fatalf("BundlePath should not be serialized, got %q", unit.BundlePath)
	}

	var lexemes []course.Lexeme
	sc := bufio.NewScanner(bytes.NewReader(readZipFile(t, files["content/lexemes.jsonl"])))
	for sc.Scan() {
		var lx course.Lexeme
		if err := json.Unmarshal(sc.Bytes(), &lx); err != nil {
			t.Fatalf("lexeme line: %v", err)
		}
		lexemes = append(lexemes, lx)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	var lexemeIDs, lexemeAudio []string
	for _, lx := range lexemes {
		lexemeIDs = append(lexemeIDs, lx.ID)
		lexemeAudio = append(lexemeAudio, lx.Audio)
	}
	wantIDs := []string{"lex.es.casa", "lex.es.pan", "lex.es.agua", "lex.es.bueno"}
	if !reflect.DeepEqual(lexemeIDs, wantIDs) {
		t.Fatalf("lexeme ids = %v, want %v", lexemeIDs, wantIDs)
	}
	wantAudio := []string{"audio/es/casa.opus", "audio/es/pan.opus", "audio/es/agua.opus", ""}
	if !reflect.DeepEqual(lexemeAudio, wantAudio) {
		t.Fatalf("lexeme audio = %v, want %v", lexemeAudio, wantAudio)
	}

	var sentences []course.Sentence
	sc = bufio.NewScanner(bytes.NewReader(readZipFile(t, files["content/sentences.jsonl"])))
	for sc.Scan() {
		var sn course.Sentence
		if err := json.Unmarshal(sc.Bytes(), &sn); err != nil {
			t.Fatalf("sentence line: %v", err)
		}
		sentences = append(sentences, sn)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(sentences) != 3 || sentences[0].Audio != "audio/es/0001.opus" || sentences[1].Audio != "" {
		t.Fatalf("unexpected sentence audio: %+v", sentences)
	}

	gotGuidebook := string(readZipFile(t, files["content/guidebook/food.md"]))
	wantGuidebook := string(c.Guidebooks[0].Content)
	if gotGuidebook != wantGuidebook {
		t.Fatal("guidebook content changed in bundle")
	}
}

func TestExamplePack(t *testing.T) {
	res, c := buildExample(t)
	if len(res.Packs) != 1 {
		t.Fatalf("got %d packs, want 1", len(res.Packs))
	}
	p := res.Packs[0]
	if p.ID != "a1-u1-food" || p.Path != "packs/a1-u1-food.lernpack" || p.Assets != 4 {
		t.Fatalf("unexpected pack metadata: id=%q path=%q assets=%d", p.ID, p.Path, p.Assets)
	}

	names, files := readZip(t, p.Bytes)
	if len(names) == 0 || names[0] != "pack.json" {
		t.Fatalf("pack first entry = %v, want pack.json", names)
	}
	if files["pack.json"].Method != zip.Store {
		t.Fatal("pack.json must be stored")
	}

	var pm packManifest
	if err := json.Unmarshal(readZipFile(t, files["pack.json"]), &pm); err != nil {
		t.Fatalf("pack.json: %v", err)
	}
	if pm.Format != 1 || pm.ID != "a1-u1-food" {
		t.Fatalf("unexpected pack.json header: %+v", pm)
	}

	contents := assetContents(c)
	wantPaths := []string{"audio/es/0001.opus", "audio/es/agua.opus", "audio/es/casa.opus", "audio/es/pan.opus"}
	if len(pm.Assets) != len(wantPaths) {
		t.Fatalf("pack.json has %d assets, want %d", len(pm.Assets), len(wantPaths))
	}
	var wantBlobs []string
	for i, a := range pm.Assets {
		if a.Path != wantPaths[i] {
			t.Fatalf("pack asset %d path = %q, want %q", i, a.Path, wantPaths[i])
		}
		sum := sha256.Sum256(contents[a.Path])
		wantSum := hex.EncodeToString(sum[:])
		if a.SHA256 != wantSum || a.Size != len(contents[a.Path]) {
			t.Fatalf("pack asset %q hash/size mismatch: %+v", a.Path, a)
		}
		if want := "blobs/" + wantSum + ".opus"; a.Entry != want {
			t.Fatalf("pack asset %q entry = %q, want %q", a.Path, a.Entry, want)
		}
		f, ok := files[a.Entry]
		if !ok {
			t.Fatalf("pack blob %q missing", a.Entry)
		}
		if f.Method != zip.Store {
			t.Fatalf("%s method = %d, want Store", a.Entry, f.Method)
		}
		if got := readZipFile(t, f); !bytes.Equal(got, contents[a.Path]) {
			t.Fatalf("%s content differs from source asset", a.Entry)
		}
		wantBlobs = append(wantBlobs, a.Entry)
	}
	sort.Strings(wantBlobs)
	wantNames := append([]string{"pack.json"}, wantBlobs...)
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("pack entries = %v, want %v", names, wantNames)
	}
}

func TestBuildSpanishA1Packs(t *testing.T) {
	c, err := course.Compile("../../examples/es-a1")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	res, err := Build(c)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_, files := readZip(t, res.Bundle)
	var idx Index
	if err := json.Unmarshal(readZipFile(t, files["index.json"]), &idx); err != nil {
		t.Fatalf("index json: %v", err)
	}

	wantPackIDs := []string{"a1-u1", "a1-u2", "a1-u3", "a1-u4", "a1-u5", "a1-u6", "a1-u7", "a1-u8"}
	if len(idx.Packs) != len(wantPackIDs) {
		t.Fatalf("got %d packs, want %d: %+v", len(idx.Packs), len(wantPackIDs), idx.Packs)
	}
	for i, want := range wantPackIDs {
		if idx.Packs[i].ID != want {
			t.Fatalf("pack %d id = %q, want %q", i, idx.Packs[i].ID, want)
		}
	}
	if len(idx.Assets) != 761 {
		t.Fatalf("got %d assets, want 761", len(idx.Assets))
	}
	for _, lx := range c.Lexemes {
		if lx.Audio == "" {
			t.Fatalf("lexeme %q has no audio", lx.ID)
		}
		if _, ok := idx.Assets[lx.Audio]; !ok {
			t.Fatalf("lexeme %q audio %q missing from index", lx.ID, lx.Audio)
		}
	}
	for _, sn := range c.Sentences {
		if sn.Audio == "" {
			t.Fatalf("sentence %q has no audio", sn.ID)
		}
		if _, ok := idx.Assets[sn.Audio]; !ok {
			t.Fatalf("sentence %q audio %q missing from index", sn.ID, sn.Audio)
		}
	}
	for key, info := range idx.Assets {
		if info.Pack == commonPackID {
			t.Fatalf("asset %q fell into the common pack", key)
		}
		if info.Codec != "opus" || info.DurationMs <= 0 || info.Size <= 0 {
			t.Fatalf("asset %q has unexpected metadata: %+v", key, info)
		}
	}
	if len(res.Packs) != len(wantPackIDs) {
		t.Fatalf("result packs = %d, want %d", len(res.Packs), len(wantPackIDs))
	}
}

func TestPackAssignmentAndDedupe(t *testing.T) {
	res, err := Build(syntheticCourse())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	var idx Index
	_, files := readZip(t, res.Bundle)
	if err := json.Unmarshal(readZipFile(t, files["index.json"]), &idx); err != nil {
		t.Fatalf("index json: %v", err)
	}
	for _, e := range idx.Entries {
		if strings.HasPrefix(e.Path, "assets/") || strings.HasPrefix(e.Path, "packs/") {
			t.Fatalf("content bundle includes media entry %q", e.Path)
		}
	}

	var packIDs []string
	for _, p := range idx.Packs {
		packIDs = append(packIDs, p.ID)
	}
	if want := []string{"u1", "u2", "common"}; !reflect.DeepEqual(packIDs, want) {
		t.Fatalf("pack order = %v, want %v", packIDs, want)
	}

	wantAssetPacks := map[string]string{
		"audio/a.opus":            "u1",
		"audio/a-copy.opus":       "u1",
		"audio/shared.opus":       "u1",
		"audio/b.opus":            "u2",
		"audio/s.opus":            "u2",
		"audio/never.opus":        "common",
		"audio/orphan-item.opus":  "common",
		"audio/unreferenced.opus": "common",
	}
	if len(idx.Assets) != len(wantAssetPacks) {
		t.Fatalf("index assets = %v", idx.Assets)
	}
	for key, packID := range wantAssetPacks {
		info, ok := idx.Assets[key]
		if !ok {
			t.Fatalf("index assets missing %q", key)
		}
		if info.Pack != packID {
			t.Fatalf("asset %q pack = %q, want %q", key, info.Pack, packID)
		}
		if info.Codec != "opus" {
			t.Fatalf("asset %q codec = %q, want opus", key, info.Codec)
		}
	}

	byID := map[string]Pack{}
	for _, p := range res.Packs {
		byID[p.ID] = p
		if info := idx.Packs[indexOfPack(t, idx.Packs, p.ID)]; info.Path != p.Path || info.SHA256 != p.SHA256 || info.Size != p.Size || info.Assets != p.Assets {
			t.Fatalf("index pack info %+v does not match pack %+v", info, p)
		}
	}
	if len(byID) != 3 {
		t.Fatalf("got %d packs, want 3", len(byID))
	}

	tests := []struct {
		id        string
		assets    []string
		blobCount int
	}{
		{id: "u1", assets: []string{"audio/a-copy.opus", "audio/a.opus", "audio/shared.opus"}, blobCount: 2},
		{id: "u2", assets: []string{"audio/b.opus", "audio/s.opus"}, blobCount: 2},
		{id: "common", assets: []string{"audio/never.opus", "audio/orphan-item.opus", "audio/unreferenced.opus"}, blobCount: 3},
	}
	for _, tt := range tests {
		p, ok := byID[tt.id]
		if !ok {
			t.Fatalf("pack %q missing", tt.id)
		}
		if p.Assets != len(tt.assets) {
			t.Fatalf("pack %q assets = %d, want %d", tt.id, p.Assets, len(tt.assets))
		}
		names, files := readZip(t, p.Bytes)
		if got, want := len(names), 1+tt.blobCount; got != want {
			t.Fatalf("pack %q entries = %v, want %d entries", tt.id, names, want)
		}
		if names[0] != "pack.json" {
			t.Fatalf("pack %q first entry = %q", tt.id, names[0])
		}
		for _, name := range names {
			if files[name].Method != zip.Store {
				t.Fatalf("pack %q entry %q is not stored", tt.id, name)
			}
		}

		var pm packManifest
		if err := json.Unmarshal(readZipFile(t, files["pack.json"]), &pm); err != nil {
			t.Fatalf("pack %q pack.json: %v", tt.id, err)
		}
		var gotAssets []string
		for _, a := range pm.Assets {
			gotAssets = append(gotAssets, a.Path)
		}
		if !reflect.DeepEqual(gotAssets, tt.assets) {
			t.Fatalf("pack %q assets = %v, want %v", tt.id, gotAssets, tt.assets)
		}
	}

	u1 := byID["u1"]
	_, u1Files := readZip(t, u1.Bytes)
	var u1Manifest packManifest
	if err := json.Unmarshal(readZipFile(t, u1Files["pack.json"]), &u1Manifest); err != nil {
		t.Fatalf("u1 pack.json: %v", err)
	}
	if u1Manifest.Assets[0].Entry != u1Manifest.Assets[1].Entry {
		t.Fatalf("identical assets in u1 should share a blob: %q vs %q", u1Manifest.Assets[0].Entry, u1Manifest.Assets[1].Entry)
	}
}

func TestBuildWithoutAssets(t *testing.T) {
	c := &course.Compiled{
		Manifest: course.Manifest{Format: 1},
		Units: []course.Unit{{
			ID:         "u1",
			BundlePath: "content/units/u1.json",
			Lessons:    []course.Lesson{{ID: "u1/l1"}},
		}},
	}
	res, err := Build(c)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(res.Packs) != 0 {
		t.Fatalf("got %d packs, want 0", len(res.Packs))
	}

	_, files := readZip(t, res.Bundle)
	raw := readZipFile(t, files["index.json"])
	var idx Index
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("index json: %v", err)
	}
	if idx.Packs == nil || len(idx.Packs) != 0 {
		t.Fatalf("index packs = %#v, want empty list", idx.Packs)
	}
	if idx.Assets == nil || len(idx.Assets) != 0 {
		t.Fatalf("index assets = %#v, want empty object", idx.Assets)
	}
	if !bytes.Contains(raw, []byte(`"packs": []`)) || !bytes.Contains(raw, []byte(`"assets": {}`)) {
		t.Fatalf("index JSON should contain empty packs and assets collections:\n%s", raw)
	}
}

func TestDeterministic(t *testing.T) {
	a, _ := buildExample(t)
	b, _ := buildExample(t)
	compareResults(t, a, b)

	c1, c2 := syntheticCourse(), syntheticCourse()
	r1, err := Build(c1)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	r2, err := Build(c2)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	compareResults(t, r1, r2)
}

func TestBuildErrors(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("expected error for nil course")
	}

	tests := []struct {
		name    string
		mutate  func(*course.Compiled)
		wantErr string
	}{
		{
			name:    "unsupported format",
			mutate:  func(c *course.Compiled) { c.Manifest.Format = 99 },
			wantErr: "unsupported course format",
		},
		{
			name:    "missing audio asset",
			mutate:  func(c *course.Compiled) { c.Lexemes[0].Audio = "audio/missing.opus" },
			wantErr: "missing asset",
		},
		{
			name: "duplicate asset path",
			mutate: func(c *course.Compiled) {
				c.Assets = append(c.Assets, course.Asset{Path: "audio/a.opus", Content: []byte("y")})
			},
			wantErr: "duplicate asset",
		},
		{
			name: "invalid asset path",
			mutate: func(c *course.Compiled) {
				c.Assets[0].Path = "../escape.opus"
				c.Lexemes[0].Audio = ""
			},
			wantErr: "invalid asset path",
		},
		{
			name:    "unit without bundle path",
			mutate:  func(c *course.Compiled) { c.Units[0].BundlePath = "" },
			wantErr: "no bundle path",
		},
		{
			name:    "unit with invalid bundle path",
			mutate:  func(c *course.Compiled) { c.Units[0].BundlePath = "content/units/BAD.json" },
			wantErr: "invalid bundle path",
		},
		{
			name:    "reserved pack id",
			mutate:  func(c *course.Compiled) { c.Units[0].BundlePath = "content/units/common.json" },
			wantErr: "reserved pack id",
		},
		{
			name: "duplicate pack id",
			mutate: func(c *course.Compiled) {
				c.Units = append(c.Units, course.Unit{
					ID:         "u2",
					BundlePath: "other/u1.json",
					Lessons:    []course.Lesson{{ID: "u2/l1", Introduces: []string{"lex.a"}}},
				})
			},
			wantErr: "share pack id",
		},
		{
			name: "duplicate content path",
			mutate: func(c *course.Compiled) {
				c.Guidebooks = []course.File{{Path: "content/lexemes.jsonl", Content: []byte("x")}}
			},
			wantErr: "duplicate bundle entry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := errorBaseCourse()
			tt.mutate(c)
			_, err := Build(c)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestMediaMetadata(t *testing.T) {
	if got := codecFor("audio/es/casa.opus"); got != "opus" {
		t.Fatalf("codecFor opus = %q", got)
	}
	if got := codecFor("docs/notes.txt"); got != "" {
		t.Fatalf("codecFor txt = %q, want empty", got)
	}

	wav := makeWAV(16000, 24000)
	if got := mediaDurationMs("audio/word.wav", wav); got != 1500 {
		t.Fatalf("wav duration = %d ms, want 1500", got)
	}
	if got := mediaDurationMs("audio/word.opus", []byte("not ogg")); got != 0 {
		t.Fatalf("bad opus duration = %d, want 0", got)
	}
	if got := mediaDurationMs("audio/word.wav", []byte("not wav")); got != 0 {
		t.Fatalf("bad wav duration = %d, want 0", got)
	}
}

func syntheticCourse() *course.Compiled {
	return &course.Compiled{
		Manifest: course.Manifest{Format: 1},
		Lexemes: []course.Lexeme{
			{ID: "lex.a", Audio: "audio/a.opus"},
			{ID: "lex.a2", Audio: "audio/a-copy.opus"},
			{ID: "lex.b", Audio: "audio/b.opus"},
			{ID: "lex.c", Audio: "audio/shared.opus"},
			{ID: "lex.d", Audio: "audio/never.opus"},
			{ID: "lex.e", Audio: "audio/orphan-item.opus"},
			{ID: "lex.f"},
		},
		Sentences: []course.Sentence{{ID: "sent.a", Audio: "audio/s.opus"}},
		Units: []course.Unit{
			{
				ID:         "u1",
				BundlePath: "content/units/u1.json",
				Lessons:    []course.Lesson{{ID: "u1/l1", Introduces: []string{"lex.a", "lex.a2", "lex.c"}}},
			},
			{
				ID:         "u2",
				BundlePath: "content/units/u2.json",
				Lessons: []course.Lesson{
					{ID: "u2/l1", Introduces: []string{"lex.b", "lex.c", "lex.a"}},
					{ID: "u2/l2", Introduces: []string{"sent.a"}},
				},
			},
			{
				ID:         "u3",
				BundlePath: "content/units/u3.json",
				Lessons:    []course.Lesson{{ID: "u3/l1", Introduces: []string{"lex.f"}}},
			},
		},
		Assets: []course.Asset{
			{Path: "audio/a.opus", Content: []byte("duplicate-content")},
			{Path: "audio/a-copy.opus", Content: []byte("duplicate-content")},
			{Path: "audio/b.opus", Content: []byte("b-content")},
			{Path: "audio/shared.opus", Content: []byte("shared-content")},
			{Path: "audio/s.opus", Content: []byte("sentence-content")},
			{Path: "audio/never.opus", Content: []byte("never-introduced")},
			{Path: "audio/orphan-item.opus", Content: []byte("orphan-item")},
			{Path: "audio/unreferenced.opus", Content: []byte("unreferenced")},
		},
	}
}

func errorBaseCourse() *course.Compiled {
	return &course.Compiled{
		Manifest: course.Manifest{Format: 1},
		Lexemes:  []course.Lexeme{{ID: "lex.a", Audio: "audio/a.opus"}},
		Units: []course.Unit{{
			ID:         "u1",
			BundlePath: "content/units/u1.json",
			Lessons:    []course.Lesson{{ID: "u1/l1", Introduces: []string{"lex.a"}}},
		}},
		Assets: []course.Asset{{Path: "audio/a.opus", Content: []byte("x")}},
	}
}

func compareResults(t *testing.T, a, b *Result) {
	t.Helper()
	if !bytes.Equal(a.Bundle, b.Bundle) {
		t.Fatal("content bundles differ between builds")
	}
	if len(a.Packs) != len(b.Packs) {
		t.Fatalf("pack counts differ: %d vs %d", len(a.Packs), len(b.Packs))
	}
	for i := range a.Packs {
		pa, pb := a.Packs[i], b.Packs[i]
		if pa.ID != pb.ID || pa.Path != pb.Path || pa.SHA256 != pb.SHA256 || pa.Size != pb.Size || pa.Assets != pb.Assets {
			t.Fatalf("pack %d metadata differs: %+v vs %+v", i, pa, pb)
		}
		if !bytes.Equal(pa.Bytes, pb.Bytes) {
			t.Fatalf("pack %q bytes differ between builds", pa.ID)
		}
	}
}

func indexOfPack(t *testing.T, packs []PackInfo, id string) int {
	t.Helper()
	for i, p := range packs {
		if p.ID == id {
			return i
		}
	}
	t.Fatalf("pack %q not found in index", id)
	return -1
}

func assetContents(c *course.Compiled) map[string][]byte {
	out := make(map[string][]byte, len(c.Assets))
	for _, a := range c.Assets {
		out[a.Path] = a.Content
	}
	return out
}

func makeWAV(byteRate, dataSize uint32) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+dataSize))
	b.WriteString("WAVE")
	b.WriteString("fmt ")
	binary.Write(&b, binary.LittleEndian, uint32(16))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint32(8000))
	binary.Write(&b, binary.LittleEndian, byteRate)
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(8))
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, dataSize)
	b.Write(make([]byte, dataSize))
	return b.Bytes()
}

func readZip(t *testing.T, data []byte) ([]string, map[string]*zip.File) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	names := make([]string, 0, len(zr.File))
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		names = append(names, f.Name)
		files[f.Name] = f
	}
	return names, files
}

func readZipFile(t *testing.T, f *zip.File) []byte {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatalf("%s open: %v", f.Name, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("%s read: %v", f.Name, err)
	}
	return data
}
