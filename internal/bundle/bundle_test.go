package bundle

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"github.com/os-guy-original/lernalesson-backend/internal/course"
)

func buildExample(t *testing.T) ([]byte, *course.Compiled) {
	t.Helper()
	c, err := course.Compile("../../examples/es-from-en")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	data, err := Bytes(c)
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	return data, c
}

func TestBundleLayout(t *testing.T) {
	data, c := buildExample(t)
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}

	wantNames := []string{
		"manifest.json",
		"index.json",
		"content/lexemes.jsonl",
		"content/sentences.jsonl",
		"content/units/a1-u1-food.json",
		"content/guidebook/food.md",
		"assets/audio/es/0001.wav",
		"assets/audio/es/agua.wav",
		"assets/audio/es/casa.wav",
		"assets/audio/es/pan.wav",
	}
	var names []string
	byName := map[string]*zip.File{}
	for _, f := range zr.File {
		names = append(names, f.Name)
		byName[f.Name] = f
	}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("zip names = %v, want %v", names, wantNames)
	}

	for _, name := range []string{"manifest.json", "index.json"} {
		if byName[name].Method != zip.Store {
			t.Fatalf("%s method = %d, want Store", name, byName[name].Method)
		}
	}

	manifestData := readFile(t, byName["manifest.json"])
	var m course.Manifest
	if err := json.Unmarshal(manifestData, &m); err != nil {
		t.Fatalf("manifest json: %v", err)
	}
	if m.Format != 1 || m.ID != "es-from-en" || m.Name != "Spanish" || m.Target != "es" || m.Base != "en" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if m.Version != "0.1.0" || m.License != "CC-BY-SA-4.0" {
		t.Fatalf("unexpected manifest version/license: %+v", m)
	}

	var idx Index
	if err := json.Unmarshal(readFile(t, byName["index.json"]), &idx); err != nil {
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
		f, ok := byName[e.Path]
		if !ok {
			t.Fatalf("entry %q missing from zip", e.Path)
		}
		raw := readFile(t, f)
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
		if off+int64(e.CompressedSize) > int64(len(data)) {
			t.Fatalf("%s data range %d+%d exceeds bundle size %d", e.Path, off, e.CompressedSize, len(data))
		}
		switch e.Method {
		case "store":
			if f.Method != zip.Store {
				t.Fatalf("%s method = %d, want Store", e.Path, f.Method)
			}
			if e.CompressedSize != e.Size {
				t.Fatalf("%s store compressedSize %d != size %d", e.Path, e.CompressedSize, e.Size)
			}
			if got := data[off : off+int64(e.CompressedSize)]; !bytes.Equal(got, raw) {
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

	var unit course.Unit
	if err := json.Unmarshal(readFile(t, byName["content/units/a1-u1-food.json"]), &unit); err != nil {
		t.Fatalf("unit json: %v", err)
	}
	if unit.ID != "es-from-en/a1/u1-food" || len(unit.Lessons) != 2 || unit.Guidebook != "content/guidebook/food.md" {
		t.Fatalf("unexpected unit json: %+v", unit)
	}
	if unit.BundlePath != "" {
		t.Fatalf("BundlePath should not be serialized, got %q", unit.BundlePath)
	}

	sc := bufio.NewScanner(bytes.NewReader(readFile(t, byName["content/lexemes.jsonl"])))
	var lexemeIDs []string
	for sc.Scan() {
		var lx course.Lexeme
		if err := json.Unmarshal(sc.Bytes(), &lx); err != nil {
			t.Fatalf("lexeme line: %v", err)
		}
		lexemeIDs = append(lexemeIDs, lx.ID)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"lex.es.casa", "lex.es.pan", "lex.es.agua", "lex.es.bueno"}
	if !reflect.DeepEqual(lexemeIDs, wantIDs) {
		t.Fatalf("lexeme ids = %v, want %v", lexemeIDs, wantIDs)
	}

	gotGuidebook := string(readFile(t, byName["content/guidebook/food.md"]))
	wantGuidebook := string(c.Guidebooks[0].Content)
	if gotGuidebook != wantGuidebook {
		t.Fatal("guidebook content changed in bundle")
	}
}

func TestBytesDeterministic(t *testing.T) {
	a, _ := buildExample(t)
	b, _ := buildExample(t)
	if !bytes.Equal(a, b) {
		t.Fatal("two builds from the same source differ")
	}
}

func TestBytesErrors(t *testing.T) {
	if _, err := Bytes(nil); err == nil {
		t.Fatal("expected error for nil course")
	}

	c, err := course.Compile("../../examples/es-from-en")
	if err != nil {
		t.Fatal(err)
	}
	bad := *c
	bad.Manifest.Format = 99
	if _, err := Bytes(&bad); err == nil {
		t.Fatal("expected error for unsupported format")
	}

	dup := *c
	dup.Assets = append(append([]course.File(nil), c.Assets...), course.File{Path: "content/lexemes.jsonl", Content: []byte("x")})
	if _, err := Bytes(&dup); err == nil {
		t.Fatal("expected error for duplicate bundle entry")
	}
}

func readFile(t *testing.T, f *zip.File) []byte {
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
