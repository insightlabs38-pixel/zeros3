package main

import (
	"bytes"
	"io"
	"strconv"
	"testing"
)

func BenchmarkMA40Range(b *testing.B) {
	raw, want := lr28Read(b, "nginx.tar.zst"), lr28Read(b, "nginx.tar")
	for _, explicit := range []bool{false, true} {
		var units bytes.Buffer
		p, e := repZSParse(bytes.NewReader(raw), io.Discard, &units, repZSOptions{NoSeqModel: explicit, CheckpointEvery: 4})
		if e != nil {
			b.Fatal(e)
		}
		cp := p.Checkpoints[len(p.Checkpoints)/2]
		for _, length := range []int64{4096, 65536, 262144, int64(len(raw)) - cp.CompOff} {
			b.Run(strconv.FormatBool(explicit)+"/"+strconv.FormatInt(length, 10), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					rs, e := repZSReplayFrom(io.Discard, p.Skeleton, &cp, bytes.NewReader(units.Bytes()[cp.UnitOff:]), bytes.NewReader(want), cp.CompOff+length)
					if e != nil || rs.Out < length {
						b.Fatalf("range mismatch: %+v %v", rs, e)
					}
				}
			})
		}
	}
}
