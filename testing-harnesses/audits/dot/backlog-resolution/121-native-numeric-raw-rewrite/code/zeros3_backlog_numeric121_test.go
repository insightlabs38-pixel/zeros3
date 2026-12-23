package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func numeric121Read(t *testing.T, s *Store, sm *servedManifest, raw []byte, off, n int64) {
	t.Helper()
	r := s.openBodyReaderFor(sm, byteRange{off, off + n - 1}, false)
	defer r.close()
	var got []byte
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		got = append(got, p...)
	}
	if !bytes.Equal(got, raw[off:off+n]) {
		t.Fatal("raw policy exact read")
	}
}
func TestBacklogNumeric121(t *testing.T) {
	root := os.Getenv("ZEROS3_ARRAY120_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*hold*.bin"))
	if e != nil || len(files) != 3 {
		t.Fatal("holdout inputs", e)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			// Actual native independent direct-ingest packs. The exact original holdout
			// is the object; an additional mixed test saves the non-numeric control.
			for _, policy := range []struct {
				name    string
				min     float64
				rawOnly bool
			}{{"raw", 0, true}, {"default25", .25, false}, {"lower10", .10, false}, {"lower05", .05, false}} {
				t.Run(policy.name, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", "a", ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					l0, p0, e := heat93Allocation(dir)
					if e != nil {
						t.Fatal(e)
					}
					var rep RepackResult
					at, cpu := time.Now(), heat93CPU()
					if !policy.rawOnly {
						rep, e = repackStore(dir, repackOptions{Tier: "all", TargetBytes: 16 << 20, MaxLivePercent: 50, Compress: true, RawMinBenefit: policy.min})
						if e != nil {
							t.Fatal(e)
						}
					}
					used, wall := heat93CPU()-cpu, time.Since(at)
					l1, p1, e := heat93Allocation(dir)
					if e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					s.SetWindowCache(0)
					heat93Verify(t, s)
					obj, e := s.lookupObject("b", "a")
					if e != nil {
						t.Fatal(e)
					}
					sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					var codecs [256]int
					var packBytes int64
					for _, p := range s.packSnap().packs {
						if p.open {
							continue
						}
						info, entries, e := verifyPackFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						packBytes += info.size
						for _, pe := range entries {
							codecs[pe.codec]++
						}
					}
					at, cpu = time.Now(), heat93CPU()
					for range 5 {
						numeric121Read(t, s, sm, raw, 0, int64(len(raw)))
					}
					wholeCPU, wholeWall := heat93CPU()-cpu, time.Since(at)
					rng := rand.New(rand.NewPCG(121, 2))
					at, cpu = time.Now(), heat93CPU()
					for range 64 {
						off := rng.Int64N(int64(len(raw)) - 4096 + 1)
						numeric121Read(t, s, sm, raw, off, 4096)
					}
					t.Logf("policy=%s total=%d logical=%d->%d allocated=%d->%d pack=%d raw_records=%d deflate=%d static=%d numeric=%d raw_candidates=%d raw_selected=%d estimated_probe=%d repackCPU=%s repackWall=%s wholeCPU=%s wholeWall=%s rangeCPU=%s rangeWall=%s exact=%x", policy.name, len(raw), l0, l1, p0, p1, packBytes, codecs[packCodecRaw], codecs[packCodecDeflate], codecs[packCodecStatic], codecs[packCodecNum], rep.RawCandidates, rep.RawSelected, rep.BenefitProbeBytes, used, wall, wholeCPU, wholeWall, heat93CPU()-cpu, time.Since(at), sha256.Sum256(raw))
				})
			}
		})
	}
}
