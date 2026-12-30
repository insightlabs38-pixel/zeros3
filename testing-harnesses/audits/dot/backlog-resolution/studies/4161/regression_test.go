package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeExactMeshoptFilters4161(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Filter, Prefilter, Wasm, Reference, PrefilterSHA, WasmSHA, ReferenceSHA string
		Stride                                                                        int
		Count                                                                         int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4161/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	if len(rows) != 48 {
		t.Fatal("actual fixture inventory")
	}
	type stat struct {
		views, wasm, reference int
		components, different  int64
		max                    int
	}
	stats := map[string]*stat{}
	for _, q := range rows {
		load := func(name, want string) []byte {
			b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4161_FIXTURES"), name))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
				t.Fatal("actual fixture SHA")
			}
			return b
		}
		p := load(q.Prefilter, q.PrefilterSHA)
		wasm := load(q.Wasm, q.WasmSHA)
		ref := load(q.Reference, q.ReferenceSHA)
		got := make([]byte, len(p))
		if e := meshoptPostfilter(ctx, got, p, q.Stride, q.Filter); e != nil {
			t.Fatal(q.Name, e)
		}
		st := stats[q.Filter]
		if st == nil {
			st = &stat{}
			stats[q.Filter] = st
		}
		st.views++
		if bytes.Equal(got, wasm) {
			st.wasm++
		}
		if bytes.Equal(got, ref) {
			st.reference++
		}
		w, e := DecodeExactMeshoptPostfilter(ctx, p, q.Stride, q.Filter, sha256.Sum256(wasm), 4<<20)
		if bytes.Equal(got, wasm) {
			must(e)
			if !bytes.Equal(w, wasm) {
				t.Fatal("exact wasm projection")
			}
		} else if e == nil || w != nil {
			t.Fatal("incorrect exact output claim")
		}
		w, e = DecodeExactMeshoptPostfilter(ctx, p, q.Stride, q.Filter, sha256.Sum256(ref), 4<<20)
		if bytes.Equal(got, ref) {
			must(e)
			if !bytes.Equal(w, ref) {
				t.Fatal("exact scalar projection")
			}
		} else if e == nil || w != nil {
			t.Fatal("incorrect reference claim")
		}
		if q.Filter == "EXPONENTIAL" && (!bytes.Equal(got, wasm) || !bytes.Equal(got, ref)) {
			t.Fatal("exponential not exact")
		}
		if q.Filter != "EXPONENTIAL" {
			step := q.Stride / 4
			v := func(p []byte, i int) int {
				if step == 1 {
					if q.Filter == "COLOR" {
						return int(p[i])
					}
					return int(int8(p[i]))
				}
				x := uint16(p[i]) | uint16(p[i+1])<<8
				if q.Filter == "COLOR" {
					return int(x)
				}
				return int(int16(x))
			}
			for i := 0; i < len(got); i += step {
				st.components++
				d := v(got, i) - v(wasm, i)
				if d < 0 {
					d = -d
				}
				if d != 0 {
					st.different++
				}
				st.max = max(st.max, d)
				if d > 1 {
					t.Fatal("spec tolerance exceeded", q.Name, d)
				}
			}
		}
	}
	for k, s := range stats {
		t.Logf("actual filter=%s views=%d exactWASM=%d exactScalar=%d componentsCompared=%d differingWASMComponents=%d maxAbsLSB=%d", k, s.views, s.wasm, s.reference, s.components, s.different, s.max)
	}
	if stats["EXPONENTIAL"].views != 14 || stats["EXPONENTIAL"].wasm != 14 {
		t.Fatal("actual exponential coverage")
	}
	// Undefined exponents and degenerate scales never claim exact output.
	for _, v := range []struct {
		b      []byte
		filter string
		stride int
	}{{[]byte{1, 0, 0, 127}, "EXPONENTIAL", 4}, {[]byte{0, 0, 0, 0}, "COLOR", 4}, {[]byte{0, 0, 0, 0}, "OCTAHEDRAL", 4}, {[]byte{0, 0, 0, 0, 0, 0, 0, 0}, "QUATERNION", 8}} {
		if _, e := DecodeExactMeshoptPostfilter(ctx, v.b, v.stride, v.filter, sha256.Sum256(v.b), 64); e == nil {
			t.Fatal("undefined input accepted")
		}
	}
}
