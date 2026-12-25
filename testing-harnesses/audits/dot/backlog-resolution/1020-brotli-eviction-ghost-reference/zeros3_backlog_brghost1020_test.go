package main

import (
	"bytes"
	"compress/flate"
	"container/list"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type item1019 struct {
	idx    int
	data   []byte
	frame  bool
	charge int
}
type lru1019 struct {
	budget, used int
	items        map[int]*list.Element
	order        list.List
	ghost        [16]int32
	next         int
	track        bool
}

func newLRU1019(b int) *lru1019 { return &lru1019{budget: b, items: map[int]*list.Element{}} }
func (c *lru1019) get(i int) (item1019, bool) {
	e := c.items[i]
	if e == nil {
		return item1019{}, false
	}
	c.order.MoveToFront(e)
	return e.Value.(item1019), true
}
func (c *lru1019) put(i int, b []byte, frame bool) {
	charge := len(b) + repPQpageMemoCost
	if charge > c.budget {
		return
	}
	if p := c.items[i]; p != nil {
		c.used -= p.Value.(item1019).charge
		c.order.Remove(p)
		delete(c.items, i)
	}
	for c.used+charge > c.budget {
		e := c.order.Back()
		v := e.Value.(item1019)
		if c.track {
			c.ghost[c.next] = int32(v.idx) + 1
			c.next = (c.next + 1) % len(c.ghost)
		}
		c.used -= v.charge
		delete(c.items, v.idx)
		c.order.Remove(e)
	}
	c.items[i] = c.order.PushFront(item1019{i, bytes.Clone(b), frame, charge})
	c.used += charge
}

func (c *lru1019) seenEvicted(i int) bool {
	if !c.track {
		return false
	}
	for j, v := range c.ghost {
		if v == int32(i)+1 {
			c.ghost[j] = 0
			return true
		}
	}
	return false
}

type query1019 struct {
	si     int
	off, n int64
}

func plain1019(j *repPQpageJob) []byte {
	if j.s.Page.Type == repPQPageDataV2 || len(j.levels) == 0 {
		return j.values
	}
	return append(append([]byte(nil), j.levels...), j.values...)
}
func payloadSegment1019(j *repPQpageJob, p []byte) []byte {
	out := append([]byte(nil), j.s.Hdr...)
	if j.s.Page.Type == repPQPageDataV2 {
		out = append(out, j.levels...)
	}
	return append(out, p...)
}
func TestBacklogBrotliGhost1020(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1020_PQ")
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	for _, name := range []string{"large-brotli", "hold-code7", "hold-logs9"} {
		t.Run(name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			comps := map[repPQID][]byte{}
			recipe, _, _, e := repPQEncode(bytes.NewReader(body), int64(len(body)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("component conflict")
				}
				comps[id] = bytes.Clone(b)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			var fetched, count int64
			get := func(id repPQID) ([]byte, error) {
				b, ok := comps[id]
				if !ok || sha256.Sum256(b) != [32]byte(id) {
					return nil, fmt.Errorf("identity")
				}
				fetched += int64(len(b))
				count++
				return b, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, recipe, get, lim); e != nil || !bytes.Equal(out.Bytes(), body) {
				t.Fatal("native full", e)
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			var pages []int
			for i, s := range rec.Segs {
				if (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQCompBrotli5 && s.Comp <= repPQCompBrotli9 && s.Total > 1 {
					pages = append(pages, i)
				}
			}
			if len(pages) < 4 {
				t.Fatal("insufficient actual native predictor pages")
			}
			trace := map[string][]query1019{}
			for _, si := range pages {
				s := rec.Segs[si]
				step := min(int64(4096), max(int64(1), s.Total/2))
				for off := int64(0); off < s.Total; off += step {
					trace["sequential"] = append(trace["sequential"], query1019{si, off, min(step, s.Total-off)})
				}
			}
			for i := 0; i < 240; i++ {
				var si int
				if i%5 < 4 {
					si = pages[(i*7)%min(12, len(pages))]
				} else {
					si = pages[(i*31+17)%len(pages)]
				}
				s := rec.Segs[si]
				off := int64(i*137) % s.Total
				trace["mixed"] = append(trace["mixed"], query1019{si, off, min(int64(4096), max(int64(1), min(s.Total/2, s.Total-off)))})
			}
			for i := 0; i < 240; i++ {
				si := pages[(i*37+19)%len(pages)]
				p := rec.Segs[si]
				off := int64(i*191) % p.Total
				trace["uniform"] = append(trace["uniform"], query1019{si, off, min(int64(4096), max(int64(1), min(p.Total/2, p.Total-off)))})
				base := 0
				if i >= 120 {
					base = min(12, max(0, len(pages)-12))
				}
				if i%5 < 4 {
					si = pages[base+(i*7)%min(12, len(pages)-base)]
				} else {
					si = pages[(i*31+17)%len(pages)]
				}
				p = rec.Segs[si]
				off = int64(i*137) % p.Total
				trace["shift"] = append(trace["shift"], query1019{si, off, min(int64(4096), max(int64(1), min(p.Total/2, p.Total-off)))})
			}
			for _, budget := range []int{16 << 10, 64 << 10, 128 << 10} {
				for _, pattern := range []string{"sequential", "mixed", "uniform", "shift"} {
					queries := trace[pattern]
					for trial := 0; trial < 3; trial++ {
						for j := 0; j < 3; j++ {
							arm := (trial + j) % 3
							c := newLRU1019(budget)
							if arm == 2 {
								c.track = true
								c.budget -= 96
							}
							fetched, count = 0, 0
							hits, frameHits, frames, misses := 0, 0, 0, 0
							at := time.Now()
							for _, q := range queries {
								s := &rec.Segs[q.si]
								cached, ok := c.get(q.si)
								var full []byte
								if ok {
									hits++
									if !cached.frame {
										full = cached.data
									} else {
										frameHits++
										d := repPQnewDecoder(rec, get, lim)
										job, e := d.pagePrep(q.si)
										if e != nil {
											t.Fatal(e)
										}
										payload, e := replayBrWire1017(plain1019(job), cached.data)
										if e != nil {
											t.Fatal(e)
										}
										full = payloadSegment1019(job, payload)
									}
								} else {
									misses++
									d := repPQnewDecoder(rec, get, lim)
									job, e := d.pagePrep(q.si)
									if e != nil {
										t.Fatal(e)
									}
									allowFrame := arm == 1 || arm == 2 && c.seenEvicted(q.si)
									if allowFrame {
										brBlocks642 = nil
										brCapture642 = true
									}
									full, e = repPQpageFinish(d.cp, job)
									brCapture642 = false
									if e != nil {
										t.Fatal(e)
									}
									cachedFrame := false
									if allowFrame && len(brBlocks642) == 1 && !brBlocks642[0].stored && brBlocks642[0].last && brBlocks642[0].start == 0 {
										block := brBlocks642[0]
										p := plain1019(job)
										start := len(s.Hdr)
										if s.Page.Type == repPQPageDataV2 {
											start += len(job.levels)
										}
										payload := full[start:]
										z, e := brCompact1012(block.cmd, true, flate.BestCompression)
										if e != nil {
											t.Fatal(e)
										}
										frame := frameBr1014(block, p, payload, z)
										if len(frame) < len(full) {
											check, e := replayBrWire1017(p, frame)
											if e != nil || !bytes.Equal(check, payload) {
												t.Fatal("frame admission proof", e)
											}
											c.put(q.si, frame, true)
											frames++
											cachedFrame = true
										}
									}
									brBlocks642 = nil
									if !cachedFrame {
										c.put(q.si, full, false)
									}
								}
								if int64(len(full)) != s.Total || !bytes.Equal(full[q.off:q.off+q.n], body[s.Off+q.off:s.Off+q.off+q.n]) {
									t.Fatal("exact requested range")
								}
							}
							t.Logf("brghost1020 corpus=%s pages=%d trace=%s budget=%d trial=%d arm=%d queries=%d hits=%d misses=%d frame_hits=%d frame_admits=%d actual_component_calls=%d component_bytes=%d wall_ns=%d used=%d", name, len(pages), pattern, budget, trial, arm, len(queries), hits, misses, frameHits, frames, count, fetched, time.Since(at).Nanoseconds(), c.used)
						}
					}
				}
			}
		})
	}
}
