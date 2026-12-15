package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ma3740Detach bool
var ma3740Quote, ma3740Copies, ma3740Retained atomic.Int64

func ma3740Pad(t *testing.T, orig []byte) []byte {
	r, e := zip.NewReader(bytes.NewReader(orig), int64(len(orig)))
	mustOK(t, e)
	var dst bytes.Buffer
	w := zip.NewWriter(&dst)
	for _, f := range r.File {
		mustOK(t, w.Copy(f))
	}
	for i := range 5 {
		out, e := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("model-fill/%d", i), Method: zip.Store, Comment: strings.Repeat("c", 48000)})
		mustOK(t, e)
		_, e = out.Write([]byte("retained metadata pressure control"))
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return dst.Bytes()
}

func ma3740Key(c *repCall, k int) [32]byte {
	var id [37]byte
	copy(id[:], c.ID[:])
	id[32] = 'Z'
	binary.LittleEndian.PutUint32(id[33:], uint32(k))
	return sha256.Sum256(id[:])
}

func TestMA3740Retained(t *testing.T) {
	defer func() { ma3740Detach = false }()
	for _, family := range []string{"pydantic-core", "sqlglot"} {
		t.Run(family, func(t *testing.T) {
			orig, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
			mustOK(t, e)
			const baseline = 0
			tested := 0
			for _, stress := range []bool{false, true} {
				raw := orig
				if stress {
					raw = ma3740Pad(t, orig)
				}
				l := newAuthLab(t)
				env, c, _, done := f34ZipCall(t, l, "archive", raw)
				defer done()
				env.Cache = nil
				segs, e := zipParse(c)
				mustOK(t, e)
				table := ma3740Quote.Load()
				k, seek, payload := -1, int64(0), 0
				for i, s := range segs {
					if len(s.index) == 0 || len(s.units) < 2 || s.outLen < 256 {
						continue
					}
					sk, e := repIRParseSkeleton(s.skel, int(max(s.plainLen, 1)))
					mustOK(t, e)
					if sk.Codec != repIRPred {
						continue
					}
					quote := int64(len(s.skel)) + 224*int64(len(sk.Blocks)) + 80*int64(len(sk.Units)) + 4096
					m := 0
					for _, u := range s.units {
						m += len(u)
					}
					if quote < table && m <= s.ma3740Backing/4 && (k < 0 || s.outLen > segs[k].outLen) {
						k, seek, payload = i, quote, m
					}
				}
				if k < 0 {
					t.Logf("MA3740 unavailable stress=%t table=%d", stress, table)
					continue
				}
				tested++
				q := segs[k]
				pos, size := q.out+q.outLen/5, min(4096, q.outLen/5)
				for _, cap := range []int64{4 * seek, 32 << 20} {
					rounds := 3
					if os.Getenv("MA3740_RACE") == "1" {
						rounds = 1
					}
					for r := 0; r < rounds; r++ {
						arms := []int{0, 1, 2}
						if r%2 != 0 {
							arms = []int{2, 1, 0}
						}
						for _, a := range arms {
							env.Cache = newRepReadCache(cap)
							ma3740Detach = a == 1
							ma3740Copies.Store(0)
							ma3740Retained.Store(0)
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							start := time.Now()
							var out bytes.Buffer
							mustOK(t, zipReadRange(c, pos, size, &out))
							ns := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&after)
							if !bytes.Equal(out.Bytes(), raw[pos:pos+size]) {
								t.Fatal("cold compressed bytes changed")
							}
							_, tableAdmitted := env.Cache.derived[c.ID]
							_, seekAdmitted := env.Cache.derived[ma3740Key(c, k)]
							if tableAdmitted != (cap == 32<<20) || !seekAdmitted {
								t.Fatalf("table=%t seeker=%t incorrect pressure", tableAdmitted, seekAdmitted)
							}
							expect, copies := q.ma3740Backing, int64(baseline)
							if !tableAdmitted && a == 1 {
								expect, copies = payload, 1
							}
							if ma3740Copies.Load() != copies || ma3740Retained.Load() != int64(expect) {
								t.Fatal("wrong ownership route")
							}
							out.Reset()
							mustOK(t, zipReadRange(c, pos, size, &out))
							if !bytes.Equal(out.Bytes(), raw[pos:pos+size]) || ma3740Copies.Load() != copies {
								t.Fatal("warm seeker grew or read differently")
							}
							t.Logf("MA3740 price family=%s stress=%t cap=%d r=%d arm=%d table=%d seek=%d pinnedUnitBacking=%d ns=%d allocated=%d", family, stress, cap, r, a, table, seek, expect, ns, after.TotalAlloc-before.TotalAlloc)
						}
					}
				}
			}
			if tested == 0 {
				t.Fatal("no pressure fixture with admitted seeker")
			}
			t.Log("MA3740 exact: real compression bytes under independent table/seeker admission")
		})
	}
}

