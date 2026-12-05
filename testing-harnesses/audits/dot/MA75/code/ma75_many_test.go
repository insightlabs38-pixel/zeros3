package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

func TestMA75SparseTensorGeometry(t *testing.T) {
	for _, p := range [][3]int{{2, 64, 130}, {16384, 16, 8192}, {129, 8, 1}, {127, 16, 1}, {128, 32, 1}} {
		_, raw, o := m75Wire(t, p[0], p[1], p[2])
		rng := rand.New(rand.NewPCG(uint64(p[0]), 75))
		off := []int{0, 1, len(raw) - 12, len(raw) - 1, len(raw), 53, oInt(o.T[len(o.T)-1].Off) - 1, oInt(o.T[len(o.T)-1].Off)}
		for range 48 {
			off = append(off, rng.IntN(len(raw)))
		}
		sig := sha256.New()
		for _, x := range off {
			for _, n := range []int{0, min(1, len(raw)-x), min(571, len(raw)-x)} {
				d, _, e := o.ReadRange(context.Background(), int64(x), int64(n), nil, ncNumcoreDecOpts{Workers: 4})
				m75Okay(t, e)
				if !bytes.Equal(d, raw[x:x+n]) {
					t.Fatalf("fixture %v range [%d,+%d) differs", p, x, n)
				}
				sig.Write(d)
			}
		}
		m75Log(t, map[string]any{"fixture": p, "dense_range_proofs": len(off) * 3, "range_sha": fmt.Sprintf("%x", sig.Sum(nil))})
	}
}
func TestMA75GapFollowedPayloadAccounting(t *testing.T) {
	_, raw, o := m75Wire(t, 64, 32, 3)
	whole, e := o.DecodeTo(context.Background(), io.Discard, nil, ncNumcoreDecOpts{})
	m75Okay(t, e)
	_, rr, e := o.ReadRange(context.Background(), 0, int64(len(raw)), nil, ncNumcoreDecOpts{Workers: 2})
	m75Okay(t, e)
	want := 64*32 + o.GapPLen
	m75Log(t, map[string]any{"physical_payload_expected": want, "whole": whole.PayloadBytes, "range": rr.PayloadBytes, "gap": o.GapPLen})
	if os.Getenv("MA75_REQUIRE_STATS") == "1" && (whole.PayloadBytes != want || rr.PayloadBytes != want) {
		t.Fatal("missing successful gap ReaderAt from counters")
	}
}
func BenchmarkMA75ManyTensors(b *testing.B) {
	for _, n := range []int{64, 4096, 32768} {
		_, raw, o := m75Wire(b, n*2, 16, n)
		for _, dst := range []struct {
			name string
			i    int
		}{{"front", 0}, {"tail", n - 1}} {
			b.Run(fmt.Sprintf("%d/%s", n, dst.name), func(b *testing.B) {
				off := o.T[dst.i].Off + 7
				const out = 11
				b.ReportAllocs()
				for b.Loop() {
					buf, st, e := o.ReadRange(context.Background(), off, out, nil, ncNumcoreDecOpts{Workers: 1})
					m75Okay(b, e)
					if st.Windows != 2 || !bytes.Equal(buf, raw[off:off+out]) {
						b.Fatal("range")
					}
				}
			})
		}
	}
}
