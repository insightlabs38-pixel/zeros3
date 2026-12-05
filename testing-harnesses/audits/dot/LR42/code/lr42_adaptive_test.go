package main

import (
	"bytes"
	"testing"
	"time"
)

func TestLR42AdaptiveHeaders(t *testing.T) {
	dir, cases := lr42Cases(t)
	for _, ca := range cases {
		if ca.Name == "random" || ca.Name == "raw-deflate-stored" || ca.Name == "fixed-codes" {
			continue
		}
		t.Run(ca.Name, func(t *testing.T) {
			plain, comp := lr42Files(t, dir, ca.Name)
			var sink, explicitSink zipPlainSink
			cfg := repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}
			a, _, e := repIREncodeStream(bytes.NewReader(comp), cfg, &sink)
			if e != nil {
				t.Fatal(e)
			}
			cfg.ExplicitDynamic = true
			z, _, e := repIREncodeStream(bytes.NewReader(comp), cfg, &explicitSink)
			if e != nil {
				t.Fatal(e)
			}
			if len(sink.units) != len(explicitSink.units) || !bytes.Equal(a.RangeIndexData, z.RangeIndexData) {
				t.Fatal("explicit shifted units or restart bits")
			}
			for i, u := range sink.units {
				if !bytes.Equal(u, explicitSink.units[i]) {
					t.Fatal("explicit unit bytes differ")
				}
			}
			as, e := repIRParseSkeleton(a.Skeleton, len(plain))
			if e != nil {
				t.Fatal(e)
			}
			zs, e := repIRParseSkeleton(z.Skeleton, len(plain))
			if e != nil {
				t.Fatal(e)
			}
			ix, e := a.Index()
			if e != nil {
				t.Fatal(e)
			}
			u := func(i int) ([]byte, error) { return sink.units[i], nil }
			for _, cut := range []int{0, 512, 2048, 8192, 16384, 32768, 1 << 30} {
				shape := *as
				shape.Blocks = append([]repIRBlockMeta(nil), as.Blocks...)
				num := 0
				for i, b := range shape.Blocks {
					if b.Pred && b.NTokens > cut {
						shape.Blocks[i] = zs.Blocks[i]
						num++
					}
				}
				if len(shape.Blocks) != len(zs.Blocks) {
					t.Fatal("layout mismatch")
				}
				table := shape.Marshal()
				var whole bytes.Buffer
				e := repIRReconstructStream(&whole, table, u, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: ix.UnitBits})
				if e != nil || !bytes.Equal(whole.Bytes(), comp) {
					t.Fatalf("cut %d whole proof %v", cut, e)
				}
				lr42Log(t, map[string]any{"type": "adaptive_case", "case": ca.Name, "cut": cut, "replaced": num, "skeleton_B": len(table), "original_skeleton_B": len(a.Skeleton), "index_B": len(a.RangeIndexData), "compress_B": len(comp)})
				for i, f := range []int64{0, 1, 3, 5, 7, 8} {
					at := max(0, int64(len(comp))-4096) * f / 8
					end := min(at+4096, int64(len(comp)))
					m := &lr42Meter{ReaderAt: bytes.NewReader(plain)}
					pw := &repPlainWin{body: m, size: int64(len(plain)), tr: &repCodecTrace{}, narrow: true}
					start := time.Now()
					got, need, err := repIRMaterializeRange(table, ix, 1, u, pw.at, at, end)
					ns := time.Since(start).Nanoseconds()
					if err != nil || !bytes.Equal(got, comp[at:end]) {
						t.Fatalf("cut %d offset %d: %v", cut, at, err)
					}
					lr42Log(t, map[string]any{"type": "adaptive_range", "case": ca.Name, "cut": cut, "query": i, "body_B": m.n.Load(), "calls": m.calls.Load(), "header_units": need.HeaderUnits, "ns": ns})
				}
			}
		})
	}
}
