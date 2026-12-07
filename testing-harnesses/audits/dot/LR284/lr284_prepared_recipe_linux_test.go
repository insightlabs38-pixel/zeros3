package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type lr284Span struct{ a, z int64 }

func lr284Spans(offsets []int64, width int64, union bool) []lr284Span {
	out := make([]lr284Span, 0, len(offsets))
	if !union {
		for _, k := range offsets {
			out = append(out, lr284Span{k, k + width})
		}
		return out
	}
	ks := append([]int64(nil), offsets...)
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	for _, k := range ks {
		if n := len(out); n > 0 && out[n-1].z >= k {
			out[n-1].z = max(out[n-1].z, k+width)
		} else {
			out = append(out, lr284Span{k, k + width})
		}
	}
	return out
}

func TestLR284PreparedSameRootRecipe(t *testing.T) {
	har, gi, paths := os.Getenv("MA492_DATA"), os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if har == "" || gi == "" || paths == "" {
		t.Fatal("require pinned native data")
	}
	for _, path := range []string{
		filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"),
		filepath.Join(gi, "gisette-dict-256-snappy-v1.parquet"),
		filepath.Join(paths, "go-src-paths-duckdb.parquet"),
		filepath.Join(har, "har-16-zstd.parquet"),
	} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			input, e := os.ReadFile(path)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("part", input)
			root, _, e := l.s.repConstructAt(l.man("part"), nil, nil, 0, true)
			mustOK(t, e)
			full, e := seekRead(t, l.s, root, 0, int64(len(input)))
			mustOK(t, e)
			if !bytes.Equal(input, full) {
				t.Fatal("original whole proof differs")
			}
			t.Logf("LR284 file=%s input=%x root=%x", filepath.Base(path), sha256.Sum256(input), root.Rep)
			faultSrc := l.s.newRepSource(root.Descs, nil)
			faultCall, e := (&repEnv{Src: faultSrc, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			lr284FaultProof(t, faultCall)
			faultSrc.close()
			const width int64 = 4096
			for _, shape := range []string{"spread", "two-clusters"} {
				rng := rand.New(rand.NewSource(284))
				bound := int64(len(input)) - width
				var offsets [64]int64
				for i := range offsets {
					if shape == "two-clusters" {
						low := bound / 5
						if i%2 == 1 {
							low = bound * 3 / 5
						}
						offsets[i] = low + rng.Int63n(min(bound-low, 1<<15)+1)
					} else {
						offsets[i] = rng.Int63n(bound + 1)
					}
				}
				for _, n := range []int{4, 16, 32, 64} {
					for _, comb := range []string{"windows", "union"} {
						spans := lr284Spans(offsets[:n], width, comb == "union")
						var oracle repPQRangeStats
						for cycle := 0; cycle < 6; cycle++ {
							order := []string{"native", "reparse", "prepared", "alias"}
							if cycle%2 == 1 {
								order = []string{"alias", "prepared", "reparse", "native"}
							}
							for _, arm := range order {
								runtime.GC()
								var a, b runtime.MemStats
								runtime.ReadMemStats(&a)
								pc, tm := ma483CPU(t), time.Now()
								var observed repPQRangeStats
								var src *storeRepSource
								var call *repCall
								var rec *repPQRecipe
								parses := 0
								if arm != "native" {
									src = l.s.newRepSource(root.Descs, nil)
									call, e = (&repEnv{Src: src, Limits: repProdLimits, Cache: l.s.repCache()}).open(root.Rep)
									mustOK(t, e)
									if call.Rep.Kind != repKindParquet || call.Rep.Size != root.ObjSize {
										t.Fatal("wrong trusted native kind")
									}
									if arm == "prepared" {
										rec, e = repSCparquetReadRecipe(call)
										mustOK(t, e)
										parses++
									}
								}
								for _, q := range spans {
									if q.a < 0 || q.z > root.ObjSize || q.z <= q.a || q.z-q.a > 64<<20 {
										t.Fatal("out-of-scope internal range")
									}
									var got []byte
									if arm == "native" {
										got, e = seekRead(t, l.s, root, q.a, q.z-q.a)
										mustOK(t, e)
									} else {
										var out bytes.Buffer
										var st repPQRangeStats
										if arm == "prepared" {
											st, e = repPQdecodeRange(&out, rec, func(id repPQID) ([]byte, error) { return call.structuredGet(id) }, q.a, q.z-q.a, repStructuredParquetLimits())
										} else {
											st, e = repSCParquetRangeTo(call, &out, q.a, q.z-q.a)
											parses++
										}
										mustOK(t, e)
										got = out.Bytes()
										observed.Pages += st.Pages
										observed.Bytes += st.Bytes
										observed.Nodes += st.Nodes
										observed.Components += st.Components
									}
									if !bytes.Equal(got, input[q.a:q.z]) {
										t.Fatal("exact merged or original bytes differ")
									}
								}
								if src != nil {
									src.close()
								}
								cpu, wall := ma483CPU(t)-pc, time.Since(tm)
								runtime.ReadMemStats(&b)
								if arm != "native" {
									if oracle == (repPQRangeStats{}) {
										oracle = observed
									}
									if observed != oracle {
										t.Fatalf("physical decoder work changed: got %#v want %#v", observed, oracle)
									}
								}
								t.Logf("LR284 file=%s shape=%s comb=%s batch=%d mode=%s cycle=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d exact=%d intervals=%d parses=%d comps=%d bytes=%d nodes=%d pages=%d", filepath.Base(path), shape, comb, n, arm, cycle, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, n, len(spans), parses, observed.Components, observed.Bytes, observed.Nodes, observed.Pages)
							}
						}
					}
				}
			}
		})
	}
}

// Same failure should terminate exactly at the same demand boundary. Use an
// injected I/O fault, not a corrupted format or changed validation policy.
func lr284FaultProof(t *testing.T, call *repCall) {
	rec, e := repSCparquetReadRecipe(call)
	mustOK(t, e)
	ix := -1
	for i, x := range rec.Segs {
		if x.Kind == repPQSegData && x.Present > 0 && x.Total > 4 {
			ix = i
			break
		}
	}
	if ix < 0 {
		t.Fatal("no independent data replay in the fault fixture")
	}
	off, n := rec.Segs[ix].Off, min(rec.Segs[ix].Total, 4096)
	var want error
	var wantBytes []byte
	for ord := range 2 {
		q := rec
		if ord == 0 {
			q, e = repSCparquetReadRecipe(call)
			mustOK(t, e)
		}
		var w bytes.Buffer
		_, e = repPQdecodeRange(&w, q, func(repPQID) ([]byte, error) { return nil, io.ErrUnexpectedEOF }, off, n, repStructuredParquetLimits())
		if !errors.Is(e, io.ErrUnexpectedEOF) {
			t.Fatalf("configured source failure not returned: %v", e)
		}
		if ord == 0 {
			want = e
			wantBytes = bytes.Clone(w.Bytes())
		} else if want.Error() != e.Error() || !bytes.Equal(wantBytes, w.Bytes()) {
			t.Fatal("prepared read changed failure or escaped output")
		}
	}
}
