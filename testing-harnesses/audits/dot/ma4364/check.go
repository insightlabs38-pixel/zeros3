package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

type sqlite4364Src map[[32]byte][]byte

func (s sqlite4364Src) Size(k [32]byte) (int64, error) {
	v, ok := s[k]
	if !ok {
		return 0, io.EOF
	}
	return int64(len(v)), nil
}
func (s sqlite4364Src) ReadAt(k [32]byte, b []byte, off int64) (int, error) {
	v := s[k]
	if off >= int64(len(v)) {
		return 0, io.EOF
	}
	n := copy(b, v[off:])
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

type sqlite4364Pref struct {
	sqlite4364Src
	calls [][][32]byte
	reads []sqlite4364Read
}

type sqlite4364Read struct {
	k         [32]byte
	off       int64
	requested int
}

func (s *sqlite4364Pref) ReadAt(k [32]byte, b []byte, off int64) (int, error) {
	s.reads = append(s.reads, sqlite4364Read{k, off, len(b)})
	return s.sqlite4364Src.ReadAt(k, b, off)
}
func (s *sqlite4364Pref) Prefetch(v [][32]byte) {
	s.calls = append(s.calls, append([][32]byte(nil), v...))
}
func (s *sqlite4364Pref) PrefetchSet(v [][32]byte) { s.Prefetch(v) }

type sqlite4364Writer struct {
	bytes.Buffer
	calls int
	fail  int
}

var sqlite4364Stop = errors.New("fixture writer stopped")

func (w *sqlite4364Writer) Write(b []byte) (int, error) {
	w.calls++
	if w.calls == w.fail {
		return 0, sqlite4364Stop
	}
	return w.Buffer.Write(b)
}

func TestSQLite4364Range(t *testing.T) {
	for _, name := range []string{"real", "geometry"} {
		raw, err := os.ReadFile(os.Getenv("MA4364_DB"))
		if err != nil {
			t.Fatal(err)
		}
		if name == "geometry" {
			raw = append(bytes.Clone(raw[:4096]), make([]byte, 3*4096+19)...)
			for j := 4096; j < len(raw); j++ {
				if j%4096 > 4 {
					raw[j] = byte(j)
				}
			}
		}
		m := sqlite4364Src{}
		head, nodes, err := sqliteEncode(bytes.NewReader(raw), int64(len(raw)), func(id [32]byte, b []byte, _ bool) error { m[id] = bytes.Clone(b); return nil })
		if err != nil {
			t.Fatal(err)
		}
		rep := &repObject{Kind: repKindSQLite, Size: int64(len(raw)), Recipe: head}
		for _, id := range nodes {
			rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: int64(len(m[id]))})
		}
		rc, err := parseSQLiteRecipe(head, nodes)
		if err != nil {
			t.Fatal(err)
		}
		c := &repCall{Rep: rep, env: &repEnv{Src: m}}
		var found int64 = -1
		for k := range nodes {
			ents, e := rc.loadNode(c, int64(k))
			if e != nil {
				t.Fatal(e)
			}
			for j, v := range ents {
				if v.split {
					found = int64(k*rc.fanout + j)
					break
				}
			}
			if found >= 0 {
				break
			}
		}
		if found < 1 {
			t.Fatal("no split page", name)
		}
		at := found * 4096
		cases := [][2]int64{{0, 8}, {at, 4}, {at + 3, 9}, {at + 4, 256}, {at + 71, 23}, {at + 4090, 19}, {int64(len(raw)) - 19, 19}, {0, int64(len(raw))}}
		for _, q := range cases {
			for fail := 0; fail <= 2; fail++ {
				a := &sqlite4364Writer{fail: fail}
				stock := &sqlite4364Pref{sqlite4364Src: m}
				c.env.Src = stock
				e := sqliteReadRange(c, q[0], q[1], a)
				if e == nil && !bytes.Equal(a.Bytes(), raw[q[0]:q[0]+q[1]]) {
					t.Fatal("stock fixture mismatch", name, q)
				}
				for mode := 1; mode < 4; mode++ {
					p := &sqlite4364Pref{sqlite4364Src: m}
					c.env.Src = p
					w := &sqlite4364Writer{fail: fail}
					x := sqliteTrialRange(c, q[0], q[1], w, mode)
					if fmt.Sprint(e) != fmt.Sprint(x) || !bytes.Equal(a.Bytes(), w.Bytes()) || a.calls != w.calls || len(stock.calls) != len(p.calls) {
						t.Fatal("different read/write transcript", name, q, mode, fail, e, x)
					}
					if len(p.reads) != len(stock.reads) {
						t.Fatal("changed source call count", name, q, mode)
					}
					for j, read := range p.reads {
						if read != stock.reads[j] {
							t.Fatal("changed source address/length transcript", j)
						}
					}
					for k := range p.calls {
						if len(p.calls[k]) != len(stock.calls[k]) {
							t.Fatal("changed prefetch width")
						}
						for j, v := range p.calls[k] {
							if v != stock.calls[k][j] {
								t.Fatal("changed prefetch IDs")
							}
						}
					}
				}
			}
		}
		c.env.Src = m
		var old, new runtime.MemStats
		for _, q := range cases[2:6] {
			for mode := 0; mode < 4; mode++ {
				runtime.ReadMemStats(&old)
				for j := 0; j < 128; j++ {
					if err := sqliteTrialRange(c, q[0], q[1], io.Discard, mode); err != nil {
						t.Fatal(err)
					}
				}
				runtime.ReadMemStats(&new)
				t.Logf("sqlite shape=%s off_in_page=%d span=%d arm=%d alloc=%d calls=128", name, q[0]%4096, q[1], mode, new.TotalAlloc-old.TotalAlloc)
			}
		}
	}
}
