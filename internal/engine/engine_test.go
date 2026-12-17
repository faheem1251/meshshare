package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/faheem1251/meshshare/internal/manifest"
	"github.com/faheem1251/meshshare/internal/peer"
	"github.com/faheem1251/meshshare/internal/protocol"
	"github.com/faheem1251/meshshare/internal/tracker"
)

type source struct {
	*bytes.Reader
	reads atomic.Int32
}

func (s *source) ReadAt(b []byte, o int64) (int, error) { s.reads.Add(1); return s.Reader.ReadAt(b, o) }

func TestTransfer(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	b := bytes.Repeat([]byte{7}, 8*manifest.DefaultChunkSize+13)
	p := t.TempDir() + "/file"
	os.WriteFile(p, b, 0600)
	m, _ := manifest.Generate(p)
	h := httptest.NewServer(tracker.New(time.Minute))
	defer h.Close()
	c := tracker.Client(h.URL)
	var good []*source
	for _, data := range [][]byte{nil, make([]byte, len(b)), b, b} {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		src := &source{Reader: bytes.NewReader(data)}
		if bytes.Equal(data, b) {
			good = append(good, src)
		}
		go peer.Serve(ctx, l, m, protocol.ID{}, src)
		if _, e = c.Peers(ctx, m.FileID, l.Addr().(*net.TCPAddr).Port); e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	if e := Download(ctx, m, dir, c, protocol.ID{1}, io.Discard); e != nil {
		t.Fatal(e)
	}
	got, e := os.ReadFile(dir + "/file")
	if e != nil || sha256.Sum256(got) != sha256.Sum256(b) {
		t.Fatal(e)
	}
	for _, s := range good {
		if s.reads.Load() == 0 {
			t.Fatal("unused peer")
		}
	}
}

func TestRetryLastChunk(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	p := t.TempDir() + "/x"
	os.WriteFile(p, []byte("abc"), 0600)
	m, _ := manifest.Generate(p)
	var addresses []string
	bad := &source{Reader: bytes.NewReader([]byte("bad"))}
	for _, src := range []*source{bad, {Reader: bytes.NewReader([]byte("abc"))}} {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		go peer.Serve(ctx, l, m, protocol.ID{}, src)
		addresses = append(addresses, l.Addr().String())
	}
	// Only the corrupt source is discoverable on the first round.
	var calls atomic.Int32
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			json.NewEncoder(w).Encode(addresses[:1])
			return
		}
		json.NewEncoder(w).Encode(addresses)
	}))
	defer h.Close()
	c := tracker.Client(h.URL)
	if e := Download(ctx, m, t.TempDir(), c, protocol.ID{}, io.Discard); e != nil {
		t.Fatal(e)
	}
	if bad.reads.Load() != 1 || calls.Load() != 2 {
		t.Fatal("retried corrupt peer")
	}
}
