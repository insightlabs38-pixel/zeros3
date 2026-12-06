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

func init() {
	ma109Run = os.Getenv("MA109_RUN") == "1"
	ma109Word = os.Getenv("MA109_WORD") == "1"
	ma109ValueRead = os.Getenv("MA109_VALUE") == "1"
}

type ma109Reader struct {
	r           *bytes.Reader
	trace       hash.Hash
	count, stop int
}

func (r *ma109Reader) ReadAt(b []byte, off int64) (int, error) {
	var e [16]byte
	binary.LittleEndian.PutUint64(e[:], uint64(off))
	binary.LittleEndian.PutUint64(e[8:], uint64(len(b)))
	_, _ = r.trace.Write(e[:])
	r.count++
	if r.count == r.stop {
		return 0, errors.New("test unavailable source")
	}
	return r.r.ReadAt(b, off)
}

func TestMA109WordOracle(t *testing.T) {
	for n := 1; n <= 32; n++ {
		for i := 0; i < n; i++ {
			for v := 0; v < 256; v++ {
				data := bytes.Repeat([]byte{0x80}, n)
				data[i] = byte(v)
				a, b := repDXdebugPrefix(data, false), repDXdebugPrefix(data, true)
				expected := n
				if v < 10 {
					expected = i
				}
				if a != expected || b != expected {
					t.Fatal(n, i, v, a, b, expected)
				}
			}
		}
	}
	t.Log("135168 independent byte/position controls")
}

func TestMA109DebugBudget(t *testing.T) {
	buf := make([]byte, (128<<10)+4096)
	scratch := make([]byte, 64<<10)
	r := &ma109Reader{r: bytes.NewReader(buf), trace: sha256.New()}
	h := sha256.New()
	count := 0
	for _, off := range []int64{2, 65530, 65534, 65535, 65536, 65537, 131069} {
		for _, n := range []int{0, 1, 6, 7, 8, 9, 127, 128, 129, 1024} {
			for _, limit := range []int{0, 1, 512, n, n + 2, n + 5, n + 512} {
				for _, mode := range []int{0, 1, 2, 3, 4} {
					buf[off], buf[off+1] = 0, 0
					for i := 0; i < n; i++ {
						buf[off+2+int64(i)] = uint8(10 + i%246)
					}
					buf[off+2+int64(n)] = 9
					buf[off+3+int64(n)] = 2
					buf[off+4+int64(n)] = 0
					r.count = 0
					r.stop = 0
					r.trace.Reset()
					if mode >= 3 {
						r.stop = mode - 2
					}
					s := &repDXwalkSource{r: r, size: int64(len(buf)), lo: -1, buf: scratch[:0]}
					if mode == 1 {
						_ = s.span(off-1, 1)
					}
					if mode == 2 {
						s = repDXownedWalkSource(buf)
					}
					f := &repDXFile{Size: int64(len(buf)), Lim: repDXLimits{MaxLEB: 5, MaxDebugOps: limit}}
					callback := 0
					w := &repDXwalker{data: s, f: f, w: &repDXWalked{}, visit: func(x repDXSlot) error {
						callback++
						fmt.Fprintf(h, "slot:%d:%d:%d\n", x.Off, x.Val, x.Len)
						return nil
					}}
					w.cnt[repDXSpString] = 32
					c := &repDXcur{b: s, p: off, end: off + int64(n) + 5, lim: &f.Lim}
					w.debugInfo(c, true)
					fmt.Fprintf(h, "%d/%d/%d/%d/%d/%d/%v/%v/%d/%x\n", off, n, limit, mode, c.p, callback, c.err, s.err, r.count, r.trace.Sum(nil))
					count++
				}
			}
		}
	}
	t.Logf("control109 cases=%d digest=%x", count, h.Sum(nil))
}

var ma109Sink *repDXWalked

func BenchmarkMA109Walk(b *testing.B) {
	for _, p := range ma100Files(b) {
		if !strings.HasSuffix(p, ".dex") {
			continue
		}
		data, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(data), int64(len(data)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		b.Run(filepath.Base(p), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w, e := repDXWalkAtVisit(f, bytes.NewReader(data), repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
				if e != nil {
					b.Fatal(e)
				}
				ma109Sink = w
			}
		})
	}
}
