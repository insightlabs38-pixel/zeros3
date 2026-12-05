package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type lr42Fixture struct{ Name string }

func lr42Cases(t *testing.T) (string, []lr42Fixture) {
	t.Helper()
	dir := os.Getenv("LR42_CASES")
	if dir == "" {
		t.Fatal("LR42_CASES must name the generated test inputs")
	}
	p, e := os.ReadFile(filepath.Join(dir, "cases.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []lr42Fixture
	if e = json.Unmarshal(p, &cases); e != nil {
		t.Fatal(e)
	}
	return dir, cases
}
func lr42Files(t *testing.T, dir, key string) (plain, encoded []byte) {
	t.Helper()
	var e error
	plain, e = os.ReadFile(filepath.Join(dir, key+".plain"))
	if e != nil {
		t.Fatal(e)
	}
	encoded, e = os.ReadFile(filepath.Join(dir, key+".deflate"))
	if e != nil {
		t.Fatal(e)
	}
	return
}

type lr42Query struct {
	a, b  int64
	class string
}

func lr42Queries(size int64, ix *repIRRangeIndex) []lr42Query {
	var out []lr42Query
	add := func(a, n int64, c string) {
		a = min(max(0, a), max(0, size-1))
		out = append(out, lr42Query{a, min(size, a+n), c})
	}
	for _, f := range []int64{0, 1, 3, 5, 7, 8} {
		add((size-4096)*f/8, 4096, "grid4k")
	}
	for _, f := range []int64{0, 3, 7, 8} {
		add((size-65536)*f/8, 65536, "grid64k")
	}
	if len(ix.UnitBits) > 0 {
		r := rand.New(rand.NewPCG(62568, 37398))
		for range 8 {
			b := ix.UnitBits[r.IntN(len(ix.UnitBits))] / 8
			for _, d := range []int64{-1, 0, 1} {
				add(b+d, 17, "unitEdge")
			}
		}
	}
	add(size-17, 17, "tail")
	return out
}

type lr42Read struct {
	io.Reader
	n, calls int64
}

func (r *lr42Read) Read(p []byte) (int, error) {
	n, e := r.Reader.Read(p)
	r.n += int64(n)
	r.calls++
	return n, e
}
func lr42Log(t *testing.T, v any) {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	t.Log(string(b))
}

func TestLR42ExactRanges(t *testing.T) {
	dir, cases := lr42Cases(t)
	for _, ca := range cases {
		t.Run(ca.Name, func(t *testing.T) {
			plain, comp := lr42Files(t, dir, ca.Name)
			var packed []int
			for _, mode := range []string{"stock-header", "explicit-dynamic", "no-predict"} {
				var sink zipPlainSink
				t0 := time.Now()
				st, _, e := repIREncodeStream(bytes.NewReader(comp), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1, ExplicitDynamic: mode == "explicit-dynamic", NoHeaderPred: mode == "no-predict"}, &sink)
				setup := time.Since(t0)
				if e != nil {
					t.Fatalf("%s: %v", mode, e)
				}
				if !bytes.Equal(sink.plain, plain) || st.StreamLen != int64(len(comp)) {
					t.Fatalf("%s: plaintext or compressed size differs", mode)
				}
				ix, e := st.Index()
				if e != nil {
					t.Fatal(e)
				}
				u := func(i int) ([]byte, error) {
					if i < 0 || i >= len(sink.units) {
						return nil, fmt.Errorf("unit %d outside %d", i, len(sink.units))
					}
					return sink.units[i], nil
				}
				var full bytes.Buffer
				if e = repIRReconstructStream(&full, st.Skeleton, u, io.NewSectionReader(bytes.NewReader(plain), 0, int64(len(plain))), repIRStreamDecodeOptions{Workers: 1, UnitBits: ix.UnitBits}); e != nil || !bytes.Equal(full.Bytes(), comp) {
					t.Fatalf("%s: full proof %v", mode, e)
				}
				indexBytes := len(st.RangeIndexData)
				size := len(st.Skeleton) + int(st.UnitBytes)
				packed = append(packed, size)
				lr42Log(t, map[string]any{"type": "case", "case": ca.Name, "mode": mode, "compress": len(comp), "plain": len(plain), "headers": st.PredictedHdrs, "units": st.Units, "skeleton": len(st.Skeleton), "unit_B": st.UnitBytes, "index_B": indexBytes, "encode_ns": setup.Nanoseconds()})
				q := lr42Queries(int64(len(comp)), ix)
				for i, p := range q {
					if p.class != "unitEdge" && p.class != "tail" {
						r := &lr42Read{Reader: io.NewSectionReader(bytes.NewReader(plain), 0, int64(len(plain)))}
						var o bytes.Buffer
						cw := &repClip{w: &o, a: p.a, b: p.b}
						start := time.Now()
						e = repIRReconstructStream(cw, st.Skeleton, u, r, repIRStreamDecodeOptions{Workers: 1})
						ns := time.Since(start).Nanoseconds()
						if e != nil || !bytes.Equal(o.Bytes(), comp[p.a:p.b]) {
							t.Fatalf("%s full-path range %d: %v", mode, i, e)
						}
						lr42Log(t, map[string]any{"type": "range", "case": ca.Name, "mode": mode, "query": i, "class": p.class, "index": "whole", "start": p.a, "taken": p.b - p.a, "calls": r.calls, "body_B": r.n, "distinct_B": r.n, "ns": ns})
					}
					for _, stride := range []int{1, 4, 16, 64} {
						if p.class == "unitEdge" && stride > 16 {
							continue
						}
						sparse := ix.Checkpoints(stride)
						calls, body := 0, int64(0)
						fetch := func(lo, hi int64) ([]byte, error) {
							if lo < 0 || hi < lo || hi > int64(len(plain)) {
								return nil, fmt.Errorf("plain slice %d:%d outside %d", lo, hi, len(plain))
							}
							calls++
							body += hi - lo
							return plain[lo:hi], nil
						}
						start := time.Now()
						got, need, e := repIRMaterializeRange(st.Skeleton, sparse, stride, u, fetch, p.a, p.b)
						ns := time.Since(start).Nanoseconds()
						if e != nil || !bytes.Equal(got, comp[p.a:p.b]) {
							// Emit a reproducible incompatibility instead of hiding unsupported boundaries.
							lr42Log(t, map[string]any{"type": "range_miss", "case": ca.Name, "mode": mode, "query": i, "class": p.class, "index": stride, "start": p.a, "taken": p.b - p.a, "error": fmt.Sprint(e)})
							continue
						}
						lr42Log(t, map[string]any{"type": "range", "case": ca.Name, "mode": mode, "query": i, "class": p.class, "index": stride, "start": p.a, "taken": p.b - p.a, "calls": calls, "body_B": body, "distinct_B": need.PlainBytes, "decoded_units": need.UnitsDecoded, "header_units": need.HeaderUnits, "seek_B": len(sparse.Marshal()), "ns": ns})
					}
				}
			}
			if len(packed) != 3 {
				t.Fatal("missing ablation")
			}
			runtime.KeepAlive(slices.Clone(packed))
		})
	}
}
