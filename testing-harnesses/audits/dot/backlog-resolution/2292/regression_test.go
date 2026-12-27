package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

type copyStep2292 struct {
	t      repDFToken
	stored []byte
}
type copyCollect2292 struct{ steps []copyStep2292 }

func (c *copyCollect2292) BeginBlock(*repDFBlock) error { return nil }
func (c *copyCollect2292) Token(t repDFToken) error {
	c.steps = append(c.steps, copyStep2292{t: t})
	return nil
}
func (c *copyCollect2292) StoredData(p []byte) error {
	c.steps = append(c.steps, copyStep2292{stored: bytes.Clone(p)})
	return nil
}
func (c *copyCollect2292) EndBlock(*repDFBlock, int) error { return nil }

func copyContig2292(w *repDFWindow, d, n int) bool {
	if n >= 12 && d >= n {
		to, from := int(w.n&w.mask), int((w.n-int64(d))&w.mask)
		if to+n <= len(w.buf) && from+n <= len(w.buf) {
			copy(w.buf[to:to+n], w.buf[from:from+n])
			w.n += int64(n)
			return true
		}
	}
	w.Copy(d, n)
	return false
}

func TestBacklogActualRingCopy2292(t *testing.T) {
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
	for _, s := range []struct {
		name string
		raw  []byte
	}{{"source", src[:2<<20]}, {"ELF", elf[:2<<20]}, {"repeated-source", bytes.Repeat(src[1000:1000+32768], 64)}} {
		for _, level := range []int{1, 6, 9} {
			t.Run(fmt.Sprintf("%s/%d", s.name, level), func(t *testing.T) {
				var z bytes.Buffer
				cw, e := flate.NewWriter(&z, level)
				must(e)
				_, e = cw.Write(s.raw)
				must(e)
				must(cw.Close())
				var c copyCollect2292
				native := repDFNewWindow(32768)
				r, e := repDFStreamParse(bytes.NewReader(z.Bytes()), native, &c, repDFOptions{MaxOutput: 4 << 20})
				must(e)
				if r.Plain != int64(len(s.raw)) {
					t.Fatal("native plaintext length")
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						w := repDFNewWindow(32768)
						var matches, eligible, overlap, wrapped, matchBytes, eligibleBytes int
						// Only measure actual token replay and window operation. Confirm every
						// replay in a separate pass below, not merely the terminal window.
						start := time.Now()
						for _, step := range c.steps {
							if step.stored != nil {
								w.Write(step.stored)
								continue
							}
							if step.t.IsLiteral() {
								w.Put(byte(step.t.Sym()))
								continue
							}
							d, n := step.t.Distance(), step.t.Length()
							if arm == 0 {
								w.Copy(d, n)
							} else {
								copyContig2292(w, d, n)
							}
						}
						elapsed := time.Since(start)
						if w.n != native.n || !bytes.Equal(w.buf, native.buf) {
							t.Fatal("terminal native ring mismatch")
						}
						w = repDFNewWindow(32768)
						for _, step := range c.steps {
							at := w.n
							if step.stored != nil {
								w.Write(step.stored)
							} else if step.t.IsLiteral() {
								w.Put(byte(step.t.Sym()))
							} else {
								d, n := step.t.Distance(), step.t.Length()
								matches++
								matchBytes += n
								if d < n {
									overlap++
								} else if int(w.n&w.mask)+n > len(w.buf) || int((w.n-int64(d))&w.mask)+n > len(w.buf) {
									wrapped++
								}
								if copyContig2292(w, d, n) {
									eligible++
									eligibleBytes += n
								}
							}
							// A stored block can be delivered in >window chunks; verify its native
							// retained suffix and the full stored input against the source.
							if step.stored != nil && !bytes.Equal(step.stored, s.raw[at:w.n]) {
								t.Fatal("stored exact bytes")
							}
							lo := max(at, w.n-int64(len(w.buf)))
							if !bytes.Equal(w.Read(lo, w.n), s.raw[lo:w.n]) {
								t.Fatal("exact token plaintext", at, w.n)
							}
						}
						t.Logf("level=%d arm=%d rep=%d compressed=%d exact=%x matches=%d bytes=%d eligible=%d eligible_bytes=%d overlap=%d wrapped=%d wall=%s", level, arm, rep, z.Len(), sha256.Sum256(s.raw), matches, matchBytes, eligible, eligibleBytes, overlap, wrapped, elapsed)
					}
				}
			})
		}
	}
	// Explicit positions exercise physically overlapping slices from logically
	// disjoint matches, exact distance==ring size, wrap, and repeated overlap.
	for _, at := range []int{32768, 32769, 32890, 65535, 65536, 65537} {
		for _, d := range []int{1, 2, 3, 12, 40, 258, 32750, 32768} {
			for _, n := range []int{3, 12, 40, 258} {
				a, b := repDFNewWindow(32768), repDFNewWindow(32768)
				a.Write(src[:at])
				b.Write(src[:at])
				a.Copy(d, n)
				copyContig2292(b, d, n)
				if a.n != b.n || !bytes.Equal(a.buf, b.buf) {
					t.Fatal("ring geometry", at, d, n)
				}
			}
		}
	}
}
