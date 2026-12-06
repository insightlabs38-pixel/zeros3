package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma111Paths(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, g := range strings.Split(os.Getenv("MA110_CLR"), ":") {
		m, e := filepath.Glob(g)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, m...)
	}
	if len(out) == 0 {
		t.Skip("set MA110_CLR")
	}
	return out
}

type ma111Reader struct {
	r           *bytes.Reader
	calls, fail int
	h           hash.Hash
}

func (r *ma111Reader) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	n := len(p)
	var e error
	var got int
	if r.calls == r.fail {
		got, _ = r.r.ReadAt(p[:n/2], off)
		e = errors.New("MA111 reader receipt")
	} else {
		got, e = r.r.ReadAt(p, off)
	}
	fmt.Fprintf(r.h, "%d:%d:%d:%v\n", off, n, got, e)
	return got, e
}
func ma111SlotsHash(h hash.Hash, xs []repCLSlot) {
	for _, s := range xs {
		var raw [25]byte
		binary.LittleEndian.PutUint64(raw[:], uint64(s.Off))
		binary.LittleEndian.PutUint32(raw[8:], s.Row)
		binary.LittleEndian.PutUint32(raw[12:], s.Val)
		raw[16] = s.Len
		raw[17] = byte(s.Enc)
		raw[18] = byte(s.Sp)
		raw[19] = byte(s.Lay)
		raw[20] = s.Set
		raw[21] = s.Stream
		raw[22] = s.Table
		raw[23] = s.Col
		raw[24] = byte(s.Self)
		h.Write(raw[:])
	}
}
func ma111File(t testing.TB, p string) ([]byte, *repCLFile, int) {
	t.Helper()
	d, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	f, e := repCLParse(bytes.NewReader(d), int64(len(d)), repCLLimits{})
	if e != nil {
		t.Fatal(e)
	}
	n, e := repCLtableSlotCount(f)
	if e != nil {
		t.Fatal(e)
	}
	return d, f, n
}
func TestMA111Slots(t *testing.T) {
	for _, p := range ma111Paths(t) {
		d, f, n := ma111File(t, p)
		plain, e := repCLcompactTableSlots(f, d, make([]repCLSlot, 0, n))
		if e != nil || len(plain) != n {
			t.Fatal(p, e)
		}
		h := sha256.New()
		var totalReads int
		for opt := range 4 {
			g := *f
			prefix := []repCLSlot(nil)
			capLimit := n
			switch opt {
			case 1:
				if len(plain) > 1 {
					prefix = []repCLSlot{plain[len(plain)-1], plain[0], plain[0]}
					prefix[0].Val++
					prefix[1].Val++
					prefix[2].Val += 2
				}
			case 2:
				capLimit = max(0, n-1)
			case 3:
				changed := false
				for j, tb := range g.Tables {
					if tb.Rows < 2 {
						continue
					}
					var indexes []int
					for i, c := range repCLschema[j] {
						if c.K != repCLKConst {
							indexes = append(indexes, i)
						}
					}
					if len(indexes) < 2 {
						continue
					}
					tb.Cols = append([]repCLColLayout(nil), tb.Cols...)
					tb.Cols[indexes[0]].Off = tb.Cols[indexes[1]].Off
					g.Tables[j] = tb
					changed = true
					break
				}
				if !changed {
					continue
				}
			}
			makeDst := func() []repCLSlot { return append(make([]repCLSlot, 0, capLimit+len(prefix)), prefix...) }
			out, e := repCLcompactTableSlots(&g, d, makeDst())
			fmt.Fprintf(h, "direct %d %d %v\n", opt, len(out), e)
			ma111SlotsHash(h, out)
			for k := range 7 {
				rh := sha256.New()
				r := &ma111Reader{r: bytes.NewReader(d), fail: k, h: rh}
				src := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
				got, e := repCLcompactTableSlotsAt(&g, src, makeDst())
				fmt.Fprintf(h, "at %d %d %d %d %v %v %x\n", opt, k, len(got), r.calls, e, src.err, rh.Sum(nil))
				ma111SlotsHash(h, got)
				totalReads += r.calls
			}
		}
		t.Logf("slots111\t%s\t%d\t%d\t%x", filepath.Base(p), n, totalReads, h.Sum(nil))
	}
}

var ma111Out []repCLSlot

func BenchmarkMA111Slots(b *testing.B) {
	for _, p := range ma111Paths(b) {
		data, f, n := ma111File(b, p)
		for _, opt := range []string{"direct", "at"} {
			b.Run(opt+"/"+filepath.Base(p), func(b *testing.B) {
				dst := make([]repCLSlot, 0, n)
				r := bytes.NewReader(data)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					var e error
					if opt == "direct" {
						ma111Out, e = repCLcompactTableSlots(f, data, dst)
					} else {
						s := repCLclrSource{r: r, size: int64(len(data)), lo: -1}
						ma111Out, e = repCLcompactTableSlotsAt(f, &s, dst)
						if e == nil {
							e = s.err
						}
					}
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
