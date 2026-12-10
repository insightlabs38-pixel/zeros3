package main

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"testing"
)

func TestMA1073Tape(t *testing.T) {
	w := &authPieceWriter{buf: make([]byte, 0, xdPieceSize)}
	tape := &authWPrepared{limit: 2 << 20}
	tee := &authWPreparedTee{w, tape}
	for i := range 173 {
		b := bytes.Repeat([]byte{byte(i)}, 700+i*19)
		k := int64(len(b))
		if i%9 == 0 {
			k = -1
		}
		tee.align(k)
		if _, e := tee.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	tape.seal()
	if tape.overflow {
		t.Fatal("unexpected overflow")
	}
	a, e := w.finish()
	if e != nil {
		t.Fatal(e)
	}
	var c []authPiece
	for _, k := range tape.parts {
		c = append(c, authPiece{sha256.Sum256(k), int64(len(k))})
	}
	if !reflect.DeepEqual(a, c) {
		t.Fatal("physical piece identity/boundaries changed")
	}
	d := &authWPrepared{limit: 2 * xdPieceSize}
	d.Write(make([]byte, 2*xdPieceSize+1))
	if !d.overflow || d.cap > d.limit || d.parts != nil {
		t.Fatal("retained too much")
	}
}
