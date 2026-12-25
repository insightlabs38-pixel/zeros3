package main

import (
	"encoding"
	"encoding/binary"
	"hash"
	"slices"
)

type cut1187 struct{ At, Least int64 }
type walk1187 struct {
	State          int8
	AfterMeta      bool
	Pos, Next      int64
	Carry          []byte
	Tried          int
	Col, Rows, Enc int64
	Places         []cut1187
	Cuts           int64
	Keep           bool
	At             []int64
}

func walkDTO1187(w *pqWalk) walk1187 {
	if w.declared != nil {
		panic("not ordinary native prefix walk")
	}
	x := walk1187{State: w.state, AfterMeta: w.afterMeta, Pos: w.pos, Next: w.next, Carry: slices.Clone(w.carry), Tried: w.tried, Col: w.col, Rows: w.rows, Enc: w.enc, Cuts: w.cuts, Keep: w.keep, At: slices.Clone(w.at)}
	for _, p := range w.places {
		x.Places = append(x.Places, cut1187{p.at, p.least})
	}
	return x
}
func (x walk1187) native() *pqWalk {
	w := &pqWalk{state: x.State, afterMeta: x.AfterMeta, pos: x.Pos, next: x.Next, carry: slices.Clone(x.Carry), tried: x.Tried, col: x.Col, rows: x.Rows, enc: x.Enc, cuts: x.Cuts, keep: x.Keep, at: slices.Clone(x.At)}
	for _, p := range x.Places {
		w.places = append(w.places, pqCut{p.At, p.Least})
	}
	return w
}

type receipt1187 struct {
	Version       int
	Source, Chain [32]byte
	Part          int
	Bytes         int64
	SHA           []byte
	Walk          walk1187
}

func marshal1187(h hash.Hash) []byte {
	b, e := h.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		panic(e)
	}
	return b
}
func flag1187(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
func compactSize1187(r receipt1187) int {
	// Exact byte length of proposed compact coordinate encoding, not a native decoder.
	b := append([]byte("MP1187"), r.Source[:]...)
	b = append(b, r.Chain[:]...)
	put := func(n int64) { b = binary.AppendVarint(b, n) }
	put(int64(r.Part))
	put(r.Bytes)
	put(int64(len(r.SHA)))
	b = append(b, r.SHA...)
	w := r.Walk
	for _, x := range []int64{int64(w.State), flag1187(w.AfterMeta), w.Pos, w.Next, int64(w.Tried), w.Col, w.Rows, w.Enc, w.Cuts, flag1187(w.Keep)} {
		put(x)
	}
	put(int64(len(w.Carry)))
	b = append(b, w.Carry...)
	put(int64(len(w.Places)))
	for _, p := range w.Places {
		put(p.At)
		put(p.Least)
	}
	put(int64(len(w.At)))
	for _, x := range w.At {
		put(x)
	}
	return len(b)
}
