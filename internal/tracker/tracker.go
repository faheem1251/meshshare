package tracker

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Registry struct {
	mu    sync.Mutex
	peers map[string]map[string]time.Time
	ttl   time.Duration
}

func New(ttl time.Duration) *Registry {
	return &Registry{ttl: ttl, peers: make(map[string]map[string]time.Time)}
}

func (r *Registry) expire(now time.Time) {
	for id, g := range r.peers {
		for a, end := range g {
			if !now.Before(end) {
				delete(g, a)
			}
		}
		if len(g) == 0 {
			delete(r.peers, id)
		}
	}
}

func (r *Registry) Sweep(ctx context.Context) {
	tick := time.NewTicker(r.ttl)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			r.mu.Lock()
			r.expire(now)
			r.mu.Unlock()
		}
	}
}

func (r *Registry) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	id := q.URL.Query().Get("id")
	raw, e := hex.DecodeString(id)
	if q.URL.Path != "/announce" || e != nil || len(raw) != 32 {
		http.Error(w, "invalid file", 400)
		return
	}
	id = hex.EncodeToString(raw)
	var addr string
	switch q.Method {
	case "POST":
		port, e := strconv.ParseUint(q.URL.Query().Get("port"), 10, 16)
		host, _, err := net.SplitHostPort(q.RemoteAddr)
		if e != nil || port == 0 || err != nil || net.ParseIP(host) == nil {
			http.Error(w, "invalid endpoint", 400)
			return
		}
		addr = net.JoinHostPort(host, strconv.Itoa(int(port)))
	case "GET":
	default:
		w.WriteHeader(405)
		return
	}
	r.mu.Lock()
	now := time.Now()
	g := r.peers[id]
	if addr != "" {
		if g == nil {
			if len(r.peers) >= 4096 {
				r.mu.Unlock()
				w.WriteHeader(503)
				return
			}
			g = make(map[string]time.Time)
			r.peers[id] = g
		}
		if _, ok := g[addr]; !ok && len(g) >= 256 {
			r.mu.Unlock()
			w.WriteHeader(503)
			return
		}
		g[addr] = now.Add(r.ttl)
	}
	list := []string{}
	for a, end := range g {
		if now.Before(end) {
			list = append(list, a)
		}
	}
	r.mu.Unlock()
	sort.Strings(list)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

type Client string

var client = &http.Client{Timeout: 5 * time.Second}

func (c Client) Peers(ctx context.Context, id [32]byte, port int) ([]string, error) {
	url := fmt.Sprintf("%s/announce?id=%x", c, id)
	method := "GET"
	if port != 0 {
		method = "POST"
		url += fmt.Sprintf("&port=%d", port)
	}
	req, e := http.NewRequestWithContext(ctx, method, url, nil)
	if e != nil {
		return nil, e
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("tracker: %s", res.Status)
	}
	var peers []string
	e = json.NewDecoder(io.LimitReader(res.Body, 32768)).Decode(&peers)
	return peers, e
}
