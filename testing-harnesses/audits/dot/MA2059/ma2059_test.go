package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma2059ByRef(t *testing.T, src [][]byte, refs []xdBaseRef) [][]byte {
	t.Helper()
	var out [][]byte
	for _, r := range refs {
		var matched []byte
		for _, b := range src {
			if int64(len(b)) == r.Size && sha256.Sum256(b) == r.SHA {
				matched = b
				break
			}
		}
		if matched == nil {
			t.Fatal("unknown base in envelope")
		}
		out = append(out, matched)
	}
	return out
}
func TestMA2059AdaptiveNegativeFilter(t *testing.T) {
	defer ma2059Mode.Store(0)
	root := os.Getenv("LR631_CORPUS")
	for _, family := range []string{"curl", "nginx", "zstd"} {
		archive, e := filepath.Glob(filepath.Join(root, family+"-*.tar.gz"))
		if e != nil || len(archive) != 4 {
			t.Fatal("missing archived release set")
		}
		a, b, c := lr651Tar(t, archive[1]), lr651Tar(t, archive[2]), lr651Tar(t, archive[3])
		var files []string
		for k, to := range c {
			if a[k] != nil && b[k] != nil && !bytes.Equal(to, b[k]) {
				files = append(files, k)
			}
		}
		slices.SortFunc(files, func(a, b string) int {
			if n := len(c[b]) - len(c[a]); n != 0 {
				return n
			}
			return strings.Compare(a, b)
		})
		if len(files) < 3 {
			t.Fatal("need retained changed release files")
		}
		for _, path := range files[:3] {
			src, target := [][]byte{b[path], a[path]}, c[path]
			idx, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			ops := xdFromDw(idx.MatchLocal(target, 32))
			sum := sha256.Sum256(target)
			refsInput := df16Srcs(src)
			for _, policy := range []struct {
				name string
 window, full bool
			}{{"window-only", true, false}, {"three-dicts", false, false}, {"full-coders", false, true}} {
				var layout [][]xdOp
				options := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote:true, dict:true, dictWindow:policy.window, full:policy.full}
				options.lay = &layout
				encode := func(mode int64) ([]byte, []xdBaseRef, [][]xdOp) {
					t.Helper()
					ma2059Mode.Store(mode)
					blob, refs, e := xdEncodeOpsPol(refsInput, ops, target, sum, options)
					if e != nil {
						t.Fatal(e)
					}
					return blob, refs, layout
				}
				want, refs, expectedLayout := encode(0)
				restored, e := df16EngineDecode(want, ma2059ByRef(t, src, refs))
				if e != nil || !bytes.Equal(restored, target) {
					t.Fatal("baseline round trip", e)
				}
				modes := []int64{0, 1, 2}
				ns := make([][]int64, len(modes))
				alloc := make([][]uint64, len(modes))
				for i, mode := range modes {
					got, gr, gl := encode(mode)
					if !bytes.Equal(got, want) || !reflect.DeepEqual(refs, gr) || !reflect.DeepEqual(gl, expectedLayout) {
						t.Fatalf("exact envelope/refs/layout changed mode %d policy %s", mode, policy.name)
					}
					if len(gl) == 0 {
						t.Fatal("layout not exercised")
					}
					_ = i
				}
				for rep := range 3 {
					for i := range modes {
						j := (rep + i) % len(modes)
						mode := modes[j]
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for range 2 {
							blob, _, _ := encode(mode)
							if len(blob) != len(want) {
								t.Fatal("repeat output length")
							}
						}
						ns[j] = append(ns[j], time.Since(start).Nanoseconds()/2)
						runtime.ReadMemStats(&b)
						alloc[j] = append(alloc[j], (b.TotalAlloc-a.TotalAlloc)/2)
					}
				}
				for i, mode := range modes {
					slices.Sort(ns[i])
					slices.Sort(alloc[i])
					t.Logf("MA2059 row family=%s file=%q target=%d policy=%s mode=%d exact_envelope=%d med_ns=%d med_alloc=%d all_ns=%v all_alloc=%v",
						family, path, len(target), policy.name, mode, len(want), ns[i][1], alloc[i][1], ns[i], alloc[i])
				}
			}
		}
	}
}

func TestMA2059ExactPositions(t *testing.T){
 defer ma2059Mode.Store(0)
 // Also exercises the common-gram cap and the last legal grammar offset.
 var complete []byte
 for i:=range 167772 {complete=append(complete,byte(i*328827>>11))}
 src:=[][]byte{make([]byte,100000),complete}
 spans:=[]xdEncFrame{{prog:append([]byte{0xff},complete...),lits:[][2]int{{1, len(complete)+1}}},{prog:make([]byte,130),lits:[][2]int{{0,130}}}}
 for _,frames:=range [][]xdEncFrame{nil,spans,spans[1:]}{
  ma2059Mode.Store(0);want:=xdBuildDictIndex(frames,src)
  for _,m:=range []int64{1,2}{
   ma2059Mode.Store(m);got:=xdBuildDictIndex(frames,src)
   if !reflect.DeepEqual(got.pos,want.pos)||!reflect.DeepEqual(got.common,want.common){t.Fatal("gram positions or cap changed",m)}
  }
 }
}
