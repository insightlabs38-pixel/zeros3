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

func TestMA2097CompactAdmissionGuard(t *testing.T) {
	type frame struct {
		f   xdFrame
		ops []xdOp
	}
	var catalogue []frame
	defer ma2090Wide.Store(false)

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
				catalogue = append(catalogue, frame{f, ops})
			}
		}
	}
	var loop, hot []int
	for range 8 {
		for i := range catalogue {
			loop = append(loop, i)
		}
	}
	for i := range 600 {
		if i%4 == 0 {
			hot = append(hot, (i*13+23)%len(catalogue))
		} else {
			hot = append(hot, (i*7)%24)
		}
	}
	for _, tape := range []struct {
		name string
		seq  []int
	}{{"loop", loop}, {"churn-hot", hot}} {
		for _, budget := range []int64{32 << 10, 64 << 10, 96 << 10, 120 << 10} {
			for mode := range 3 {
				wide := mode == 0
				ma2090Wide.Store(wide)
				ma2097Guard.Store(mode == 2)
				c := newXDProgCache(budget)
				generated := 0
				for _, i := range tape.seq {
					f := catalogue[i]
					key := xdProgKey{prog: sha256.Sum256(binary.AppendUvarint(nil, uint64(i))), frame: int32(i)}
					p, e := c.load(key, false, func() (*xdProg, error) { generated++; return xdCompile(f.f, f.ops), nil })
					if e != nil || p != nil && !reflect.DeepEqual(p.ops(nil, f.f.tpos, f.f.tpos+f.f.span, len(f.ops)+1), f.ops) {
						t.Fatal("exact program from native cache", e)
					}
				}
				st := c.stats()
				if st.Bytes > budget {
					t.Fatal("budget enforcement", st)
				}
				t.Logf("MA2097 row trace=%s budget=%d mode=%d requests=%d generated=%d hits=%d admits=%d evictions=%d entries=%d charged=%d", tape.name, budget, mode, len(tape.seq), generated, st.Hits, st.Admits, st.Evictions, st.Entries, st.Bytes)
			}
		}
	}
}
