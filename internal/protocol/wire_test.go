package protocol

import (
	"bytes"
	"reflect"
	"testing"
	"testing/iotest"
)

func TestStream(t *testing.T) {
	var b bytes.Buffer
	file := [32]byte{3}
	id := ID{4}
	Hello(&b, file, id)
	if b.Len() != 68 {
		t.Fatal()
	}
	frames := []Frame{{}, {Type: Bits, Data: []byte{1}}, {Type: Request, Length: 3, Index: 2}, {Type: Cancel, Length: 1}, {Type: Block, Offset: 1, Data: make([]byte, BlockSize)}}
	for _, f := range frames {
		if e := f.Write(&b); e != nil {
			t.Fatal(e)
		}
	}
	r := iotest.OneByteReader(&b)
	if got, e := Accept(r, file); e != nil || got != id {
		t.Fatal(e)
	}
	for _, f := range frames {
		if got, e := Read(r); e != nil || !reflect.DeepEqual(f, got) {
			t.Fatal(e)
		}
	}
}

func TestBad(t *testing.T) {
	for _, b := range [][]byte{{255, 255, 255, 255}, {0, 0, 0, 1, 7}, {0, 0, 0, 1, Request}, {0, 0, 0, 2, Block}, {0, 0, 0, 1, 0}} {
		if _, e := Read(bytes.NewReader(b)); e == nil {
			t.Fatal(b)
		}
	}
	var b bytes.Buffer
	Hello(&b, [32]byte{}, ID{})
	if _, e := Accept(&b, [32]byte{1}); e == nil {
		t.Fatal()
	}
}
