package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type runBlock2289 struct {
	start, n int
	runs     []repIRRun
}
type collect2289 struct {
	blocks  []runBlock2289
	current runBlock2289
	lits    uint32
}

func (c *collect2289) BeginBlock(b *repDFBlock) error {
	c.current = runBlock2289{start: b.PlainOff}
	c.lits = 0
	return nil
}
func (c *collect2289) Token(t repDFToken) error {
	if t.IsLiteral() {
		c.lits++
	} else {
		c.current.runs = append(c.current.runs, repIRRun{Lits: c.lits, M: t})
		c.lits = 0
	}
	return nil
}
func (c *collect2289) StoredData(p []byte) error { c.lits += uint32(len(p)); return nil }
func (c *collect2289) EndBlock(b *repDFBlock, _ int) error {
	if c.lits > 0 {
		c.current.runs = append(c.current.runs, repIRRun{Lits: c.lits})
	}
	c.current.n = b.PlainLen
	c.blocks = append(c.blocks, c.current)
	return nil
}

func TestBacklogCurrentExactLongPredictor2289(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	// Two actual source families, plus controlled repeated-source windows.
	repeated := bytes.Repeat(src[1000:1000+(32<<10)], 8)
	for _, data := range []struct {
		name string
		p    []byte
	}{{"source", src[:512<<10]}, {"ELF", elf[:512<<10]}, {"repeated", repeated}} {
		t.Run(data.name, func(t *testing.T) {
			var zipped bytes.Buffer
			w, e := flate.NewWriter(&zipped, 9)
			must(e)
			_, e = w.Write(data.p)
			must(e)
			must(w.Close())
			c := &collect2289{}
			res, e := repDFStreamParse(bytes.NewReader(zipped.Bytes()), repDFNewWindow(65536), c, repDFOptions{MaxOutput: 4 << 20})
			must(e)
			if res.Plain != int64(len(data.p)) {
				t.Fatal("native actual token stream")
			}
			count := 0
			for _, m := range dfxMatchers {
				if !m.long {
					continue
				}
				// One representative highest-chain level for each family.
				if count > 0 {
					familySeen := false
					for _, x := range dfxMatchers {
						if x.id == m.id {
							break
						}
						if x.long && x.family == m.family {
							familySeen = true
							break
						}
					}
					if familySeen {
						continue
					}
				}
				count++
				old := m
				old.long = false
				fast := m
				// Independent per-unit token oracle sourced from actual native DEFLATE.
				for _, b := range c.blocks {
					if b.n == 0 {
						continue
					}
					at := max(0, b.start-dfxWindow)
					p := data.p[at : b.start+b.n]
					start := b.start - at
					a, ac := dfxEncode(&old, p, start, int64(b.start), 0, b.runs)
					z, zc := dfxEncode(&fast, p, start, int64(b.start), 0, b.runs)
					if len(a) > 0 && len(z) > 0 && (!bytes.Equal(a, z) || ac != zc) {
						t.Fatal("exact predictor representation mismatch", m.id, b.start)
					}
					for _, v := range [][]byte{a, z} {
						if len(v) == 0 {
							continue
						}
						var carry repIRcarry
						got, e := dfxDecode(v, p, start, int64(b.start), &carry)
						carry.release()
						must(e)
						if !slices.Equal(got, b.runs) {
							t.Fatal("exact native token replay", m.id, b.start)
						}
					}
				}
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						mm := &old
						if arm == 1 {
							mm = &fast
						}
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						var work int64
						var sum uint64
						valid := 0
						// Query in actual plaintext order with deterministic alternating beat;
						// no compressed size claim, just exact current matcher decisions.
						var carry repIRcarry
						r := dfxStart(mm, data.p, 32768, 32768, &carry)
						stockCarry := repIRcarry{}
						stock := dfxStart(&old, data.p, 32768, 32768, &stockCarry)
						for q := 32768; q < min(len(data.p)-266, 32768+65536); q += 3 {
							beat := 0
							if q%8 == 0 {
								beat = 5
							} else if q%8 == 2 {
								beat = 17
							}
							l, d := r.find(q, beat)
							ol, od := stock.find(q, beat)
							if l != ol || d != od {
								t.Fatal("exact search result", m.id, q, beat, l, d, ol, od)
							}
							if l > 0 {
								valid++
							}
							sum += uint64(l) * uint64(d+1)
						}
						work = r.work
						carry.release()
						stockCarry.release()
						runtime.ReadMemStats(&after)
						t.Logf("id=%d family=%d arm=%d rep=%d valid=%d checksum=%d work=%d alloc=%d wall=%s", m.id, m.family, arm, rep, valid, sum, work, after.TotalAlloc-before.TotalAlloc, time.Since(start))
					}
				}
			}
			if count < 3 {
				t.Fatal("insufficient real matcher families", count)
			}
		})
	}
}
