package manifest

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	p := t.TempDir() + "/file"
	b := make([]byte, DefaultChunkSize+1)
	os.WriteFile(p, b, 0600)
	m, e := Generate(p)
	if e != nil || len(m.ChunkHashes) != 2 || m.ChunkHashes[1] != sha256.Sum256(b[:1]) {
		t.Fatal(e)
	}
	if Save(m, p+".mesh") != nil || Save(m, p+".mesh") == nil {
		t.Fatal("exclusive save")
	}
	x, e := Load(p + ".mesh")
	if e != nil || x.FileID != m.FileID {
		t.Fatal(e)
	}
	for _, n := range []string{"", "..", "../x", "a\\b", "/file", "other"} {
		x.FileName = n
		if x.Validate() == nil {
			t.Fatal(n)
		}
	}
	for _, b := range [][]byte{nil, []byte("{}"), bytes.Repeat([]byte(" "), MaxBytes+1)} {
		if _, e := Decode(b); e == nil {
			t.Fatal("accepted malformed")
		}
	}
	if _, e := Load(p + "missing"); e == nil {
		t.Fatal("missing")
	}
}

func TestSemantics(t *testing.T) {
	for _, m := range []Manifest{
		{FileName: "x", ChunkSize: DefaultChunkSize, FileSize: -1},
		{FileName: "x", ChunkSize: DefaultChunkSize, FileSize: 1},
		{FileName: "x", ChunkSize: 1},
		{FileName: "x", ChunkSize: DefaultChunkSize, ChunkHashes: [][32]byte{{}}},
	} {
		m.FileID = computeFileID(&m)
		if m.Validate() == nil {
			t.Fatal(m)
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	p := b.TempDir() + "/file"
	data := make([]byte, 8<<20)
	if e := os.WriteFile(p, data, 0600); e != nil {
		b.Fatal(e)
	}
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if _, e := Generate(p); e != nil {
			b.Fatal(e)
		}
	}
}
