package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

const BlockSize = 16384
const (
	Keep byte = iota
	Bits
	Request
	Block
	Cancel
)

var Invalid = errors.New("invalid MeshShare message")
var be = binary.BigEndian

type ID [20]byte

func Hello(w io.Writer, file [32]byte, id ID) error {
	var b [68]byte
	copy(b[:], "\x09MESHSHARE")
	copy(b[16:], file[:])
	copy(b[48:], id[:])
	_, e := w.Write(b[:])
	return e
}

func Accept(r io.Reader, file [32]byte) (ID, error) {
	var b [68]byte
	var id ID
	if _, e := io.ReadFull(r, b[:]); e != nil {
		return id, e
	}
	if string(b[:16]) != "\x09MESHSHARE\x00\x00\x00\x00\x00\x00" || [32]byte(b[16:48]) != file {
		return id, Invalid
	}
	copy(id[:], b[48:])
	return id, nil
}

type Frame struct {
	Type                  byte
	Index, Offset, Length uint32
	Data                  []byte
}

func (f Frame) valid() bool {
	switch f.Type {
	case Keep:
		return len(f.Data) == 0
	case Bits:
		return len(f.Data) <= 8192
	case Request, Cancel:
		return f.Length > 0 && f.Length <= BlockSize && len(f.Data) == 0
	case Block:
		return len(f.Data) > 0 && len(f.Data) <= BlockSize
	}
	return false
}

func (f Frame) Write(w io.Writer) error {
	if !f.valid() {
		return Invalid
	}
	b := make([]byte, 5, 17+len(f.Data))
	b[4] = f.Type
	switch f.Type {
	case Keep:
		b = b[:4]
	case Request, Cancel, Block:
		b = be.AppendUint32(b, f.Index)
		b = be.AppendUint32(b, f.Offset)
		if f.Type != Block {
			b = be.AppendUint32(b, f.Length)
		}
	}
	b = append(b, f.Data...)
	be.PutUint32(b, uint32(len(b)-4))
	_, e := w.Write(b)
	return e
}

func Read(r io.Reader) (Frame, error) {
	var h [4]byte
	var f Frame
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return f, e
	}
	n := be.Uint32(h[:])
	if n == 0 {
		return f, nil
	}
	if n > BlockSize+9 {
		return f, Invalid
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return f, e
	}
	f.Type = b[0]
	switch f.Type {
	case Bits:
		f.Data = b[1:]
	case Request, Cancel, Block:
		if n < 10 {
			return f, Invalid
		}
		f.Index = be.Uint32(b[1:])
		f.Offset = be.Uint32(b[5:])
		if f.Type == Block {
			f.Data = b[9:]
		} else if n == 13 {
			f.Length = be.Uint32(b[9:])
		} else {
			return f, Invalid
		}
	default:
		return f, Invalid
	}
	if !f.valid() {
		return f, Invalid
	}
	return f, nil
}
