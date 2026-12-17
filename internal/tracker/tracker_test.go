package tracker

import (
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestConcurrent(t *testing.T) {
	r := New(time.Minute)
	s := httptest.NewServer(r)
	defer s.Close()
	c := Client(s.URL)
	id := [32]byte{1}
	var wg sync.WaitGroup
	for i := 1; i <= 32; i++ {
		wg.Go(func() {
			if _, e := c.Peers(t.Context(), id, i); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	if a, e := c.Peers(t.Context(), id, 0); e != nil || len(a) != 32 {
		t.Fatal(a, e)
	}
	if _, e := c.Peers(t.Context(), id, -1); e == nil {
		t.Fatal()
	}
	r.mu.Lock()
	r.expire(time.Now().Add(time.Hour))
	r.mu.Unlock()
	if a, e := c.Peers(t.Context(), id, 0); e != nil || len(a) != 0 {
		t.Fatal(a, e)
	}
}

func TestHandler(t *testing.T) {
	r := New(time.Minute)
	for _, tc := range []struct {
		url    string
		status int
	}{{"/announce?id=x", 400}, {"/announce?id=0000000000000000000000000000000000000000000000000000000000000000&port=42", 200}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", tc.url, nil))
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
	}
}
