package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1900() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogReferencePhysicalSnappyCooked1900(t *testing.T) {
	root := "/tmp/zs-resume/studies/1895/data"
	raw, e := os.ReadFile(root + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256 string
		Bytes        int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, r.Name))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual source identity")
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			var pages, explicit, eligible, timed int
			var oldCpu, newCpu int64
			var oldAlloc, newAlloc uint64
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					if c.Codec != repPQCodecSnappy {
						continue
					}
					e = f.Pages(src, c, func(p *repPQPage, _ []byte) error {
						wire, e := repPQReadPayload(src, p)
						if e != nil {
							return e
						}
						if p.Type == repPQPageDataV2 {
							if !p.IsComp {
								return nil
							}
							n := int(p.RepLen + p.DefLen)
							if n < 0 || n > len(wire) {
								return fmt.Errorf("levels")
							}
							wire = wire[n:]
						}
						body, _, e := repSNParse(wire, repSNLimits{})
						if e != nil {
							return e
						}
						pages++
						cp := repPQNewCompressor(repPQCodecSnappy, lim)
						got, cr, e := cp.Analyze(wire, int64(len(body)))
						if e != nil || !bytes.Equal(got, body) {
							return fmt.Errorf("native source %v", e)
						}
						if cr.ID != repPQCompSnapCmds {
							return nil
						}
						explicit++
						v, e := replayCooked1900(cr.Cmds, body, repSNLimits{MaxDecoded: lim.MaxPage})
						if e != nil || !bytes.Equal(v, wire) {
							return fmt.Errorf("exact cooked replay %v", e)
						}
						if len(cr.Cmds) < 8<<10 {
							return nil
						}
						eligible++
						if eligible > 8 {
							return nil
						}
						timed++
						for pair := 0; pair < 4; pair++ {
							for j := 0; j < 2; j++ {
								mode := (pair + j) % 2
								runtime.GC()
								var a, z runtime.MemStats
								runtime.ReadMemStats(&a)
								start := time.Now()
								cp0 := cpu1900()
								for i := 0; i < 8; i++ {
									var out []byte
									var e error
									if mode == 0 {
										out, e = cp.Replay(cr, body)
									} else {
										out, e = replayCooked1900(cr.Cmds, body, repSNLimits{MaxDecoded: lim.MaxPage})
									}
									if e != nil || !bytes.Equal(out, wire) {
										return fmt.Errorf("timed physical replay %v", e)
									}
								}
								dt := cpu1900() - cp0
								wall := time.Since(start)
								runtime.ReadMemStats(&z)
								if mode == 0 {
									oldCpu += dt
									oldAlloc += z.TotalAlloc - a.TotalAlloc
								} else {
									newCpu += dt
									newAlloc += z.TotalAlloc - a.TotalAlloc
								}
								t.Logf("eligible=%d mode=%d pair=%d recipe=%d body=%d cpu_ns=%d wall_ns=%d alloc=%d", eligible, mode, pair, len(cr.Cmds), len(body), dt, wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
							}
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			t.Logf("source=%s actual_pages=%d explicit=%d eligible=%d timed=%d cpu_stock=%d cpu_cooked=%d alloc_stock=%d alloc_cooked=%d", r.Name, pages, explicit, eligible, timed, oldCpu, newCpu, oldAlloc, newAlloc)
		})
	}
}
