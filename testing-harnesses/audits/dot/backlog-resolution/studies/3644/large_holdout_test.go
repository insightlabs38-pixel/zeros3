package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeCLRKeyRun3644(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216"
	b, e := os.ReadFile("/tmp/zs-resume/studies/3644/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	type fixture struct {
		ID, File, Sha256 string
		Bytes            int
	}
	var fs []fixture
	if e = json.Unmarshal(b, &fs); e != nil {
		t.Fatal(e)
	}
	for i := range fs {
		fs[i].File = filepath.Join(root, "ma4138", "data", fs[i].ID+".dll")
	}
	fs = append(fs, fixture{"roslyn", filepath.Join(root, "ma4012", "data", "roslyn-4.13.0.dll"), "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d", 7074088})
	oldCap := repIXspoolMem
	defer func() { repIXspoolMem = oldCap }()
	for _, x := range fs {
		for _, cap := range []int{1 << 20, 32 << 20} {
			if cap == 32<<20 && x.ID != "roslyn" {
				continue
			}
			t.Run(fmt.Sprintf("%s-%d", x.ID, cap), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				raw, e := os.ReadFile(x.File)
				must(e)
				if len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Sha256 {
					t.Fatal("actual pinned native source")
				}
				f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
				must(e)
				type receipt struct {
					meta            []byte
					components      [][32]byte
					stats           repCLStats
					written, stored int64
					wall            time.Duration
					alloc           uint64
					runCount        int
				}
				run := func(candidate bool) receipt {
					repIXspoolMem = cap
					dir := t.TempDir()
					var out receipt
					var comps [][]byte
					var staged, runBytes int64
					cfg := repCLStreamConfig{Auto: 12, TempDir: dir, Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }, Observe: func(phase string) {
						if phase != "sorted-spool" {
							return
						}
						rows, e := os.ReadDir(dir)
						must(e)
						for _, d := range rows {
							if d.IsDir() {
								continue
							}
							info, e := d.Info()
							must(e)
							if strings.HasPrefix(d.Name(), "zeros3-ref-run-") {
								runBytes += info.Size()
								out.runCount++
							} else if strings.HasPrefix(d.Name(), "zeros3-sorted-refs-") {
								staged += info.Size()
							}
						}
					}}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					var rep *repCLRep
					var e error
					if candidate {
						rep, e = repCLEncodeAt(f, bytes.NewReader(raw), cfg)
					} else {
						rep, e = stockCLEncode3644(f, bytes.NewReader(raw), cfg)
					}
					out.wall = time.Since(st)
					runtime.ReadMemStats(&z)
					out.alloc = z.TotalAlloc - a.TotalAlloc
					must(e)
					decoded, e := repCLDecode(rep.Meta, comps)
					must(e)
					if !bytes.Equal(decoded, raw) {
						t.Fatal("actual full native managed source proof")
					}
					out.meta = bytes.Clone(rep.Meta)
					out.stats = rep.Stats
					for _, c := range comps {
						out.components = append(out.components, sha256.Sum256(c))
					}
					var payload int64
					for _, n := range rep.Stats.StreamLen {
						payload += int64(n)
					}
					if out.runCount > 0 {
						out.stored = staged + runBytes
						out.written = payload + runBytes
						if candidate && staged != payload {
							t.Fatal("actual staged payload", staged, payload)
						}
						if !candidate && staged != 0 {
							t.Fatal("stock staging should have been truncated")
						}
					}
					files, e := filepath.Glob(filepath.Join(dir, "zeros3-*"))
					must(e)
					if len(files) != 0 {
						t.Fatal("private cleanup after exact native encoder", files)
					}
					t.Logf("actual %s threshold=%d candidate=%v refs logical payload=%d run_files=%d written=%d stored=%d wall=%s alloc=%d metaSHA=%x comps=%d", x.ID, cap, candidate, payload, out.runCount, out.written, out.stored, out.wall, out.alloc, sha256.Sum256(out.meta), len(out.components))
					return out
				}
				for i := 0; i < 2; i++ {
					var a, b receipt
					if i%2 == 0 {
						a = run(false)
						b = run(true)
					} else {
						b = run(true)
						a = run(false)
					}
					if !bytes.Equal(a.meta, b.meta) || !reflect.DeepEqual(a.components, b.components) || !reflect.DeepEqual(a.stats, b.stats) {
						t.Fatal("native stock exact ordered component or meta identity changed")
					}
					if a.runCount != b.runCount {
						t.Fatal("different run boundaries")
					}
					if a.runCount > 0 && b.written >= a.written {
						t.Fatal("native narrow external written bytes not reduced", a.written, b.written)
					}
				}
			})
		}
	}
}
