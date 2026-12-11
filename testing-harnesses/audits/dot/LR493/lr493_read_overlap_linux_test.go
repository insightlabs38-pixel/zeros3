package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLR493RecencySchedule(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	out := os.Getenv("LR493_TRACE")
	if out == "" {
		t.Fatal("set LR493_TRACE to a writable directory")
	}
	for _, c := range []struct {
		tag  string
		n, w int
		code bool
	}{
		{"small-raw", 1400, 1024, false},
		{"wide-raw", 192, 131072, false},
		{"small-coded", 1600, 1024, true},
		{"wide-coded", 192, 131072, true},
	} {
		t.Run(c.tag, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, c.n)
			for i := range want {
				if c.code {
					want[i] = df72Text(3900+i, c.w)
				} else {
					want[i] = b4Body(3900+i, c.w)
				}
				_, e = s.PutObject("b", fmt.Sprintf("k/%07d", i), want[i], "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			for i := 0; i < len(want); i += 3 {
				mustOK(t, s.DeleteObject("b", fmt.Sprintf("k/%07d", i)))
				want[i] = nil
			}
			k := 0
			p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&p))
			mustOK(t, s.Close())
			var packNames []string
			for mode := range 2 {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				lr493Reverse.Store(mode == 1)
				lr493Reordered.Store(0)
				lr493Present.Store(0)
				lr493Pages.Store(0)
				lr493MinCoreErrors.Store(0)
				lr493Missing.Store(false)
				lr493Events = nil
				lr493Enabled.Store(true)
				defer lr493Enabled.Store(false)
				rep, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 90, Compress: c.code})
				lr493Enabled.Store(false)
				mustOK(t, e)
				if rep.PacksWritten == 0 || lr493Missing.Load() {
					t.Fatalf("non-exercised or incomplete trace: written=%d missing=%t", rep.PacksWritten, lr493Missing.Load())
				}
				count := [4]int{}
				expected := c.w > 100000 && mode == 1
				if (lr493Reordered.Load() != 0) != expected {
					t.Fatalf("unexpected schedule switch: %s mode=%d observed=%d", c.tag, mode, lr493Reordered.Load())
				}
				published := []string{}
				for _, p := range packFiles(t, dir) {
					published = append(published, filepath.Base(p))
				}
				slices.Sort(published)
				if mode == 0 {
					packNames = published
				} else if !slices.Equal(packNames, published) {
					t.Fatal("pack identity changed")
				}
				for _, event := range lr493Events {
					count[event.phase]++
				}
				if count[1] == 0 || count[2] == 0 || count[3] == 0 {
					t.Fatalf("missing phase: %v", count)
				}
				s, e = OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				v, e := s.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("reopened proof")
				}
				for i, data := range want {
					if data == nil || i%11 != 0 {
						continue
					}
					_, got, e := s.GetObject("b", fmt.Sprintf("k/%07d", i))
					mustOK(t, e)
					if !bytes.Equal(data, got) {
						t.Fatal("sampled object changed")
					}
				}
				f, e := os.Create(filepath.Join(out, fmt.Sprintf("%s-%d.csv", c.tag, mode)))
				mustOK(t, e)
				bw := bufio.NewWriter(f)
				fmt.Fprintln(bw, "phase,pack_id,off,n")
				ids := map[[2]uint64]int{}
				for _, z := range lr493Events {
					key := [2]uint64{z.device, z.inode}
					id, exists := ids[key]
					if !exists {
						id = len(ids)
						ids[key] = id
					}
					fmt.Fprintf(bw, "%d,%d,%d,%d\n", z.phase, id, z.off, z.n)
				}
				mustOK(t, bw.Flush())
				mustOK(t, f.Close())
				t.Logf("LR493 shape=%s mode=%d reordered=%d stage_reads=%d verify_reads=%d liveness_reads=%d published=%d resident=%d pages=%d mincore_errors=%d", c.tag, mode, lr493Reordered.Load(), count[1], count[2], count[3], rep.PacksWritten, lr493Present.Load(), lr493Pages.Load(), lr493MinCoreErrors.Load())
			}
		})
	}
}
