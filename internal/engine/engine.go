package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"sync"
	"time"

	"github.com/faheem1251/meshshare/internal/manifest"
	"github.com/faheem1251/meshshare/internal/peer"
	"github.com/faheem1251/meshshare/internal/protocol"
	"github.com/faheem1251/meshshare/internal/storage"
	"github.com/faheem1251/meshshare/internal/tracker"
)

const workers = 8

func Download(ctx context.Context, m *manifest.Manifest, dir string, c tracker.Client, id protocol.ID, out io.Writer) error {
	s, e := storage.Open(dir, m)
	if e != nil {
		return e
	}
	defer s.Close()
	total := len(m.ChunkHashes)
	fmt.Fprintf(out, "Verified %d/%d chunks\n", s.Count(), total)
	failed := map[string]bool{}
	var last error
	for round := 0; s.Count() < total && round < 6; round++ {
		if round > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second * time.Duration(round)):
			}
		}
		addrs, e := c.Peers(ctx, m.FileID, 0)
		if e != nil {
			last = e
			continue
		}
		healthy := []string{}
		for _, a := range addrs {
			if !failed[a] {
				healthy = append(healthy, a)
			}
		}
		if len(healthy) > 0 {
			addrs = healthy
		} else {
			clear(failed)
		}
		batch := make([]string, min(workers, len(addrs)))
		for i := range batch {
			batch[i] = addrs[(round*workers+i)%len(addrs)]
		}
		last, e = transfer(ctx, m, s, batch, id, out, failed)
		if e != nil {
			return e
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if s.Count() != total {
		return fmt.Errorf("download incomplete after six rounds: %w", last)
	}
	return s.Publish()
}

// transfer returns retryable network failures separately from local disk failures.
func transfer(ctx context.Context, m *manifest.Manifest, s *storage.Store, addrs []string, id protocol.ID, out io.Writer, failed map[string]bool) (error, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var sessions []*peer.Session
	addresses := map[*peer.Session]string{}
	var fatal error
	last := errors.New("no available source")
	for _, addr := range addrs {
		wg.Go(func() {
			p, e := peer.Dial(ctx, addr, m, id)
			mu.Lock()
			defer mu.Unlock()
			if e != nil {
				last = e
				return
			}
			addresses[p] = addr
			sessions = append(sessions, p)
		})
	}
	wg.Wait()
	// Each worker scans the same immutable order once. Claims are shared.
	rarity := make([]int, len(m.ChunkHashes))
	var order []int
	for i := range rarity {
		if s.Has(i) {
			continue
		}
		for _, p := range sessions {
			if p.Has(i) {
				rarity[i]++
			}
		}
		if rarity[i] > 0 {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return rarity[order[i]] < rarity[order[j]] })
	claimed := make([]bool, len(rarity))
	for _, p := range sessions {
		wg.Go(func() {
			defer p.Close()
			for _, i := range order {
				if ctx.Err() != nil {
					return
				}
				if !p.Has(i) {
					continue
				}
				mu.Lock()
				if claimed[i] {
					mu.Unlock()
					continue
				}
				claimed[i] = true
				mu.Unlock()
				b, e := p.Fetch(i)
				if e == nil {
					e = s.Commit(i, b)
					if e != nil && !errors.Is(e, storage.ErrHash) {
						mu.Lock()
						fatal = e
						mu.Unlock()
						cancel()
						return
					}
				}
				mu.Lock()
				if e != nil {
					failed[addresses[p]] = true
					claimed[i] = false
					last = e
					mu.Unlock()
					return
				}
				fmt.Fprintf(out, "Verified %d/%d chunks (chunk %d)\n", s.Count(), len(rarity), i)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return last, fatal
}
