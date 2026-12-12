package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestLR677EpochAdmission(t *testing.T) {
	type frame struct {
		f   xdFrame
		ops []xdOp
		pr  *xdProg
	}
	var catalogue []frame
	defer ma2090Wide.Store(false)
	defer ma2097Guard.Store(false)

	for _, family := range []string{"curl", "nginx", "zstd"} {
		files, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(files) != 4 {
			t.Fatal("archive corpus")
		}
		a, b, c := lr651Tar(t, files[1]), lr651Tar(t, files[2]), lr651Tar(t, files[3])
		var names []string
		for n, v := range c {
			if len(v) > 8<<10 && a[n] != nil && b[n] != nil && !bytes.Equal(v, b[n]) {
				names = append(names, n)
			}
		}
		slices.SortFunc(names, func(a, b string) int {
			if d := len(c[b]) - len(c[a]); d != 0 {
				return d
			}
			return strings.Compare(a, b)
		})
		if len(names) < 6 {
			t.Fatal("need changed archive sources")
		}

		for _, n := range []string{names[0], names[2], names[4], names[len(names)/2]} {
			src, target := [][]byte{b[n], a[n]}, c[n]
			ix, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			o := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote: true, dict: true}
			blob, refs, e := xdEncodeOpsPol(df16Srcs(src), xdFromDw(ix.MatchLocal(target, 32)), target, sha256.Sum256(target), o)
			if e != nil {
				t.Fatal(e)
			}
			resolved := make([][]byte, len(refs))
			for i, r := range refs {
				for _, b := range src {
					if sha256.Sum256(b) == r.SHA {
						resolved[i] = b
						break
					}
				}
				if resolved[i] == nil {
					t.Fatal("valid dependency required")
				}
			}
			full, e := df16EngineDecode(blob, resolved)
			if e != nil || !bytes.Equal(full, target) {
				t.Fatal("exact native bytes", e)
			}
			h, more, e := xdParseHeader(blob)
			if e != nil || more {
				t.Fatal("header", e)
			}
			dict := func(segs []xdDictSeg) ([]byte, error) {
				var out []byte
				for _, s := range segs {
					out = append(out, resolved[s.base][s.off:s.off+s.n]...)
				}
				return out, nil
			}
			for i, f := range h.frames {
				ops, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], dict)
				if e != nil {
					t.Fatal(e)
				}
				p := xdCompile(f, ops)
				if p == nil || !reflect.DeepEqual(p.ops(nil, f.tpos, f.tpos+f.span, len(ops)+1), ops) {
					t.Fatal("exact compiled ops", family, n, i)
				}
				catalogue = append(catalogue, frame{f, ops, p})
			}
		}
	}
	type request struct {
		index int
		scan  bool
	}
	type cost struct{ hits, ops, encoded, builds, oneOff int64 }
	tap := func(c *xdProgCache, r request, strict bool) cost {
		f := catalogue[r.index]
		ma2097Guard.Store(strict)
		k := xdProgKey{prog: sha256.Sum256(binary.AppendUvarint(nil, uint64(r.index))), frame: int32(r.index)}
		found := c.has(k)
		built := int64(0)
		p, e := c.load(k, r.scan, func() (*xdProg, error) { built++; return f.pr, nil })
		if e != nil || p != nil && p != f.pr {
			t.Fatal("immutable native program identity", e)
		}
		if found {
			return cost{hits: 1}
		}
		out := cost{ops: int64(len(f.ops)), encoded: f.f.plen, builds: built}
		if p == nil {
			out.oneOff = 1
		}
		return out
	}
	add := func(a *cost, b cost) {
		a.hits += b.hits
		a.ops += b.ops
		a.encoded += b.encoded
		a.builds += b.builds
		a.oneOff += b.oneOff
	}
	for _, shape := range []string{"long-shift", "short-shift", "sustained", "nightly-scan"} {
		var tape []request
		for i := 0; i < 6144; i++ {
			var index int
			scan := false
			switch shape {
			case "long-shift":
				if (i/1024)%2 == 0 {
					index = i % len(catalogue)
				} else if i%4 != 0 {
					index = (i * 7) % 24
				} else {
					index = (i*13 + 23) % len(catalogue)
				}
			case "short-shift":
				if (i/96)%2 == 0 {
					index = i % len(catalogue)
				} else if i%4 != 0 {
					index = (i * 7) % 24
				} else {
					index = (i*13 + 23) % len(catalogue)
				}
			case "sustained":
				index = i % len(catalogue)
			case "nightly-scan":
				if i%512 < 256 {
					index = i % len(catalogue)
					scan = true
				} else {
					index = (i * 7) % 19
				}
			}
			tape = append(tape, request{index, scan})
		}
		for _, budget := range []int64{32 << 10, 64 << 10, 96 << 10, 120 << 10} {
			for _, period := range []int{64, 256, 1024} {
				var cum [3]cost
				var scores [2]cost
				native := [3]*xdProgCache{newXDProgCache(budget), newXDProgCache(budget), newXDProgCache(budget)}
				choice, switches := false, 0
				for i, item := range tape {
					// Counterfactuals see past traffic only. No state transplant:
					// the selected native policy keeps its previous resident entries.
					loose, strict, active := tap(native[0], item, false), tap(native[1], item, true), tap(native[2], item, choice)
					for j, c := range []cost{loose, strict, active} {
						add(&cum[j], c)
					}
					add(&scores[0], loose)
					add(&scores[1], strict)
					if (i+1)%period == 0 {
						// Two-percent hysteresis; compare exact operations replayed after a
						// miss, not encoded bytes or request count alone.
						previous := choice
						if scores[1].ops*100 < scores[0].ops*98 {
							choice = true
						}
						if scores[0].ops*100 < scores[1].ops*98 {
							choice = false
						}
						if previous != choice {
							switches++
						}
						scores = [2]cost{}
					}
				}
				for i, c := range cum {
					st := native[i].stats()
					if st.Hits != c.hits || st.Bytes > budget {
						t.Fatal("native exact budget/hit check")
					}
					t.Logf("LR677 row trace=%s budget=%d epoch=%d mode=%d requests=%d hits=%d ops=%d encoded=%d builds=%d first=%d switches=%d", shape, budget, period, i, len(tape), c.hits, c.ops, c.encoded, c.builds, c.oneOff, switches)
				}
			}
		}
	}
}
