package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func ma2739Fixture(t *testing.T, encoded bool) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	before := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = before }()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	w := map[string][]byte{}
	for i := range 192 {
		k := fmt.Sprintf("k%04d", i)
		v := b4Body(i, (7<<10)+i%19*527)
		if encoded {
			v = df72Text(i, len(v))
		}
		_, e := s.PutObject("b", k, v, "application/octet-stream", nil)
		mustOK(t, e)
		w[k] = v
	}
	mustOK(t, s.Close())
	c := defaultCompactOptions()
	c.Compress, c.TargetBytes, c.MinBytes = encoded, 64<<10, 1
	orig, e := compactStore(dir, c)
	mustOK(t, e)
	if orig.PacksWritten < 20 {
		t.Fatal("too few initial packs", orig.PacksWritten)
	}
	s = b4OpenMaint(t, dir)
	for i := range 192 {
		if i%3 == 0 {
			continue
		}
		k := fmt.Sprintf("k%04d", i)
		mustOK(t, s.DeleteObject("b", k))
		delete(w, k)
	}
	b4Prune(t, s)
	mustOK(t, s.Close())
	return dir, w
}

func TestMA2739BoundedStagingProgress(t *testing.T) {
	g1CDCSpecific(t, "physical staging cap with ordinary retained object data")
	for _, encoded := range []bool{false, true} {
		root, w := ma2739Fixture(t, encoded)
		for _, plan := range []string{"unbounded", "source-2", "adaptive-input"} {
			t.Run(fmt.Sprintf("compressed_%v/%s", encoded, plan), func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "store")
				mustOK(t, exec.Command("cp", "-a", root, dir).Run())
				s := b4OpenMaint(t, dir)
				defer s.Close()
				opts := b4Opts()
				opts.TargetBytes, opts.MaxStageBytes = 96<<10, 96<<10
				opts.Compress, opts.RecompressRaw = false, false
				opts.MaxRewriteBytes = 0
				if plan == "source-2" {
					opts.MaxSourcePacks = 2
				}
				if plan == "adaptive-input" {
					opts.MaxRewriteBytes = 128 << 10
				}
				before := hashDirs(t, dir, "packs")
				n := 0
				var total, peak, retiredBytes int64
				var retired, written int
				var deferCount int
				for ; n < 64; n++ {
					step := hashDirs(t, dir, "packs")
					rep, e := s.maintainOnline(context.Background(), opts)
					mustOK(t, e)
					if rep.BytesWritten > opts.MaxStageBytes {
						t.Fatal("writes exceed cap", rep.BytesWritten, opts.MaxStageBytes)
					}
					total += rep.BytesWritten
					peak = max(peak, rep.BytesWritten)
					retired += rep.PacksRetired
					written += rep.PacksWritten
					retiredBytes += rep.PackBytesReclaimed
					if rep.Deferred != "" {
						deferCount++
						if rep.Deferred != errMaintStageBudget.Error() || rep.PacksWritten != 0 || rep.PacksRetired != 0 || rep.PendingPacks != 0 {
							t.Fatal("wrong scope for deferral", rep.Deferred, rep.PacksWritten, rep.PacksRetired, rep.PendingPacks)
						}
						if hashDirs(t, dir, "packs") != step {
							t.Fatal("changed pack files during all-or-nothing defer")
						}
						if plan == "source-2" {
							t.Fatal("bounded source count still deferred", rep.CandidatePacks, rep.PacksDeferred)
						}
						if plan == "adaptive-input" {
							if opts.MaxRewriteBytes <= 8<<10 {
								t.Fatal("input admission did not find a viable budget")
							}
							opts.MaxRewriteBytes /= 2
						}
					}
					if plan == "unbounded" && n == 2 {
						break
					}
					if plan != "unbounded" && rep.foundNothing() {
						break
					}
				}
				if plan == "unbounded" {
					if deferCount != 3 || retired != 0 || written != 0 || hashDirs(t, dir, "packs") != before {
						t.Fatal("unbounded path did not repeatedly and safely defer", deferCount, retired, written)
					}
				} else if n >= 64 || retired < 12 || written < 4 {
					t.Fatal("bounded pass did not converge at equal stage cap", n, retired, written)
				}
				for i := range numTiers {
					tmp, e := os.ReadDir(tierTmpDir(dir, tier(i)))
					if os.IsNotExist(e) {
						continue
					}
					mustOK(t, e)
					for _, d := range tmp {
						if strings.HasPrefix(d.Name(), "pack-") && strings.HasSuffix(d.Name(), ".tmp") {
							t.Fatal("staging residue", i, d.Name())
						}
					}
				}
				if encoded && plan == "adaptive-input" && deferCount == 0 {
					t.Fatal("did not exercise adaptive backoff on compressed sources")
				}
				stats := summarizePacks(s.packUsages(nil))
				mustOK(t, s.Close())
				b4Verify(t, dir, w)
				t.Logf("MA2739 compressed=%v plan=%s passes=%d deferred=%d retired=%d written=%d max_pass_file_bytes=%d total_written=%d retired_bytes=%d final_packs=%d final_bytes=%d survivors=%d final_input_budget=%d",
					encoded, plan, n+1, deferCount, retired, written, peak, total, retiredBytes, stats.PackCount, stats.PackFileBytes, len(w), opts.MaxRewriteBytes)
			})
		}
	}
}
