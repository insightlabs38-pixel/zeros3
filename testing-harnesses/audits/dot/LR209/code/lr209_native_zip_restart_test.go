package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

// TestLR209RestartedZipMember measures the existing predictive DEFLATE range
// materializer against whole native replay. No ZIP representation is changed.
func TestLR209RestartedZipMember(t *testing.T) {
	for _, shape := range []string{"text", "mixed", "mostly-stored"} {
		t.Run(shape, func(t *testing.T) {
			raw := b5Text(2090, 2<<20)
			if shape == "mixed" || shape == "mostly-stored" {
				random := b7Rand(2091, len(raw))
				for i := 0; i < len(raw); i += 64 << 10 {
					if shape == "mostly-stored" || i%(256<<10) == 0 {
						copy(raw[i:i+64<<10], random[i:i+64<<10])
					}
				}
				if shape == "mostly-stored" {
					copy(raw[512<<10:], b5Text(2092, 32<<10))
				}
			}
			var comp bytes.Buffer
			fw, e := flate.NewWriter(&comp, 6)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = fw.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = fw.Close(); e != nil {
				t.Fatal(e)
			}
			input := comp.Bytes()
			sink := &zipPlainSink{}
			st, rest, e := repIREncodeStream(bytes.NewReader(input), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, sink)
			if e != nil || len(rest) != 0 || !bytes.Equal(sink.plain, raw) {
				t.Fatal("native stream analysis", e, len(rest))
			}
			ix, e := st.Index()
			if e != nil {
				t.Fatal(e)
			}
			unit := func(i int) ([]byte, error) {
				if i < 0 || i >= len(sink.units) {
					return nil, fmt.Errorf("unit out of range: %d", i)
				}
				return sink.units[i], nil
			}
			var orig bytes.Buffer
			start := time.Now()
			if e := repIRReconstructStream(&orig, st.Skeleton, unit, bytes.NewReader(raw), repIRStreamDecodeOptions{Workers: 1}); e != nil || !bytes.Equal(input, orig.Bytes()) {
				t.Fatal("stream oracle", e)
			}
			t.Logf("LR209 shape %s plain_B %d wire_B %d recipe_B %d skeleton_B %d blocks %d units %d full_replay_us %d sha %x",
				shape, len(raw), len(input), st.UnitBytes, len(st.Skeleton), st.Blocks, st.Units, time.Since(start).Microseconds(), sha256.Sum256(input))
			for _, step := range []int{1, 4, 16} {
				chosen := ix.Checkpoints(step)
				var same, wrong int
				var bytesRead, usedBytes, touched int64
				var took time.Duration
				rand := rand.New(rand.NewPCG(209, 1))
				for i := range 24 {
					lo := int64(rand.IntN(len(input)))
					if i == 0 {
						lo = 0
					}
					if i == 1 {
						lo = int64(len(input)) - 1
					}
					if i == 2 {
						lo = int64(len(input)) / 2
					}
					hi := min(int64(len(input)), lo+4096)
					usedBytes += hi - lo
					at := func(a, b int64) ([]byte, error) {
						if a < 0 || b < a || b > int64(len(raw)) {
							return nil, fmt.Errorf("plaintext outside bounds %d:%d", a, b)
						}
						bytesRead += b - a
						return raw[a:b], nil
					}
					now := time.Now()
					got, need, e := repIRMaterializeRange(st.Skeleton, chosen, step, unit, at, lo, hi)
					took += time.Since(now)
					if e == nil && bytes.Equal(got, input[lo:hi]) {
						same++
						touched += int64(need.UnitsDecoded)
					} else {
						wrong++
						t.Logf("LR209 unsupported shape %s step %d range %d:%d err %v first_unit %d returned_B %d", shape, step, lo, hi, e, need.FirstUnit, len(got))
					}
				}
				t.Logf("LR209 shape %s step %d index_B %d exact %d wrong %d requested_wire_B %d actual_plain_requested_B %d decoded_units %d range_total_us %d",
					shape, step, len(chosen.Marshal()), same, wrong, usedBytes, bytesRead, touched, took.Microseconds())
				if same+wrong != 24 {
					t.Fatal("incomplete oracle coverage")
				}
			}
		})
	}
}
