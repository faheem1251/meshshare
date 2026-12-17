package peer

import (
	"bytes"
	"context"
	"net"
	"os"
	"testing"

	"github.com/faheem1251/meshshare/internal/manifest"
	"github.com/faheem1251/meshshare/internal/protocol"
)

func TestSession(t *testing.T) {
	b := make([]byte, 80001)
	p := t.TempDir() + "/x"
	os.WriteFile(p, b, 0600)
	m, _ := manifest.Generate(p)
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, l, m, protocol.ID{}, bytes.NewReader(b)) }()
	s, e := Dial(ctx, l.Addr().String(), m, protocol.ID{1})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	got, e := s.Fetch(0)
	if e != nil || !bytes.Equal(got, b) {
		t.Fatal(e)
	}
	cancel()
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
