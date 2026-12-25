package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"sort"
	"testing"
)

type cd390Rows [2]map[string][]byte
type cd390Gen struct {
	raw, tail []byte
	rows      cd390Rows
	pages     [][]byte
}

func cd390Capture(t *testing.T, s *Store) cd390Gen {
	t.Helper()
	if e := s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	g := s.ns.gen
	if g == nil || !g.meta.Published {
		t.Fatal("native checkpoint absent")
	}
	st, e := g.f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	raw := make([]byte, st.Size())
	if _, e = g.f.ReadAt(raw, 0); e != nil {
		t.Fatal(e)
	}
	if sha256.Sum256(raw[:len(raw)-32]) != [32]byte(raw[len(raw)-32:]) {
		t.Fatal("native hash")
	}
	_, off, e := readNSGenTrailer(g.f, st.Size()-32)
	if e != nil {
		t.Fatal(e)
	}
	out := cd390Gen{raw: raw, tail: bytes.Clone(raw[off:])}
	obj, hist := g.tables()
	for j, tab := range []*nsTable{obj, hist} {
		out.rows[j] = map[string][]byte{}
		for it := tab.iter(""); it.ok; it.next() {
			out.rows[j][string(it.key)] = bytes.Clone(it.payload)
			if it.err != nil {
				t.Fatal(it.err)
			}
		}
		for i := 0; i < tab.pages(); i++ {
			p, e := tab.readPage(i, nil)
			if e != nil {
				t.Fatal(e)
			}
			out.pages = append(out.pages, p)
		}
		if len(out.rows[j]) != tab.dir.Rows {
			t.Fatal("row count")
		}
	}
	return out
}
func cd390Zip(t *testing.T, p []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, flate.BestSpeed)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func cd390Unzip(t *testing.T, p []byte) []byte {
	t.Helper()
	r := flate.NewReader(bytes.NewReader(p))
	defer r.Close()
	q, e := io.ReadAll(r)
	if e != nil {
		t.Fatal(e)
	}
	return q
}

// A reference row delta with exact keyed byte payloads and tombstones. Each
// generation separately binds its original complete native trailer and digest.
func cd390Delta(prev, next cd390Rows) []byte {
	var b []byte
	for j := range next {
		keys := map[string]bool{}
		for k, v := range next[j] {
			if old, ok := prev[j][k]; !ok || !bytes.Equal(old, v) {
				keys[k] = true
			}
		}
		for k := range prev[j] {
			if _, ok := next[j][k]; !ok {
				keys[k] = true
			}
		}
		order := make([]string, 0, len(keys))
		for k := range keys {
			order = append(order, k)
		}
		sort.Strings(order)
		b = binary.AppendUvarint(b, uint64(len(order)))
		for _, k := range order {
			b = binary.AppendUvarint(b, uint64(len(k)))
			b = append(b, k...)
			if p, ok := next[j][k]; ok {
				b = binary.AppendUvarint(b, uint64(len(p))+1)
				b = append(b, p...)
			} else {
				b = binary.AppendUvarint(b, 0)
			}
		}
	}
	return b
}
func cd390Apply(t *testing.T, state *cd390Rows, b []byte) {
	t.Helper()
	num := func() uint64 {
		x, n := binary.Uvarint(b)
		if n <= 0 {
			t.Fatal("bad reference")
		}
		b = b[n:]
		return x
	}
	take := func(n uint64) []byte {
		if n > uint64(len(b)) {
			t.Fatal("short reference")
		}
		p := b[:n]
		b = b[n:]
		return p
	}
	for j := range state {
		if state[j] == nil {
			state[j] = map[string][]byte{}
		}
		for n := num(); n > 0; n-- {
			k := string(take(num()))
			sz := num()
			if sz == 0 {
				delete(state[j], k)
			} else {
				state[j][k] = bytes.Clone(take(sz - 1))
			}
		}
	}
	if len(b) != 0 {
		t.Fatal("trailing reference")
	}
}
func cd390Rebuild(t *testing.T, state cd390Rows, tail []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	out := &nsFileOut{bw: bufio.NewWriter(&b), h: sha256.New()}
	if _, e := io.WriteString(out, nsGenMagic); e != nil {
		t.Fatal(e)
	}
	for _, rows := range state {
		order := make([]string, 0, len(rows))
		for k := range rows {
			order = append(order, k)
		}
		sort.Strings(order)
		w := &nsTableWriter{out: out}
		for _, k := range order {
			if e := w.add([]byte(k), rows[k]); e != nil {
				t.Fatal(e)
			}
		}
		if e := w.flush(); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := out.bw.Write(tail); e != nil {
		t.Fatal(e)
	}
	if e := out.bw.Flush(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func cd390Put(s *Store, k string, p []byte) error {
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
	return e
}
