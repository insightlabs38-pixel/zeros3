package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type lr532Totals struct{ files, bytes, blocks int64 }

func lr532Disk(t *testing.T, root string) map[string]lr532Totals {
	t.Helper()
	totals := map[string]lr532Totals{}
	mustOK(t, filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		kind, _, ok := strings.Cut(rel, string(filepath.Separator))
		if !ok {
			kind = "root"
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		v := totals[kind]
		v.files++
		v.bytes += info.Size()
		v.blocks += info.Sys().(*syscall.Stat_t).Blocks * 512
		totals[kind] = v
		return nil
	}))
	return totals
}
func TestLR532InlineLimit(t *testing.T) {
	old := segInlineManifestMax
	t.Cleanup(func() { segInlineManifestMax = old })
	df56Writer(t, true)
	cut := ma1624SmallCut(t, 131777)
	shapes := []int{32, 315, 750, 1320, 1940}
	var bodies [][]byte
	for _, n := range shapes {
		bodies = append(bodies, bytes.Repeat(cut, n))
	}
	for _, compact := range []bool{false, true} {
		for round := range 3 {
			caps := []int{16, 64, 128}
			caps = append(slices.Clone(caps[round:]), caps[:round]...)
			for _, capKB := range caps {
				dir := t.TempDir()
				segInlineManifestMax = capKB << 10
				s, e := OpenStore(dir)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				if !s.txnOn() {
					t.Fatal("expected txn format")
				}
				s.writeBinaryManifests, s.writeCompactManifests = compact, compact
				for j, b := range bodies {
					_, e = s.PutObject("b", fmt.Sprintf("source-%d", j), b, "application/octet-stream", nil)
					mustOK(t, e)
				}
				wall, cp := time.Now(), ma1624CPU(t)
				for i := range 12 {
					for j := range shapes {
						_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: fmt.Sprintf("source-%d", j), DstBucket: "b", DstKey: fmt.Sprintf("copy-%d-%d", j, i)})
						mustOK(t, e)
					}
				}
				ns, wns := ma1624CPU(t)-cp, time.Since(wall).Nanoseconds()
				units := s.txnUnits.Load()
				mustOK(t, s.Close())
				totals := lr532Disk(t, dir)
				var all lr532Totals
				for _, v := range totals {
					all.files += v.files
					all.bytes += v.bytes
					all.blocks += v.blocks
				}
				s, e = OpenStore(dir)
				mustOK(t, e)
				for j, b := range bodies {
					ma1625Verify(t, s, fmt.Sprintf("copy-%d-11", j), b)
				}
				mustOK(t, s.Close())
				t.Logf("LR532 row compact=%v round=%d cap=%d verified=%d units=%d manifest_files=%d manifest_bytes=%d manifest_blocks=%d segment_blocks=%d journal_blocks=%d total_bytes=%d total_blocks=%d cpu_ns=%d wall_ns=%d", compact, round, capKB, len(bodies), units, totals["manifests"].files, totals["manifests"].bytes, totals["manifests"].blocks, totals["segments"].blocks, totals["journal"].blocks, all.bytes, all.blocks, ns, wns)
			}
		}
	}
}
