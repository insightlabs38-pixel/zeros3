package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestMA2087OffsetWidthBoundaries(t *testing.T) {
	for _, off := range []int64{0, 1 << 31, (1 << 32) - 1, 1 << 32, 1 << 44, -7} {
		f := xdFrame{tpos: 1 << 42, span: 2}
		ops := []xdOp{{base: 0, tpos: f.tpos, n: 1, off: off}, {base: -1, tpos: f.tpos + 1, n: 1, lit: []byte{0x53}}}
		p := xdCompile(f, ops)
		if p == nil || !reflect.DeepEqual(p.ops(nil, f.tpos, f.tpos+2, 3), ops) {
			t.Fatal("offset representability", off)
		}
		want := 2
		if off < 0 || off >= 1<<32 {
			want = 4
		}
		if len(p.off) != want {
			t.Fatal("wrong offset width", off, len(p.off))
		}
	}
}
func TestMA2087ArchiveCompiledOffsetEconomics(t *testing.T) {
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
		count, narrow, opsN := 0, 0, 0
		var before, after int64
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
				count++
				if len(p.off) == len(p.rel) {
					narrow++
				}
				opsN += len(ops)
				before += int64(len(ops))*17 + int64(cap(p.data)) + 160
				after += p.size()
			}
		}
		t.Logf("MA2087 row family=%s programs=%d narrow=%d ops=%d old_bytes=%d new_bytes=%d", family, count, narrow, opsN, before, after)
	}
}
