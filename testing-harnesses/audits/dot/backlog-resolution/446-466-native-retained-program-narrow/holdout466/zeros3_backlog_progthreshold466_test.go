package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProgThreshold466(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	// Collect native retained wide programs once per distinct genuine history;
	// compare construction and retained bytes under thresholds, not whole graph
	// CPU inferred from a single arm.
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go-held", []string{"wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX-held", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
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
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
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
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2}, Profile: "mixed", Discovery: "sketch", Locality: []int{0, 32}, FastReencode: true}
			pol.noPlanCache = true
			rgProgTamper = func([]rgProgOp) {}
			defer func() { rgProgTamper = nil }()
			g, e := s.rgBuild(t.Context(), pol.norm())
			if e != nil {
				t.Fatal(e)
			}
			defer g.close()
			if e = g.generate(t.Context()); e != nil {
				t.Fatal(e)
			}
			var programs [][]dwDcoreOp
			var total, options int
			for _, nd := range g.nodes {
				for _, o := range nd.opts {
					options++
					if len(o.prog) == 0 {
						continue
					}
					ops := make([]dwDcoreOp, len(o.prog))
					var pos int64
					for i, x := range o.prog {
						ops[i] = dwDcoreOp{TPos: pos, N: int64(x.n), Off: x.off, Base: int(x.base)}
						pos += int64(x.n)
					}
					programs = append(programs, ops)
					total += len(ops)
				}
			}
			if len(programs) == 0 {
				t.Fatal("no actual retained programs")
			}
			t.Logf("family=%s actual_programs=%d rows=%d options=%d added_slice_field_bytes=%d", f.name, len(programs), total, options, options*24)
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 4; j++ {
					threshold := []int{0, 32, 128, 256}[(j+rep)%4]
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var nprog, phys int64
					wide := make([][]rgProgOp, len(programs))
					narrow := make([][]rgProg32Op, len(programs))
					for i, ops := range programs {
						if threshold > 0 && len(ops) >= threshold {
							narrow[i] = rgCompact32(ops)
						}
						if narrow[i] != nil {
							nprog++
							phys += int64(cap(narrow[i])) * 12
						} else {
							wide[i] = rgCompact(ops)
							if wide[i] == nil {
								t.Fatal("stock compaction")
							}
							phys += int64(cap(wide[i])) * 16
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					for i, ops := range programs {
						for j, x := range ops {
							if narrow[i] != nil {
								v := narrow[i][j]
								if int(v.base) != x.Base || int64(v.n) != x.N || x.Base >= 0 && int64(v.off) != x.Off {
									t.Fatal("exact narrow row")
								}
							} else {
								v := wide[i][j]
								if int(v.base) != x.Base || int64(v.n) != x.N || x.Base >= 0 && v.off != x.Off {
									t.Fatal("exact wide row")
								}
							}
						}
					}
					t.Logf("threshold=%d rep=%d programs=%d narrow=%d backing=%d construction_wall=%s alloc=%d", threshold, rep, len(programs), nprog, phys, wall, z.TotalAlloc-a.TotalAlloc)
					runtime.KeepAlive(wide)
					runtime.KeepAlive(narrow)
				}
			}
			for i, b := range data {
				o447Check(t, s, fmt.Sprintf("v/%d", i), b)
			}
			o447Deep(t, s)
		})
	}
}
