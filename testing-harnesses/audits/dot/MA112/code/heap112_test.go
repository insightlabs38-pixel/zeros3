package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma112Inputs(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, g := range strings.Split(os.Getenv("MA112_CLR"), ":") {
		m, e := filepath.Glob(g)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, m...)
	}
	if len(out) == 0 {
		t.Skip("set MA112_CLR")
	}
	return out
}
func ma112Read(t testing.TB, p string) ([]byte, *repCLFile) {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	f, e := repCLParse(bytes.NewReader(b), int64(len(b)), repCLLimits{})
	if e != nil {
		t.Fatal(e)
	}
	return b, f
}

type ma112Reader struct {
	r       *bytes.Reader
	h       hash.Hash
	i, fail int
}

func (r *ma112Reader) ReadAt(p []byte, off int64) (int, error) {
	r.i++
	if r.fail == r.i {
		n, _ := r.r.ReadAt(p[:len(p)/2], off)
		fmt.Fprintf(r.h, "%d:%d:%d:fail\n", off, len(p), n)
		return n, errors.New("MA112 receipt")
	}
	n, e := r.r.ReadAt(p, off)
	fmt.Fprintf(r.h, "%d:%d:%d:%v\n", off, len(p), n, e)
	return n, e
}
func ma112Hash(h hash.Hash, entries []repCLBlobEntry) {
	for _, es := range entries {
		var b [12]byte
		binary.LittleEndian.PutUint32(b[:], es.Off)
		binary.LittleEndian.PutUint32(b[4:], es.DataOff)
		binary.LittleEndian.PutUint32(b[8:], es.Len)
		h.Write(b[:])
	}
}
func TestMA112Contexts(t *testing.T) {
	for _, p := range ma112Inputs(t) {
		d, f := ma112Read(t, p)
		trace := sha256.New()
		var nb, nu, nbs, nus, probes int
		var rows int64
		for _, t := range f.Tables {
			rows += int64(t.Rows)
		}
		for fail := range 6 {
			r := &ma112Reader{r: bytes.NewReader(d), h: trace, fail: fail}
			s := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
			c, e := repCLnewCtxAt(f, s, 3)
			fmt.Fprintf(trace, "%d:%d:%v\n", fail, r.i, e)
			if e != nil {
				if fail == 0 {
					t.Fatal(p, e)
				}
				continue
			}
			ma112Hash(trace, c.Blobs)
			ma112Hash(trace, c.USes)
			if fail != 0 {
				continue
			}
			nb, nu, nbs, nus = len(c.Blobs), len(c.USes), len(c.blob), len(c.us)
			for i, tc := range []struct {
				heap []byte
				rows []repCLBlobEntry
			}{{c.blob, c.Blobs}, {c.us, c.USes}} {
				for off := 0; off <= len(tc.heap); off++ {
					j, ok := ma112Lookup(c.HV, uint32(off), i == 1)
					if ok {
						if j < 0 || j >= len(tc.rows) || tc.rows[j].Off != uint32(off) {
							t.Fatal("entry lookup", p, i, off, j)
						}
					} else {
						j = -1
					}
					var b [4]byte
					binary.LittleEndian.PutUint32(b[:], uint32(j))
					trace.Write(b[:])
					probes++
				}
			}
			for i, ids := range c.IDs {
				if len(ids) != int(f.Tables[i].Rows) || len(c.state[i]) != len(ids) || cap(ids) != len(ids) || cap(c.state[i]) != len(ids) {
					t.Fatal("row geometry")
				}
			}
		}
		t.Logf("heap112\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%x", filepath.Base(p), rows, nb, nu, nbs, nus, probes, trace.Sum(nil))
	}
}

func TestMA112HeapControl(t *testing.T) {
	h := sha256.New()
	n := 0
	check := func(b []byte) {
		e, err := repCLlimitedHeapEntries(b)
		fmt.Fprintf(h, "%d:%d:%v\n", len(b), len(e), err)
		ma112Hash(h, e)
		n++
	}
	for i := range 256 {
		for m := range 29 {
			for _, c := range []byte{0, 1, 0x7f, 0xff} {
				b := append([]byte{byte(i)}, bytes.Repeat([]byte{c}, m)...)
				check(b)
			}
		}
	}
	r := rand.New(rand.NewSource(112))
	for i := range 16000 {
		k := make([]byte, i%128)
		r.Read(k)
		if i%6 == 0 {
			for j := 1; j < len(k); j += 2 {
				k[j] = 0
			}
		}
		check(k)
	}
	for _, n := range []int{262143, 262144, 262145, 262146} {
		check(make([]byte, n))
	}
	t.Logf("control112\t%d\t%x", n, h.Sum(nil))
}

var ma112Context *repCLCtx
var ma112Result int

func BenchmarkMA112Context(b *testing.B) {
	for _, p := range ma112Inputs(b) {
		data, f := ma112Read(b, p)
		for _, key := range []string{"decode", "at", "lookup"} {
			b.Run(key+"/"+filepath.Base(p), func(b *testing.B) {
				var c *repCLCtx
				var positions []uint32
				if key == "lookup" {
					var e error
					c, e = repCLnewCtxDecode(f, data, 3)
					if e != nil {
						b.Fatal(e)
					}
					n := len(c.blob)
					r := rand.New(rand.NewSource(112))
					for i := range 16000 {
						q := uint32(0)
						if n > 0 {
							q = uint32(r.Intn(n))
						}
						if i%2 == 0 && len(c.Blobs) > 0 {
							q = c.Blobs[i%len(c.Blobs)].Off
						}
						positions = append(positions, q)
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					var e error
					switch key {
					case "decode":
						ma112Context, e = repCLnewCtxDecode(f, data, 3)
					case "at":
						src := &repCLclrSource{r: bytes.NewReader(data), size: int64(len(data)), lo: -1}
						ma112Context, e = repCLnewCtxAt(f, src, 3)
					case "lookup":
						n := 0
						for _, q := range positions {
							j, ok := ma112Lookup(c.HV, q, false)
							if ok {
								n += j + 1
							}
						}
						ma112Result = n
					}
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
