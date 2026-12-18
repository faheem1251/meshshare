package storage

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/faheem1251/meshshare/internal/manifest"
)

var ErrHash = errors.New("chunk verification failed")

type Store struct {
	m              *manifest.Manifest
	f              *os.File
	partial, final string
	mu             sync.RWMutex
	bits           []byte
	count          int
}

func Open(dir string, m *manifest.Manifest) (*Store, error) {
	if e := m.Validate(); e != nil {
		return nil, e
	}
	if e := os.MkdirAll(dir, 0755); e != nil {
		return nil, e
	}
	s := &Store{m: m, partial: filepath.Join(dir, fmt.Sprintf(".%x.part", m.FileID)), final: filepath.Join(dir, m.FileName), bits: make([]byte, (len(m.ChunkHashes)+7)/8)}
	if _, e := os.Lstat(s.final); !os.IsNotExist(e) {
		return nil, fmt.Errorf("destination exists or inaccessible: %s", s.final)
	}
	flags := os.O_RDWR | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	f, e := os.OpenFile(s.partial, flags|os.O_CREATE|os.O_EXCL, 0600)
	fresh := e == nil
	if os.IsExist(e) {
		f, e = os.OpenFile(s.partial, flags, 0600)
	}
	if e != nil {
		return nil, e
	}
	s.f = f
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return nil, e
	}
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, errors.New("unsafe partial file")
	}
	if fresh {
		if e = f.Truncate(m.FileSize); e != nil {
			return nil, e
		}
	} else {
		if info.Size() != m.FileSize {
			return nil, errors.New("wrong partial size")
		}
		buf := make([]byte, m.ChunkSize)
		for i, h := range m.ChunkHashes {
			b := buf[:m.Size(i)]
			if _, e = f.ReadAt(b, int64(i)*int64(m.ChunkSize)); e != nil {
				return nil, e
			}
			if sha256.Sum256(b) == h {
				s.mark(i)
			}
		}
	}
	ok = true
	return s, nil
}

func (s *Store) Close() error { return s.f.Close() }

func (s *Store) mark(i int) { s.bits[i/8] |= 1 << uint(i%8); s.count++ }

func (s *Store) Has(i int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bits[i/8]&(1<<uint(i%8)) != 0
}

func (s *Store) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return s.count }

func (s *Store) Commit(i int, b []byte) error {
	if i < 0 || i >= len(s.m.ChunkHashes) || len(b) != s.m.Size(i) || sha256.Sum256(b) != s.m.ChunkHashes[i] {
		return ErrHash
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bits[i/8]&(1<<uint(i%8)) != 0 {
		return nil
	}
	if _, e := s.f.WriteAt(b, int64(i)*int64(s.m.ChunkSize)); e != nil {
		return e
	}
	s.mark(i)
	return nil
}

func (s *Store) Publish() error {
	if s.Count() != len(s.m.ChunkHashes) {
		return errors.New("incomplete download")
	}
	if e := s.f.Sync(); e != nil {
		return e
	}
	if e := os.Link(s.partial, s.final); e != nil {
		return e
	}
	return os.Remove(s.partial)
}
