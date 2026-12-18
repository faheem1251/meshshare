package storage

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/faheem1251/meshshare/internal/manifest"
)

func TestResume(t *testing.T) {
	p := t.TempDir() + "/data"
	b := bytes.Repeat([]byte{1}, manifest.DefaultChunkSize*2+3)
	os.WriteFile(p, b, 0600)
	m, _ := manifest.Generate(p)
	dir := t.TempDir()
	s, e := Open(dir, m)
	if e != nil {
		t.Fatal(e)
	}
	if s.Commit(2, []byte("bad")) != ErrHash || s.Publish() == nil {
		t.Fatal()
	}
	var wg sync.WaitGroup
	for i := range 2 {
		wg.Go(func() {
			if e := s.Commit(i, b[:m.ChunkSize]); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	s.f.WriteAt([]byte{0}, 0)
	s.Close()
	s, e = Open(dir, m)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if s.Count() != 1 || !s.Has(1) {
		t.Fatal()
	}
	s.Commit(0, b[:m.ChunkSize])
	s.Commit(2, b[:3])
	if e = s.Publish(); e != nil {
		t.Fatal(e)
	}
	got, _ := os.ReadFile(dir + "/data")
	if !bytes.Equal(got, b) {
		t.Fatal()
	}
}

func TestUnsafePartial(t *testing.T) {
	p := t.TempDir() + "/data"
	if e := os.WriteFile(p, []byte("source"), 0600); e != nil {
		t.Fatal(e)
	}
	m, e := manifest.Generate(p)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	part := fmt.Sprintf("%s/.%x.part", dir, m.FileID)
	if e = os.Symlink(p, part); e != nil {
		t.Fatal(e)
	}
	if s, e := Open(dir, m); e == nil {
		s.Close()
		t.Fatal("followed symlink")
	}
}
