package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
	"time"
)

type stream1129Segment struct {
	data, idx []byte
	blocks    []streamBlock
	start     streamMark
	hashes    []uint64
	spans     []streamSpan
	sets      []streamSet
	known     []bool
	sizeWire  []int
}

func stream1129Split(b []byte, target int) [][]byte {
	var out [][]byte
	i := 0
	for i < len(b) {
		e := min(len(b), i+target)
		if e < len(b) {
			if k := bytes.IndexByte(b[e:], '\n'); k >= 0 {
				e += k + 1
			} else {
				e = len(b)
			}
		}
		out = append(out, b[i:e])
		i = e
	}
	return out
}
func TestBacklogStreamSeries1129(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1129_ROOT")
	cases := []struct {
		name, path, sum string
		rule            streamRule
	}{
		{"HDFS", "data/HDFS_2k.log", "7c967000980c086ed55fa6544ba4f05fe66d44622795e890c68caf8bbb635035", streamRule{Match: `^(?P<time>\d{6} \d{6}).*?\b(?P<series>blk_[-]?\d+)`, TimeFormat: "060102 150405"}},
		{"BGL", "hold-data/BGL_2k.log", "2a819ea540909db682005c9cf948387a40729b5c2e9f19d430e29ce704825496", streamRule{Match: `^\S+ (?P<time>\d+) \S+ (?P<series>\S+)`, TimeFormat: "unix"}},
		{"Spark", "hold-data/Spark_2k.log", "2e8b9a37fc5c238253e0b8e18a8bd5e489671def91767ae1192d28c8e1f95901", streamRule{Match: `^(?P<time>\d{2}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \S+ (?P<series>[^:]+):`, TimeFormat: "06/01/02 15:04:05"}},
		{"Hadoop", "hold-data/Hadoop_2k.log", "9ecaeb807d50d5fb5a20982ea66f1c8d32545259a51ce7456c1ab78db0509732", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) \S+ \[[^\]]+\] (?P<series>[^:]+):`, TimeFormat: "2006-01-02 15:04:05,000"}},
		{"Zookeeper", "hold-data/Zookeeper_2k.log", "e40e0af5ef9eb6e4097200f260b9d1f626b3676f861a432e87977242e75543d8", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) - \S+ +\[(?P<series>[^@]+)@\d+\]`, TimeFormat: "2006-01-02 15:04:05,000"}},
	}
	budgets := []int{32, 128, 512}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			original, e := os.ReadFile(filepath.Join(root, "f49-measure", c.path))
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(original)) != c.sum {
				t.Fatal("source pin")
			}
			p, e := newStreamParser(c.rule)
			if e != nil {
				t.Fatal(e)
			}
			for _, segSize := range []int{4 << 10, 16 << 10, 64 << 10} {
				h := streamHeader{Version: streamCatalogVersion, ID: "reference-1129", Rule: c.rule, Segment: int64(segSize), Block: 1024}
				if e = h.check(); e != nil {
					t.Fatal(e)
				}
				var segments []stream1129Segment
				var carry streamMark
				counts := map[string]int{}
				var times []int64
				off := int64(0)
				for _, body := range stream1129Split(original, segSize) {
					ix := h.indexer(p, off, carry)
					ix.add(body)
					ix.finish()
					idx := bytes.Join(ix.frames, nil)
					blocks, _, done, link, end, err := streamFrames(idx, h.chain(off), -1)
					if err != nil || done != int64(len(body)) || link != ix.chain {
						t.Fatal("native closed index chain", err, done)
					}
					for _, b := range blocks {
						if sha256.Sum256(body[b.off:b.off+b.size]) != b.sum {
							t.Fatal("native block proof")
						}
					}
					s := stream1129Segment{data: body, idx: idx, blocks: blocks, start: carry, spans: ix.spans}
					// Build segment-level summaries only from complete original logical records.
					cur := carry
					uniq := map[uint64]struct{}{}
					for _, line := range bytes.SplitAfter(body, []byte("\n")) {
						if len(line) == 0 {
							continue
						}
						if m, ok := p.line(bytes.TrimSuffix(line, []byte("\n"))); ok {
							cur = streamMark{true, m.time, bytes.Clone(m.series)}
							counts[string(cur.series)]++
							times = append(times, cur.time)
						}
						if cur.set {
							uniq[streamHash(cur.series)] = struct{}{}
						}
					}
					if cur.set != end.set || cur.time != end.time || !bytes.Equal(cur.series, end.series) {
						t.Fatal("segment carry exact")
					}
					carry = end
					for v := range uniq {
						s.hashes = append(s.hashes, v)
					}
					slices.Sort(s.hashes)
					for _, maxSize := range budgets {
						filter, ok := newStreamSet(s.hashes, maxSize)
						n := 0
						if ok {
							for _, id := range s.hashes {
								if !filter.has(id) {
									t.Fatal("summary lost member")
								}
							}
							wire, _ := json.Marshal(struct {
								N    int    `json:"n"`
								P    uint   `json:"p"`
								Bits []byte `json:"bits"`
							}{filter.n, filter.p, filter.bits})
							n = len(wire) + len(`,"series":`)
						}
						s.known = append(s.known, ok)
						s.sets = append(s.sets, filter)
						s.sizeWire = append(s.sizeWire, n)
					}
					segments = append(segments, s)
					off += int64(len(body))
				}
				if len(counts) < 2 || len(times) < 100 {
					t.Fatalf("fixture rule low coverage: series=%d times=%d", len(counts), len(times))
				}
				keys := make([]string, 0, len(counts))
				for k := range counts {
					keys = append(keys, k)
				}
				sort.Slice(keys, func(i, j int) bool {
					if counts[keys[i]] == counts[keys[j]] {
						return keys[i] < keys[j]
					}
					return counts[keys[i]] < counts[keys[j]]
				})
				slices.Sort(times)
				lo, hi := times[len(times)/4], times[len(times)/2]
				queries := []struct {
					name string
					q    StreamQuery
				}{{"rare", StreamQuery{Series: []string{keys[0]}}}, {"mid", StreamQuery{Series: []string{keys[len(keys)/2]}}}, {"common", StreamQuery{Series: []string{keys[len(keys)-1]}}}, {"absent", StreamQuery{Series: []string{"__absent_series_1129__"}}}, {"rare-time", StreamQuery{Series: []string{keys[0]}, From: &lo, To: &hi}}, {"time-only", StreamQuery{From: &lo, To: &hi}}}
				for _, q := range queries {
					oracle := bytes.Buffer{}
					cl := &streamClient{ranges: true}
					if e = cl.filter(&oracle, p, original, streamMark{}, &q.q); e != nil {
						t.Fatal(e)
					}
					for bi, budget := range budgets {
						var stock, candidate bytes.Buffer
						var stockIdx, candIdx, summaryBytes, stockN, candN, unknown int
						at := time.Now()
						for _, s := range segments {
							summaryBytes += s.sizeWire[bi]
							if !s.known[bi] {
								unknown++
							}
							if q.q.selects() && !q.q.spans(s.spans) {
								continue
							}
							stockN++
							stockIdx += len(s.idx)
							pass := len(q.q.Series) == 0 || !s.known[bi]
							for _, name := range q.q.Series {
								if s.known[bi] && s.sets[bi].has(streamHash([]byte(name))) {
									pass = true
								}
							}
							if pass {
								candN++
								candIdx += len(s.idx)
							}
							for _, piece := range cl.pieces(nil, 0, s.blocks, &q.q) {
								for _, k := range piece.blocks {
									raw := s.data[k.off : k.off+k.size]
									if e = cl.filter(&stock, p, raw, k.begin, &q.q); e != nil {
										t.Fatal(e)
									}
									if pass {
										if e = cl.filter(&candidate, p, raw, k.begin, &q.q); e != nil {
											t.Fatal(e)
										}
									}
								}
							}
						}
						if !bytes.Equal(stock.Bytes(), oracle.Bytes()) || !bytes.Equal(candidate.Bytes(), oracle.Bytes()) {
							t.Fatalf("exact native selection failed case=%s layout=%d query=%s budget=%d", c.name, segSize, q.name, budget)
						}
						t.Logf("streamseries1129 family=%s segments=%d segment_target=%d series=%d query=%s summary_budget=%d unknown=%d catalog_extra=%d stock_indexes=%d candidate_indexes=%d stock_index_bytes=%d candidate_index_bytes=%d extra_plus_candidate=%d exact_answer=%d proof_wall_ns=%d", c.name, len(segments), segSize, len(keys), q.name, budget, unknown, summaryBytes, stockN, candN, stockIdx, candIdx, summaryBytes+candIdx, oracle.Len(), time.Since(at).Nanoseconds())
					}
				}
			}
		})
	}
}
