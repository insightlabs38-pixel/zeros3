package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type ma2067Case struct {
	d    *authDeltaBody
	seg  []xdDictSeg
	want []byte
}

func TestMA2067NativeDictionaryAssembly(t *testing.T) {
	for _, family := range []string{"curl", "nginx", "zstd"} {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("archive panel required")
		}
		a, b, c := lr651Tar(t, paths[1]), lr651Tar(t, paths[2]), lr651Tar(t, paths[3])
		var names []string
		for k, v := range c {
			if len(v) >= 8192 && a[k] != nil && b[k] != nil && !bytes.Equal(v, b[k]) {
				names = append(names, k)
			}
		}
		slices.SortFunc(names, func(a, b string) int {
			if d := len(c[b]) - len(c[a]); d != 0 {
				return d
			}
			return strings.Compare(a, b)
		})
		if len(names) < 8 {
			t.Fatal("insufficient evolving files")
		}
		for _, win := range []bool{false, true} {
			nFrames, dicts, dictBytes, growthAllocs, growthCaps, finalCaps := 0, 0, 0, 0, 0, 0
			histogram := make([]int, xdDictMaxSegs+1)
			var cases []ma2067Case
			for _, name := range []string{names[0], names[1], names[2], names[3], names[len(names)/3], names[len(names)/2]} {
				src, target := [][]byte{b[name], a[name]}, c[name]
				ix, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
				if e != nil {
					t.Fatal(e)
				}
				o := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote: true, dict: true, dictWindow: win}
				blob, refs, e := xdEncodeOpsPol(df16Srcs(src), xdFromDw(ix.MatchLocal(target, 32)), target, sha256.Sum256(target), o)
				if e != nil {
					t.Fatal(e)
				}
				ordered := make([][]byte, len(refs))
				for i, r := range refs {
					for _, b := range src {
						if sha256.Sum256(b) == r.SHA {
							ordered[i] = b
							break
						}
					}
					if ordered[i] == nil {
						t.Fatal("base mapping")
					}
				}
				decoded, e := df16EngineDecode(blob, ordered)
				if e != nil || !bytes.Equal(decoded, target) {
					t.Fatal("exact native restore", e)
				}
				h, more, e := xdParseHeader(blob)
				if e != nil || more {
					t.Fatal("header", e)
				}
				for _, f := range h.frames {
					nFrames++
					if f.mode&xdModeDict == 0 {
						continue
					}
					dicts++
					segs, _, e := xdParseDictDesc(&h, blob[f.poff:f.poff+f.plen])
					if e != nil {
						t.Fatal("descriptor", e)
					}
					histogram[len(segs)]++
					var out []byte
					for _, s := range segs {
						orig := cap(out)
						out = append(out, ordered[s.base][s.off:s.off+s.n]...)
						if cap(out) != orig {
							growthAllocs++
							growthCaps += cap(out)
						}
					}
					d := &authDeltaBody{c: &authCtx{}, rec: &authRecord{}}
					for _, b := range ordered {
						d.bases = append(d.bases, bytes.NewReader(b))
					}
					stock, e := ma2067StockDict(d, segs)
					if e != nil || !bytes.Equal(stock, out) {
						t.Fatal("stock dictionary mismatch", e)
					}
					got, e := d.dict(segs)
					if e != nil || !bytes.Equal(got, out) {
						t.Fatal("candidate dictionary mismatch", e)
					}
					if d.c.st.dicts.Load() != 2 || d.c.st.dictBytes.Load() != 2*int64(len(out)) {
						t.Fatal("counter mismatch")
					}
					cases = append(cases, ma2067Case{d, segs, out})
					dictBytes += len(out)
					finalCaps += cap(make([]byte, len(out)))
				}
			}
			for rep := range 7 {
				for arm := range 2 {
					v := (rep + arm) % 2
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					for range 16 {
						for _, c := range cases {
							var got []byte
							var e error
							if v == 0 {
								got, e = ma2067StockDict(c.d, c.seg)
							} else {
								got, e = c.d.dict(c.seg)
							}
							if e != nil || len(got) != len(c.want) {
								t.Fatal("repeated native read", e)
							}
						}
					}
					nt := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA2067 row family=%s one_window=%t repeat=%d candidate=%d cases=%d ns=%d alloc=%d", family, win, rep, v, len(cases), nt, b.TotalAlloc-a.TotalAlloc)
				}
			}
			t.Logf("MA2067 ledger family=%s one_window=%t frames=%d primed=%d dict_bytes=%d segments=%v grown_allocs=%d grown_capacity=%d exact_capacity=%d", family, win, nFrames, dicts, dictBytes, histogram, growthAllocs, growthCaps, finalCaps)
		}
	}
}

func TestMA2067ShortDictionarySource(t *testing.T) {
	for _, fn := range []func(*authDeltaBody, []xdDictSeg) ([]byte, error){ma2067StockDict, (*authDeltaBody).dict} {
		d := &authDeltaBody{c: &authCtx{}, rec: &authRecord{}, bases: []authBody{bytes.NewReader([]byte("abcdefgh"))}}
		out, e := fn(d, []xdDictSeg{{0, 0, 2}, {0, 5, 5}})
		if e != errDelta || out != nil {
			t.Fatal("short input", out, e)
		}
		if d.c.st.dicts.Load() != 0 {
			t.Fatal("short read must not be counted as completion")
		}
		if out, e := fn(d, []xdDictSeg{{0, 8, 1}}); e != errDelta || out != nil || e == io.EOF {
			t.Fatal("short end", e)
		}
	}
}
func ma2067StockDict(d *authDeltaBody, segs []xdDictSeg) ([]byte, error) {
	var out []byte
	for _, s := range segs {
		at := len(out)
		out = append(out, make([]byte, s.n)...)
		if n, err := d.bases[s.base].ReadAt(out[at:], s.off); int64(n) != s.n {
			if err == nil || err == io.EOF {
				err = errDelta
			}
			return nil, err
		}
	}
	d.c.st.dicts.Add(1)
	d.c.st.dictBytes.Add(int64(len(out)))
	if d.c.trace != nil {
		d.c.trace('d', d.rec.SHA, 0, int64(len(out)))
	}
	return out, nil
}
