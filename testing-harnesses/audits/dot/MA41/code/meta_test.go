package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestMA41CanonicalWidths(t *testing.T) {
	values := []uint64{0, 1, math.MaxUint64}
	for i := 1; i < 64; i++ {
		v := uint64(1) << i
		values = append(values, v-1, v, v+1)
	}
	for _, want := range values {
		wire := binary.AppendUvarint(nil, want)
		r := repZSskelReader{b: append(wire, 0xA5)}
		got, err := r.uv()
		if err != nil || got != want || r.p != len(wire) || r.b[r.p] != 0xA5 {
			t.Fatalf("canonical v=%d got=%d n=%d err=%v", want, got, r.p, err)
		}
	}
	for _, tc := range []struct {
		wire  []byte
		issue string
	}{
		{[]byte{0x81, 0x00}, "non-minimal varint"},
		{[]byte{0x80}, "bad varint"},
		{[]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02}, "bad varint"},
	} {
		r := repZSskelReader{b: append([]byte{0xA5}, tc.wire...), p: 1}
		v, err := r.uv()
		if err == nil || !strings.Contains(err.Error(), tc.issue) || v != 0 || r.p != 1 {
			t.Fatalf("rejected encoding %x: got value=%d offset=%d err=%v", tc.wire, v, r.p, err)
		}
	}

}

func BenchmarkMA41Metadata(b *testing.B) {
	f := lr29Prepare(b, "nginx", "mixed")
	b.Run("cold-seeker", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sk, e := repSeekerOf(f.call)
			if e != nil || sk == nil {
				b.Fatalf("cold constructor: %v", e)
			}
		}
	})
	b.Run("seek-sections", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, seek, reach, e := zstdRecipeReach(f.call.Rep)
			if e != nil || len(seek) == 0 || len(seek) != len(reach) {
				b.Fatalf("recipe: %v", e)
			}
		}
	})
	b.Run("skeleton", func(b *testing.B) {
		wire := f.sk.s.Marshal()
		b.ReportAllocs()
		for b.Loop() {
			s, e := repZSUnmarshal(wire, repZstdLimits())
			if e != nil || s == nil {
				b.Fatalf("skeleton: %v", e)
			}
		}
	})
	for _, p := range []int{10, 50, 90} {
		sg := f.sk.segs[len(f.sk.segs)*p/100]
		if sg.block < 1 {
			b.Fatalf("not a replay block")
		}
		b.Run(fmt.Sprintf("state/%d", p), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := f.sk.state(f.call, sg); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
