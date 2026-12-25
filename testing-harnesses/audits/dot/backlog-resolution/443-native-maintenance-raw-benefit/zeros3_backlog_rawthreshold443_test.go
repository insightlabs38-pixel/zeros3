package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogRawThreshold443(t *testing.T) {
	// Real source bytes in independently bounded windows; native segment path.
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, arm := range []string{"off-then-default", "high-then-low", "invalid-then-default"} {
		t.Run(arm, func(t *testing.T) {
			g1CDCSpecific(t, "layout")
			dir := t.TempDir()
			s, want := df72Segments(t, dir, 64, 20<<10, func(i, n int) []byte { off := (i * 97123) % (len(raw) - n); return bytes.Clone(raw[off : off+n]) })
			defer s.Close()
			opt := df72TestOpts()
			switch arm {
			case "off-then-default":
				off := float64(0)
				opt.RawMinBenefit = &off
				r, e := s.maintainOnline(t.Context(), opt)
				if e != nil || r.RawProbeBytes != 0 || r.RawCandidateBytes != 0 || r.PacksWritten != 0 {
					t.Fatal("raw screen off", e, r)
				}
				opt.RawMinBenefit = nil
			case "high-then-low":
				high := 1.0
				opt.RawMinBenefit = &high
				r, e := s.maintainOnline(t.Context(), opt)
				if e != nil || r.RawProbeBytes == 0 || r.RawDeclined == 0 || r.PacksWritten != 0 {
					t.Fatal("high threshold", e, r)
				}
				low := 0.1
				opt.RawMinBenefit = &low
			case "invalid-then-default":
				for _, n := range []float64{-0.1, 1.1, math.NaN(), math.Inf(1)} {
					opt.RawMinBenefit = &n
					if _, e = s.maintainOnline(t.Context(), opt); e == nil {
						t.Fatal("invalid threshold", n)
					}
				}
				opt.RawMinBenefit = nil
			}
			r, e := s.maintainOnline(t.Context(), opt)
			if e != nil || r.PacksWritten == 0 || r.PacksRetired == 0 {
				t.Fatal("expected native raw rewrite", e, r)
			}
			if arm == "high-then-low" && r.RawProbeBytes != 0 {
				t.Fatal("immutable raw sample should be reused", r.RawProbeBytes)
			}
			t.Logf("arm=%s input=%d output=%d probes=%d rewrites=%d", arm, r.RawCandidateBytes, r.BytesWritten, r.RawProbeBytes, r.PacksWritten)
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}
