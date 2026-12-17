package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/faheem1251/meshshare/internal/tracker"
)

func main() {
	addr := flag.String("listen", ":8080", "HTTP address")
	ttl := flag.Duration("expiry", 45*time.Second, "peer lifetime")
	flag.Parse()
	if *ttl <= 0 {
		log.Fatal("expiry must be positive")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	r := tracker.New(*ttl)
	go r.Sweep(ctx)
	s := http.Server{Addr: *addr, Handler: r, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go func() { <-ctx.Done(); s.Close() }()
	if e := s.ListenAndServe(); e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
