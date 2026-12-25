package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogPlanZip460(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	defer func() { backlogPlan460Level = 1 }()
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var data [][]byte
			for _, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
			}
			var ref OptimizeState
			for _, level := range []int{1, 3, 6} {
				backlogPlan460Level = level
				backlogPlan460NS.Store(0)
				backlogPlan460Raw.Store(0)
				backlogPlan460Encoded.Store(0)
				backlogPlan460Count.Store(0)
				for k := range backlogPlan460Kind {
					x := &backlogPlan460Kind[k]
					x.ns.Store(0)
					x.raw.Store(0)
					x.coded.Store(0)
					x.n.Store(0)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				for i, b := range data {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, AllowRep: true, Order: "newest", Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}}
				at := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				elapsed := time.Since(at)
				if e != nil || r.Failed != 0 || r.Reuse == nil {
					t.Fatal(e, r.Failed, r.Reuse)
				}
				if level == 1 {
					ref = r.Planned
				} else if ref != r.Planned {
					t.Fatal("exact cold plan", ref, r.Planned)
				}
				l, p := o447Bytes(t, filepath.Join(dir, "plan-cache"))
				t.Logf("level=%d phase=cold cache_logical=%d cache_physical=%d compressed_raw=%d compressed_out=%d count=%d compress_ns=%d wall=%s work=%d plan=%d reuse=%+v", level, l, p, backlogPlan460Raw.Load(), backlogPlan460Encoded.Load(), backlogPlan460Count.Load(), backlogPlan460NS.Load(), elapsed, r.WorkBytes, r.Planned.Bytes, r.Reuse)
				for k := range backlogPlan460Kind {
					x := &backlogPlan460Kind[k]
					if x.n.Load() > 0 {
						t.Logf("level=%d kind=%c entries=%d raw=%d encoded=%d compress_ns=%d", level, k, x.n.Load(), x.raw.Load(), x.coded.Load(), x.ns.Load())
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				// Reset counters and use stock compression writer for later misses;
				// the alternative payload must be readable without any alternate reader.
				backlogPlan460Level = 1
				backlogPlan460NS.Store(0)
				backlogPlan460Raw.Store(0)
				backlogPlan460Encoded.Store(0)
				backlogPlan460Count.Store(0)
				at = time.Now()
				r, e = s.AuthorityOptimize(t.Context(), pol)
				elapsed = time.Since(at)
				if e != nil || r.Failed != 0 || r.Planned != ref || r.Reuse == nil || r.Reuse.Corrupt != 0 {
					t.Fatal("exact warm plan", e, r.Planned, ref, r.Reuse)
				}
				l, p = o447Bytes(t, filepath.Join(dir, "plan-cache"))
				t.Logf("level=%d phase=warm cache_logical=%d cache_physical=%d wall=%s work=%d plan=%d writes=%d reuse=%+v", level, l, p, elapsed, r.WorkBytes, r.Planned.Bytes, backlogPlan460Count.Load(), r.Reuse)
				for i, b := range data {
					o447Check(t, s, fmt.Sprintf("v/%d", i), b)
				}
				o447Deep(t, s)
			}
		})
	}
}
