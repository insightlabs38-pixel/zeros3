package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
		"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr665ByRef(t *testing.T, src [][]byte, refs []xdBaseRef) [][]byte {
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
func TestLR665CopyLocalDictionaries(t *testing.T) {
	defer lr665Mode.Store(0)
	root := os.Getenv("LR631_CORPUS")
	for _, family := range []string{"curl", "nginx", "zstd"} {
		archive, e := filepath.Glob(filepath.Join(root, family+"-*.tar.gz"))
		if e != nil || len(archive) != 4 {
			t.Fatal("missing archived release set")
		}
		a, b, c := lr651Tar(t, archive[1]), lr651Tar(t, archive[2]), lr651Tar(t, archive[3])
  older:=lr651Tar(t,archive[0])
		var files []string
		for k, to := range c {
			if a[k] != nil && b[k] != nil && older[k]!=nil && len(to)>=4096 && !bytes.Equal(to, b[k]) {
				files = append(files, k)
			}
		}
		slices.SortFunc(files, func(a, b string) int {
			if n := len(c[b]) - len(c[a]); n != 0 {
				return n
			}
			return strings.Compare(a, b)
		})
		if len(files) < 8 {
			t.Fatal("need retained changed release files")
		}
		for _, path := range []string{files[0],files[1],files[len(files)/3],files[len(files)/2]} {
			src, target := [][]byte{b[path], a[path],older[path]}, c[path]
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
			}{{"window-only", true, false}, {"three-dicts", false, false}} {
				var layout [][]xdOp
				options := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote:true, dict:true, dictWindow:policy.window, full:policy.full}
				options.lay = &layout
				encode := func(mode int64) ([]byte, []xdBaseRef, [][]xdOp) {
					t.Helper()
					lr665Mode.Store(mode)
					blob, refs, e := xdEncodeOpsPol(refsInput, ops, target, sum, options)
					if e != nil {
						t.Fatal(e)
					}
					return blob, refs, layout
				}
    modes := []int64{0,1,2,3}
    ns:=make([][]int64,4)
    alloc:=make([][]uint64,4)
    sizes:=make([]int,4)
    for i,mode:=range modes{
     got,refs,lay:=encode(mode)
     restored,e:=df16EngineDecode(got,lr665ByRef(t,src,refs))
     if e!=nil||!bytes.Equal(restored,target)||len(lay)==0{t.Fatal("candidate must restore exact bytes",mode,e)}
     sizes[i]=len(got)
    }
    if sizes[2]>sizes[0]{t.Fatal("stock+local cannot increase envelope bytes")}
				for rep := range 3 {
					for i := range modes {
						j := (rep + i) % len(modes)
						mode := modes[j]
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for range 2 {
							blob, _, _ := encode(mode)
							if len(blob) != sizes[j] {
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
					t.Logf("LR665 row family=%s file=%q target=%d policy=%s mode=%d exact_envelope=%d med_ns=%d med_alloc=%d all_ns=%v all_alloc=%v",
						family, path, len(target), policy.name, mode, sizes[i], ns[i][1], alloc[i][1], ns[i], alloc[i])
				}
			}
		}
	}
}
