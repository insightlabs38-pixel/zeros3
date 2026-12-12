package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMA2068DescriptorReuseBudget(t *testing.T) {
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
			nFrames, dicts, dictBytes := 0, 0, 0
			var saved [3]int
			twoRead, twoReuse := 0, 0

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
				var recents [3][]string
				last := ""
				lastIndex := -2
				for i, f := range h.frames {
					nFrames++
					if f.mode&xdModeDict == 0 {
						continue
					}
					dicts++
					segs, _, e := xdParseDictDesc(&h, blob[f.poff:f.poff+f.plen])
					if e != nil {
						t.Fatal("descriptor", e)
					}
					key := fmt.Sprint(segs)
					n := 0
					for _, v := range segs {
						n += int(v.n)
					}
					dictBytes += n
					if i == lastIndex+1 {
						twoRead += n
						if last == key {
							twoReuse += n
						}
					}
					last, lastIndex = key, i
					for j, k := range []int{1, 2, 4} {
						q := recents[j]
						if at := slices.Index(q, key); at >= 0 {
							saved[j] += n
							q = slices.Delete(q, at, at+1)
						}
						q = append(q, key)
						if len(q) > k {
							q = q[len(q)-k:]
						}
						recents[j] = q
					}
				}
			}
			t.Logf("MA2068 row family=%s one_window=%t frames=%d primed=%d dict_bytes=%d saved_1_2_4=%v adjacent_primed_bytes=%d adjacent_exact_reuse=%d", family, win, nFrames, dicts, dictBytes, saved, twoRead, twoReuse)
		}
	}
}
