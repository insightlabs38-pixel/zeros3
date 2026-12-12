package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMA2065PublishedDictionaryShapes(t *testing.T) {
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
					dictBytes += len(out)
					finalCaps += cap(make([]byte, len(out)))
				}
			}
			t.Logf("MA2065 row family=%s one_window=%t frames=%d primed=%d dict_bytes=%d segments=%v grown_allocs=%d grown_capacity=%d exact_capacity=%d", family, win, nFrames, dicts, dictBytes, histogram, growthAllocs, growthCaps, finalCaps)
		}
	}
}
