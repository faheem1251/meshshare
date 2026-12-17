package peer

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"github.com/faheem1251/meshshare/internal/manifest"
	"github.com/faheem1251/meshshare/internal/protocol"
)

const timeout = 10 * time.Second

func Serve(ctx context.Context, l net.Listener, m *manifest.Manifest, id protocol.ID, src io.ReaderAt) error {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	defer l.Close()
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	slots := make(chan struct{}, 64)
	for {
		c, e := l.Accept()
		if e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return e
		}
		select {
		case slots <- struct{}{}:
			wg.Go(func() {
				defer func() { <-slots }()
				defer c.Close()
				stop := context.AfterFunc(ctx, func() { c.Close() })
				defer stop()
				serveConn(c, m, id, src)
			})
		default:
			c.Close()
		}
	}
}

func serveConn(c net.Conn, m *manifest.Manifest, id protocol.ID, src io.ReaderAt) error {
	c.SetDeadline(time.Now().Add(timeout))
	if _, e := protocol.Accept(c, m.FileID); e != nil {
		return e
	}
	if e := protocol.Hello(c, m.FileID, id); e != nil {
		return e
	}
	bits := make([]byte, (len(m.ChunkHashes)+7)/8)
	for i := range m.ChunkHashes {
		bits[i/8] |= 1 << uint(i%8)
	}
	if e := (protocol.Frame{Type: protocol.Bits, Data: bits}).Write(c); e != nil {
		return e
	}
	buf := make([]byte, protocol.BlockSize)
	for {
		c.SetDeadline(time.Now().Add(timeout))
		f, e := protocol.Read(c)
		if e != nil {
			return e
		}
		if f.Type == protocol.Keep || f.Type == protocol.Cancel {
			continue
		}
		i := int(f.Index)
		if f.Type != protocol.Request || i >= len(m.ChunkHashes) || uint64(f.Offset)+uint64(f.Length) > uint64(m.Size(i)) {
			return protocol.Invalid
		}
		b := buf[:f.Length]
		if _, e = src.ReadAt(b, int64(i)*int64(m.ChunkSize)+int64(f.Offset)); e != nil {
			return e
		}
		if e = (protocol.Frame{Type: protocol.Block, Index: f.Index, Offset: f.Offset, Data: b}).Write(c); e != nil {
			return e
		}
	}
}

type Session struct {
	c    net.Conn
	stop func() bool
	bits []byte
	m    *manifest.Manifest
}

func Dial(ctx context.Context, addr string, m *manifest.Manifest, id protocol.ID) (*Session, error) {
	d := net.Dialer{Timeout: timeout}
	c, e := d.DialContext(ctx, "tcp", addr)
	if e != nil {
		return nil, e
	}
	s := &Session{c: c, m: m, stop: context.AfterFunc(ctx, func() { c.Close() })}
	ok := false
	defer func() {
		if !ok {
			s.Close()
		}
	}()
	c.SetDeadline(time.Now().Add(timeout))
	if e = protocol.Hello(c, m.FileID, id); e != nil {
		return nil, e
	}
	if _, e = protocol.Accept(c, m.FileID); e != nil {
		return nil, e
	}
	f, e := protocol.Read(c)
	if e != nil {
		return nil, e
	}
	if f.Type != protocol.Bits || len(f.Data) != (len(m.ChunkHashes)+7)/8 {
		return nil, protocol.Invalid
	}
	s.bits = f.Data
	ok = true
	return s, nil
}

func (s *Session) Close() { s.stop(); s.c.Close() }

func (s *Session) Has(i int) bool { return s.bits[i/8]&(1<<uint(i%8)) != 0 }

func (s *Session) Fetch(i int) ([]byte, error) {
	b := make([]byte, s.m.Size(i))
	const block = protocol.BlockSize
	for start := 0; start < len(b); start += 4 * block {
		s.c.SetDeadline(time.Now().Add(timeout))
		end := min(start+4*block, len(b))
		for off := start; off < end; off += block {
			req := protocol.Frame{Type: protocol.Request, Index: uint32(i), Offset: uint32(off), Length: uint32(min(block, len(b)-off))}
			if e := req.Write(s.c); e != nil {
				return nil, e
			}
		}
		for off := start; off < end; off += block {
			f, e := protocol.Read(s.c)
			if e != nil {
				return nil, e
			}
			if f.Type == protocol.Keep {
				off -= block
				continue
			}
			if f.Type != protocol.Block || f.Index != uint32(i) || f.Offset != uint32(off) || len(f.Data) != min(block, len(b)-off) {
				return nil, protocol.Invalid
			}
			copy(b[off:], f.Data)
		}
	}
	return b, nil
}
