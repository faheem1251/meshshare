package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/faheem1251/meshshare/internal/engine"
	"github.com/faheem1251/meshshare/internal/manifest"
	"github.com/faheem1251/meshshare/internal/peer"
	"github.com/faheem1251/meshshare/internal/protocol"
	"github.com/faheem1251/meshshare/internal/tracker"
)

func transfer(args []string, out, stderr io.Writer) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	url := fs.String("tracker", "http://127.0.0.1:8080", "tracker URL")
	var listen, dir string
	var beat time.Duration
	name := "MANIFEST"
	if args[0] == "seed" {
		name = "FILE"
		fs.StringVar(&listen, "listen", ":9000", "TCP address")
		fs.DurationVar(&beat, "heartbeat", 15*time.Second, "announcement interval")
	} else {
		fs.StringVar(&dir, "out", "downloads", "destination directory")
	}
	if e := fs.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return nil
		}
		return e
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: meshshare %s [flags] %s", args[0], name)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	c := tracker.Client(*url)
	var id protocol.ID
	rand.Read(id[:])
	if args[0] == "download" {
		m, e := manifest.Load(fs.Arg(0))
		if e != nil {
			return e
		}
		return engine.Download(ctx, m, dir, c, id, out)
	}
	if beat <= 0 {
		return fmt.Errorf("heartbeat must be positive")
	}
	m, e := manifest.Generate(fs.Arg(0))
	if e != nil {
		return e
	}
	f, e := os.Open(fs.Arg(0))
	if e != nil {
		return e
	}
	defer f.Close()
	l, e := net.Listen("tcp", listen)
	if e != nil {
		return e
	}
	port := l.Addr().(*net.TCPAddr).Port
	fmt.Fprintf(out, "Seeding %x on %s\n", m.FileID, l.Addr())
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(beat)
		defer tick.Stop()
		for {
			if _, e := c.Peers(ctx, m.FileID, port); e != nil && ctx.Err() == nil {
				fmt.Fprintln(stderr, "announce:", e)
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	e = peer.Serve(ctx, l, m, id, f)
	cancel()
	<-done
	return e
}
