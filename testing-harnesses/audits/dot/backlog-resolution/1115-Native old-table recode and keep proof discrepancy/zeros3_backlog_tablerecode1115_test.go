package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type tableStats1115 struct {
	packs                  int
	bytes, stored, logical int64
	codecs                 map[byte]int
}

func tableInspect1115(t *testing.T, dir string, expected []byte) tableStats1115 {
	t.Helper()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", v, e)
	}
	_, got, e := s.GetObject("b", "body")
	if e != nil || !bytes.Equal(got, expected) || sha256.Sum256(got) != sha256.Sum256(expected) {
		t.Fatal("whole body", e)
	}
	out := tableStats1115{codecs: map[byte]int{}}
	for _, p := range s.packSnap().packs {
		fi, e := os.Stat(p.path)
		if e != nil {
			t.Fatal(e)
		}
		_, entries, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		out.packs++
		out.bytes += fi.Size()
		for _, r := range entries {
			out.codecs[r.codec]++
			out.stored += int64(r.stored)
			out.logical += int64(r.logical)
		}
	}
	return out
}
func TestBacklogTableRecode1115(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1115_ROOT")
	old := packTables
	defer func() { packTables = old }()
	for _, f := range []string{"rows122/fixtures/pdal-autzen-real-dev-34.bin", "rows122/fixtures/pdal-autzen-real-hold-34.bin", "rowpredict1030-study/corpus/hlsp_tess-data-alerts_tess_phot_00025155310-s01_tess_v1_lc.fits", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"} {
		body, e := os.ReadFile(filepath.Join(w, f))
		if e != nil {
			t.Fatal(e)
		}
		if len(body) > 4<<20 {
			body = body[:4<<20]
		}
		for _, keep := range []bool{false, true} {
			t.Run(filepath.Base(f)+fmt.Sprint("/keep=", keep), func(t *testing.T) {
				dir := t.TempDir()
				packTables = false
				tbMade.mu.Lock()
				tbMade.m = nil
				tbMade.order = nil
				tbMade.bytes = 0
				tbMade.mu.Unlock()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				if _, e = s.PutObject("b", "body", body, "", nil); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				opt := repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, RawMinBenefit: .01}
				at := time.Now()
				oldRep, e := repackStore(dir, opt)
				if e != nil {
					t.Fatal("old native recode", e)
				}
				beforeTime := time.Since(at)
				before := tableInspect1115(t, dir, body)
				if before.codecs[packCodecTable] != 0 || before.packs == 0 {
					t.Fatal("old table-disabled fixture", before)
				}
				packTables = true
				opt.KeepUnchanged = keep
				opt.DryRun = true
				at = time.Now()
				dry, e := repackStore(dir, opt)
				if e != nil {
					t.Fatal("dry selection", e)
				}
				probeTime := time.Since(at)
				opt.DryRun = false
				at = time.Now()
				rep, e := repackStore(dir, opt)
				if e != nil {
					t.Fatal("native table recode", e)
				}
				elapsed := time.Since(at)
				after := tableInspect1115(t, dir, body)
				t.Logf("tablerecode1115 file=%s keep=%t bytes_source=%d old_ns=%d dry_ns=%d apply_ns=%d before=%+v after=%+v old_selected=%d dry_table_selected=%d dry_probe_bytes=%d table_selected=%d probe_bytes=%d kept=%d rewritten=%d", filepath.Base(f), keep, len(body), beforeTime.Nanoseconds(), probeTime.Nanoseconds(), elapsed.Nanoseconds(), before, after, oldRep.TableSelected, dry.TableSelected, dry.BenefitProbeBytes, rep.TableSelected, rep.BenefitProbeBytes, rep.PacksKeptUnchanged, rep.PacksRewritten)
				at = time.Now()
				again, e := repackStore(dir, opt)
				if e != nil {
					t.Fatal("repeat", e)
				}
				end := tableInspect1115(t, dir, body)
				t.Logf("tablerecode1115 repeat file=%s keep=%t ns=%d table_selected=%d kept=%d rewritten=%d after_bytes=%d after_codecs=%v", filepath.Base(f), keep, time.Since(at).Nanoseconds(), again.TableSelected, again.PacksKeptUnchanged, again.PacksRewritten, end.bytes, end.codecs)
			})
		}
	}
}