func TestMA3754Heap(t *testing.T) {
	defer func() { ma3740Detach = false }()
	for _, family := range []string{"pydantic-core", "sqlglot"} {
		t.Run(family, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
			mustOK(t, e)
			l := newAuthLab(t)
			template, c, root, done := f34ZipCall(t, l, "wheel", raw)
			defer done()
			template.Cache = nil
			segs, e := zipParse(c)
			mustOK(t, e)
			table := ma3740Quote.Load()
			key := -1
			var seekCost int64
			for i, z := range segs {
				if len(z.index) == 0 || len(z.units) < 2 || z.outLen < 256 {
					continue
				}
				sk, e := repIRParseSkeleton(z.skel, int(max(z.plainLen, 1)))
				mustOK(t, e)
				if sk.Codec != repIRPred {
					continue
				}
				quote := int64(len(z.skel)) + 224*int64(len(sk.Blocks)) + 80*int64(len(sk.Units)) + 4096
				m := 0
				for _, unit := range z.units {
					m += len(unit)
				}
				if quote < table && m <= z.ma3740Backing/4 && (key < 0 || z.outLen > segs[key].outLen) {
					key, seekCost = i, quote
				}
			}
			if key < 0 {
				t.Fatal("wheel lacks suitable tested seeker")
			}
			q := segs[key]
			off, n := q.out+q.outLen/5, min(4096, q.outLen/5)
			copies, rounds := 64, 3
			if os.Getenv("MA3754_RACE") == "1" {
				copies, rounds = 6, 1
			}
			for _, limit := range []int64{seekCost * 4, 32 << 20} {
				for r := 0; r < rounds; r++ {
					arms := []int{0, 1, 2}
					if r%2 != 0 {
						arms = []int{2, 1, 0}
					}
					for _, a := range arms {
						ma3740Detach = a == 1
						ma3740Copies.Store(0)
						runtime.GC()
						var before, post, live runtime.MemStats
						runtime.ReadMemStats(&before)
						keep := make([]*repReadCache, 0, copies)
						var out bytes.Buffer
						out.Grow(int(n))
						for range copies {
							env := *template
							env.Cache = newRepReadCache(limit)
							fresh, e := env.open(root.Rep)
							mustOK(t, e)
							out.Reset()
							mustOK(t, zipReadRange(fresh, off, n, &out))
							if !bytes.Equal(out.Bytes(), raw[off:off+n]) {
								t.Fatal("compressed body differs")
							}
							_, tableHere := env.Cache.derived[fresh.ID]
							_, seekHere := env.Cache.derived[ma3740Key(fresh, key)]
							if tableHere != (limit == 32<<20) || !seekHere {
								t.Fatal("unexpected table or seeker admission")
							}
							keep = append(keep, env.Cache)
						}
						runtime.ReadMemStats(&post)
						runtime.GC()
						runtime.GC()
						runtime.ReadMemStats(&live)
						runtime.KeepAlive(keep)
						count := int64(0)
						if a == 1 && limit != 32<<20 {
							count = int64(copies)
						}
						if count != ma3740Copies.Load() {
							t.Fatal("unexpected detachment routing")
						}
						t.Logf("MA3754 price family=%s cap=%d r=%d arm=%d caches=%d retained=%d allocated=%d", family, limit, r, a, copies, int64(live.HeapAlloc)-int64(before.HeapAlloc), post.TotalAlloc-before.TotalAlloc)
					}
				}
			}
			t.Log("MA3754 exact: original bytes and confirmed actual retained seekers")
		})
	}
}
