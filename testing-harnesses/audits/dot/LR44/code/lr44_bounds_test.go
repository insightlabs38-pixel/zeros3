package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestLR44RecipeBounds(t *testing.T) {
	x := l44Case(t, "few")
	for _, form := range l44Forms {
		wire, _, e := l44Encode(x.plan, form, false)
		m71OK(t, e)
		for _, n := range []int{0, 1, 4, 7, 8, len(wire) / 2, len(wire) - 1} {
			if _, e := l44Decode(wire[:n]); e == nil {
				t.Fatalf("%s accepted prefix %d", form, n)
			}
		}
		if _, e := l44Decode(append(bytes.Clone(wire), 0xff)); e == nil {
			t.Fatal("accepted trailing content")
		}
	}
	wire := []byte{10, 0, 0, 0, 0, 2, 1}
	wire = append(wire, xdDeflate(make([]byte, (4<<20)+1), packPriceLevel)...)
	if _, e := l44Decode(wire); e == nil {
		t.Fatal("accepted metadata beyond expanded cap")
	}
}
func FuzzLR44PackedBounds(f *testing.F) {
	text := bytes.Repeat([]byte("immutable recipe seed"), 6)
	b := m71Gzip(f, text, len(text))
	header, stream, e := splitTranslationGzip(b)
	m71OK(f, e)
	payload := b[header : len(b)-8]
	end := len(payload)*8 - int(stream.TailPadLen)
	body := translateRawBlock(payload, 0, end)
	id := sha256.Sum256(body)
	p := &deflateTranslatePlan{baseOffset: header, index: translateIndex{
		BaseSize: len(b), Size: len(b), HeaderLen: header, DeflateLen: len(payload),
		Header: b[:header], Trailer: b[len(b)-8:], Pad: stream.TailPadLen, Tail: stream.TailPadBits,
		Root: sha256.Sum256(b), Sources: [][32]byte{sha256.Sum256(b)}, SourceSizes: []int{len(b)},
		Frames: []translateFrame{{Start: 0, End: end, Raw: true, Program: id, Sum: id}},
	}}
	for _, form := range []string{"packed", "dictionary"} {
		wire, _, e := l44Encode(p, form, false)
		m71OK(f, e)
		f.Add(wire)
	}
	f.Add([]byte{10, 0, 0, 0, 0, 2, 0, 0, 0})
	f.Fuzz(func(t *testing.T, wire []byte) {
		p, e := l44Decode(wire)
		if e != nil {
			return
		}
		if p == nil || len(p.index.Frames) == 0 || p.index.Size < 18 || p.index.Size > bitPatchMaxObject {
			t.Fatal("parsed result violates established geometry")
		}
	})
}
