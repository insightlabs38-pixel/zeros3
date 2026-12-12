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

func ma2098Kind(parts []int) string {
	if len(parts) <= 1 {
		return "singleton"
	}
	// A final short piece does not defeat direct indexing. Also count
	// an independent first header followed by a uniform data stride.
	valid := func(a []int) bool {
		if len(a) < 2 {
			return false
		}
		for _, n := range a[:len(a)-1] {
			if n != a[0] {
				return false
			}
		}
		return a[len(a)-1] <= a[0]
	}
	if valid(parts) {
		return "uniform"
	}
	if len(parts) >= 3 && valid(parts[1:]) {
		return "leading-header"
	}
	return "variable"
}
func TestMA2098NativePieceGeometryLedger(t *testing.T) {
	for _, family := range []string{"curl", "nginx", "zstd"} {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("public archive panel")
		}
		a, b, c := lr651Tar(t, paths[1]), lr651Tar(t, paths[2]), lr651Tar(t, paths[3])
		var names []string
		for k, v := range c {
			if len(v) > 8<<10 && a[k] != nil && b[k] != nil && !bytes.Equal(v, b[k]) {
				names = append(names, k)
			}
		}
		slices.SortFunc(names, func(a, b string) int {
			if d := len(c[b]) - len(c[a]); d != 0 {
				return d
			}
			return strings.Compare(a, b)
		})
		if len(names) < 6 {
			t.Fatal("cohort incomplete")
		}
		l := newAuthLab(t)
		for i, path := range paths {
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			key := fmt.Sprintf("archive-%d", i)
			l.put(key, b)
			manifest := l.man(key)
			parts, e := chunkPieces(manifest)
			if e != nil {
				t.Fatal(e)
			}
			sizes := make([]int, len(parts))
			n := 0
			for i, p := range parts {
				sizes[i] = int(p.Len)
				n += int(p.Len)
			}
			if n != len(b) {
				t.Fatal("native CDC lengths")
			}
			t.Logf("MA2098 row family=%s kind=pin-input item=%q bytes=%d pieces=%d geometry=%s", family, key, n, len(parts), ma2098Kind(sizes))
		}
		for _, name := range []string{names[0], names[2], names[4], names[len(names)/2]} {
			target := c[name]
			src := [][]byte{b[name], a[name]}
			idx, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			o := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote: true}
			blob, refs, e := xdEncodeOpsPol(df16Srcs(src), xdFromDw(idx.MatchLocal(target, 32)), target, sha256.Sum256(target), o)
			if e != nil {
				t.Fatal(e)
			}
			bases := make([][]byte, len(refs))
			for i, r := range refs {
				for _, s := range src {
					if sha256.Sum256(s) == r.SHA {
						bases[i] = s
						break
					}
				}
				if bases[i] == nil {
					t.Fatal("native base identity")
				}
			}
			got, e := df16EngineDecode(blob, bases)
			if e != nil || !bytes.Equal(got, target) {
				t.Fatal("exact native restore", e)
			}
			ends := authPieceEnds(blob)
			sizes := make([]int, len(ends))
			prior := 0
			for i, end := range ends {
				sizes[i] = end - prior
				prior = end
			}
			if prior != len(blob) {
				t.Fatal("native framing lengths")
			}
			t.Logf("MA2098 row family=%s kind=delta-envelope item=%q bytes=%d pieces=%d geometry=%s", family, name, len(blob), len(ends), ma2098Kind(sizes))
		}
	}
}
