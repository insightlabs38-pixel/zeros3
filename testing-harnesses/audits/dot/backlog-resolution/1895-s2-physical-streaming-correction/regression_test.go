package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1895() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func deflate1895(b []byte) int {
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, 9)
	if e != nil {
		panic(e)
	}
	w.Write(b)
	w.Close()
	return min(len(b), z.Len())
}
func TestBacklogReferenceSnappyStreamingCorrection1895(t *testing.T) {
	root := "/tmp/zs-resume/studies/1895/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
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
				t.Fatal("physical source identity")
			}
			source := bytes.NewReader(b)
			f, e := repPQOpen(source, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			// Native full source reconstruction from actual ordinary representation, before correction studies.
			comps := map[repPQID][]byte{}
			recipe, _, _, e := repPQEncode(source, int64(len(b)), repPQOptions{Limits: lim}, func(_ string, id repPQID, p []byte) error {
				if sha256.Sum256(p) != id {
					return fmt.Errorf("native component identity")
				}
				comps[id] = bytes.Clone(p)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			var whole bytes.Buffer
			if e = repPQDecode(&whole, recipe, func(id repPQID) ([]byte, error) {
				v, ok := comps[id]
				if !ok {
					return nil, fmt.Errorf("missing component")
				}
				return v, nil
			}, lim); e != nil || !bytes.Equal(whole.Bytes(), b) {
				t.Fatalf("whole identity %v", e)
			}
			var pages, explicit, hits, totalcmd, oldPrice, newPrice, oldRaw, newRaw int
			var timings [3]int64
			var alloc [3]uint64
			var timed int
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					if c.Codec != repPQCodecSnappy {
						continue
					}
					e = f.Pages(source, c, func(p *repPQPage, _ []byte) error {
						pack, e := repPQReadPayload(source, p)
						if e != nil {
							return e
						}
						if p.Type == repPQPageDataV2 {
							if !p.IsComp {
								return nil
							}
							v := int(p.DefLen + p.RepLen)
							if v < 0 || v > len(pack) {
								return fmt.Errorf("level bound")
							}
							pack = pack[v:]
						}
						body, real, e := repSNParse(pack, repSNLimits{})
						if e != nil {
							return e
						}
						pages++
						cp := repPQNewCompressor(repPQCodecSnappy, lim)
						got, cr, e := cp.Analyze(pack, int64(len(body)))
						if e != nil || !bytes.Equal(got, body) {
							return fmt.Errorf("native analysis %v", e)
						}
						if cr.ID != repPQCompSnapCmds {
							return nil
						}
						explicit++
						guessWire := repSNEncodeFragments(body, repSNEncodeCPP15)
						guess, e := lr57CommandsOnly(guessWire, repSNLimits{})
						if e != nil {
							return e
						}
						fix, n := lr57CorrectEncode(real, guess, 4)
						hits += n
						totalcmd += len(real)
						oldRaw += len(cr.Cmds)
						newRaw += len(fix)
						oldPrice += deflate1895(cr.Cmds)
						newPrice += deflate1895(fix)
						stream, e := streamCorrection1895(fix, body)
						if e != nil || !reflect.DeepEqual(stream, real) {
							return fmt.Errorf("exact streamed correction %v", e)
						}
						var out bytes.Buffer
						if e = repSNReplay(&out, body, stream); e != nil || !bytes.Equal(out.Bytes(), pack) {
							return fmt.Errorf("physical original payload")
						}
						// Bounded sampling: the first eight explicit pages per complete file, all three rotated arms.
						if explicit <= 8 {
							timed++
							for pair := 0; pair < 3; pair++ {
								for j := 0; j < 3; j++ {
									mode := (j + pair) % 3
									runtime.GC()
									var a, z runtime.MemStats
									runtime.ReadMemStats(&a)
									t0 := time.Now()
									cpu := cpu1895()
									for i := 0; i < 4; i++ {
										if mode == 0 {
											v, e := cp.Replay(cr, body)
											if e != nil || !bytes.Equal(v, pack) {
												return fmt.Errorf("stock replay %v", e)
											}
										} else {
											var cmds []repSNCmd
											if mode == 1 {
												gu, e := lr57CommandsOnly(repSNEncodeFragments(body, repSNEncodeCPP15), repSNLimits{})
												if e != nil {
													return e
												}
												cmds, e = lr57CorrectDecodeMode(fix, gu, len(body), true)
												if e != nil {
													return e
												}
											} else {
												cmds, e = streamCorrection1895(fix, body)
												if e != nil {
													return e
												}
											}
											var o bytes.Buffer
											if e = repSNReplay(&o, body, cmds); e != nil || !bytes.Equal(o.Bytes(), pack) {
												return fmt.Errorf("timed correction %v", e)
											}
										}
									}
									dt := cpu1895() - cpu
									wall := time.Since(t0)
									runtime.ReadMemStats(&z)
									timings[mode] += dt
									alloc[mode] += z.TotalAlloc - a.TotalAlloc
									t.Logf("explicit=%d mode=%d pair=%d body=%d cpu_ns=%d wall_ns=%d alloc=%d", explicit, mode, pair, len(body), dt, wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
								}
							}
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			t.Logf("physical=%s pages=%d explicit=%d exact_matches=%d cmds=%d row_recipe=%d correction=%d matched_deflate_row=%d correction=%d timed_pages=%d cpu=%v alloc=%v", r.Name, pages, explicit, hits, totalcmd, oldRaw, newRaw, oldPrice, newPrice, timed, timings, alloc)
		})
	}
}
