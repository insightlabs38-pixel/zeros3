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
 "syscall"
	"time"
)

func ma2056ByRef(t *testing.T, src [][]byte, refs []xdBaseRef) [][]byte {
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
func TestMA2062WriterHoldoutCPU(t *testing.T) {
	defer ma2056Mode.Store(0)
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
		if len(files) < 8 {
			t.Fatal("need retained changed release files")
		}
		chosen:=[]string{files[0],files[3],files[len(files)/3]}
  if len(files)<8{t.Fatal("more changed release files required")}
  if family=="nginx" {chosen=append(chosen,"src/http/modules/ngx_http_proxy_module.c")}
  for _, path := range chosen {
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
					ma2056Mode.Store(mode)
					blob, refs, e := xdEncodeOpsPol(refsInput, ops, target, sum, options)
					if e != nil {
						t.Fatal(e)
					}
					return blob, refs, layout
				}
				want, refs, expectedLayout := encode(0)
				restored, e := df16EngineDecode(want, ma2056ByRef(t, src, refs))
				if e != nil || !bytes.Equal(restored, target) {
					t.Fatal("baseline round trip", e)
				}
				modes := []int64{0, 2}
				ns := make([][]int64, len(modes))
 cpu := make([][]int64,len(modes))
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
				for rep := range 7 {
					for i := range modes {
						j := (rep + i) % len(modes)
						mode := modes[j]
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						var begin,end syscall.Rusage
      if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&begin);e!=nil{t.Fatal(e)}
      start := time.Now()
						for range 4 {
							blob, _, _ := encode(mode)
							if len(blob) != len(want) {
								t.Fatal("repeat output length")
							}
						}
						ns[j] = append(ns[j], time.Since(start).Nanoseconds()/4)
      if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&end);e!=nil{t.Fatal(e)}
      cpu[j]=append(cpu[j],(end.Stime.Nano()+end.Utime.Nano()-begin.Stime.Nano()-begin.Utime.Nano())/4)
						runtime.ReadMemStats(&b)
						alloc[j] = append(alloc[j], (b.TotalAlloc-a.TotalAlloc)/4)
					}
				}
				for i, mode := range modes {
					slices.Sort(ns[i])
					slices.Sort(alloc[i])
 slices.Sort(cpu[i])
					t.Logf("MA2062 row family=%s file=%q target=%d policy=%s mode=%d exact_envelope=%d med_ns=%d med_alloc=%d med_cpu=%d all_ns=%v all_alloc=%v all_cpu=%v",
						family, path, len(target), policy.name, mode, len(want), ns[i][3], alloc[i][3], cpu[i][3], ns[i], alloc[i],cpu[i])
				}
			}
		}
	}
}
