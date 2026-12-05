package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type ma95Mem struct {
	m     map[repPQID][]byte
	trace []repPQID
}

func (m *ma95Mem) get(id repPQID) ([]byte, error) {
	m.trace = append(m.trace, id)
	b, ok := m.m[id]
	if !ok {
		return nil, io.EOF
	}
	return b, nil
}

type ma95Stream struct {
	raw      []byte
	m        *ma95Mem
	r        *repPQRecipe
	n, width int
}

func ma95MakeStream(t testing.TB, n, w, groups int, mode repPQCutMode) ma95Stream {
	t.Helper()
	m := &ma95Mem{m: map[repPQID][]byte{}}
	opts := repPQOptions{Target: 4096, Cut: mode, FixedCount: groups}
	s := repPQnewStream("value", &opts, func(_ string, id repPQID, b []byte) error {
		if id != sha256.Sum256(b) {
			t.Fatal("component digest")
		}
		if _, had := m.m[id]; !had {
			m.m[id] = bytes.Clone(b)
		}
		return nil
	})
	phys := repPQTFixedLen
	if w == 1 {
		phys = repPQTBoolean
	}
	raw := make([]byte, n*w)
	for i := 0; i < n; i++ {
		dst := raw[i*w : (i+1)*w]
		if w == 1 {
			dst[0] = byte(i / 7 % 2)
		} else {
			for j := range dst {
				dst[j] = byte(((i*1773 + j*22) ^ (i >> 3)) >> (j % 11))
			}
		}
		if e := s.add(dst, 1); e != nil {
			t.Fatal(e)
		}
		if mode == repPQCutPage && i%797 == 796 {
			if e := s.endPage(); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e := s.finish(); e != nil {
		t.Fatal(e)
	}
	r := &repPQRecipe{Cols: []repPQColRec{{Phys: phys, TypeLen: w, HasV: true, V: repPQstreamRef{nodes: s.nodes, total: uint64(n)}}}}
	return ma95Stream{raw, m, r, n, w}
}
func TestMA95ValueWindows(t *testing.T) {
	lim := repPQLimits{Hard: true}.norm()
	for _, w := range []int{1, 4, 8, 13, 31} {
		for _, mode := range []repPQCutMode{repPQCutContent, repPQCutFixed, repPQCutPage, repPQCutRecord} {
			n := 32781
			g := 257
			if mode == repPQCutRecord {
				n = 2057
			}
			s := ma95MakeStream(t, n, w, g, mode)
			d := repPQnewDecoder(s.r, s.m.get, lim)
			points := [][2]int{{0, 0}, {0, min(128, n)}, {g - 1, min(g+11, n-g+1)}, {n - 21, 21}, {n, 0}, {0, 0}}
			r := rand.New(rand.NewSource(int64(w)*17 + int64(mode)))
			for range 96 {
				i := r.Intn(n)
				points = append(points, [2]int{i, min(n-i, 1+r.Intn(4097))})
			}
			h0, h1 := sha256.New(), sha256.New()
			for _, q := range points {
				from, num := q[0], q[1]
				if e := d.position(0, uint64(from), 0, false); e != nil {
					t.Fatal(w, mode, q, e)
				}
				v, e := d.readValues(&d.cols[0], num)
				if e != nil || v.n != num || !bytes.Equal(v.buf, s.raw[from*w:(from+num)*w]) {
					t.Fatal(w, mode, q, e)
				}
				h0.Write(v.buf)
			}
			for _, z := range s.m.trace {
				h1.Write(z[:])
			}
			t.Logf("windows width=%d cut=%d requests=%d bytes=%x ordered-fetch=%x reads=%d", w, mode, len(points), h0.Sum(nil), h1.Sum(nil), len(s.m.trace))
		}
	}
}
func TestMA95NodeFraming(t *testing.T) {
	for _, n := range []int{0, 1, 8, 63, 64, 127, 128, 255, 256} {
		next := make([]repPQentry, n)
		for i := range next {
			next[i] = repPQentry{sha256.Sum256([]byte(fmt.Sprint(i))), uint64(1) << uint(i%62)}
		}
		// Keep the test's aggregate safely below the authenticated stream total cap.
		for i := range next {
			next[i].items = 1 + (next[i].items % 1048576)
		}
		out := binary.AppendUvarint(nil, uint64(n))
		for _, e := range next {
			out = append(out, e.id[:]...)
			out = binary.AppendUvarint(out, e.items)
		}
		got, e := repPQparseNode(out, 256)
		if e != nil || len(got) != n {
			t.Fatal(n, e, len(got))
		}
		for i := range got {
			if got[i] != next[i] {
				t.Fatal(n, i)
			}
		}
		if _, e := repPQparseNode(out[:len(out)-1], 256); e == nil {
			t.Fatal("accepted incomplete write", n)
		}
	}
}
func TestMA95Files(t *testing.T) {
	lim := repPQLimits{Hard: true}.norm()
	for _, file := range []string{"base-NONE.parquet", "edit-NONE.parquet", "base-SNAPPY.parquet", "edit-SNAPPY.parquet"} {
		src, e := os.ReadFile(filepath.Join(os.Getenv("MA95_ASSETS"), file))
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []repPQCutMode{repPQCutContent, repPQCutPage, repPQCutFixed} {
			o := repPQOptions{Cut: mode, ColumnClasses: true, Limits: lim, Target: 512, FixedCount: 61}
			w, sz, st, mem, order := ma92encode(t, src, o)
			m := &ma95Mem{m: mem}
			r, e := repPQParseRecipe(w, lim)
			if e != nil {
				t.Fatal(e)
			}
			var b bytes.Buffer
			if _, e := repPQdecodeRange(&b, r, m.get, 0, int64(len(src)), lim); e != nil || !bytes.Equal(src, b.Bytes()) {
				t.Fatal(file, mode, e)
			}
			rangeStats := sha256.New()
			for _, i := range []int{0, 4, len(src)/3 + 77, len(src)/2 - 7, len(src) - 4097, len(src) - 1, len(src)} {
				b.Reset()
				n := min(4096, len(src)-i)
				v, e := repPQdecodeRange(&b, r, m.get, int64(i), int64(n), lim)
				if e != nil || !bytes.Equal(b.Bytes(), src[i:i+n]) {
					t.Fatal(file, mode, i, e)
				}
				fmt.Fprintf(rangeStats, "%+v;", v)
			}
			t.Logf("native %s %d wire=%x order=%x stats=%x total=%d leaves=%d ranges=%x", file, mode, sha256.Sum256(w), order, sha256.Sum256([]byte(fmt.Sprintf("%+v", st))), sz.Total(), len(mem), rangeStats.Sum(nil))
		}
	}
}

var ma95sink int

func BenchmarkMA95Cursor(b *testing.B) {
	lim := repPQLimits{Hard: true}.norm()
	for _, w := range []int{1, 4, 8, 13, 31} {
		for _, g := range []int{64, 1024, 4096} {
			s := ma95MakeStream(b, 131100, w, g, repPQCutFixed)
			for _, take := range []int{1, 128, 4096} {
				b.Run(fmt.Sprintf("w%d/g%d/read%d", w, g, take), func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(take * w))
					dg := repPQnewDecoder(s.r, func(id repPQID) ([]byte, error) { return s.m.m[id], nil }, lim)
					r := rand.New(rand.NewSource(95))
					points := make([]int, 1024)
					for i := range points {
						points[i] = r.Intn(s.n - take + 1)
					}
					it := 0
					for b.Loop() {
						at := points[it%len(points)]
						if e := dg.position(0, uint64(at), 0, false); e != nil {
							b.Fatal(e)
						}
						x, e := dg.readValues(&dg.cols[0], take)
						if e != nil || x.n != take {
							b.Fatal(e)
						}
						ma95sink += len(x.buf)
						it++
					}
				})
			}
		}
	}
}
func BenchmarkMA95Native(b *testing.B) {
	lim := repPQLimits{Hard: true}.norm()
	for _, f := range []string{"base-NONE.parquet", "base-SNAPPY.parquet"} {
		x, e := os.ReadFile(filepath.Join(os.Getenv("MA95_ASSETS"), f))
		if e != nil {
			b.Fatal(e)
		}
		o := repPQOptions{Cut: repPQCutContent, Limits: lim, Target: 512, ColumnClasses: true}
		w, _, _, mem, _ := ma92encode(b, x, o)
		get := func(id repPQID) ([]byte, error) {
			v, ok := mem[id]
			if !ok {
				return nil, io.EOF
			}
			return v, nil
		}
		r, e := repPQParseRecipe(w, lim)
		if e != nil {
			b.Fatal(e)
		}
		// Find the highest page of the most expensive fixed-width physical value
		// stream after it has already progressed beyond the first group.
		mat := map[int]int{}
		for i, s := range r.Segs {
			if s.Kind == repPQSegData && s.Present > 512 && r.Cols[s.Col].Phys == repPQTDouble {
				mat[s.Col] = i
			}
		}
		chosen := -1
		for _, v := range mat {
			chosen = max(chosen, v)
		}
		if chosen < 0 {
			b.Fatal("missing original page", f)
		}
		start := r.Segs[chosen].Off + 11
		b.Run(f+"/later-double-4k", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := repPQdecodeRange(io.Discard, r, get, start, 4096, lim); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f+"/whole", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(x)))
			for b.Loop() {
				if _, e := repPQdecodeRange(io.Discard, r, get, 0, int64(len(x)), lim); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f+"/ingest", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(x)))
			for b.Loop() {
				if _, _, _, e := repPQEncode(bytes.NewReader(x), int64(len(x)), o, func(string, repPQID, []byte) error { return nil }); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
