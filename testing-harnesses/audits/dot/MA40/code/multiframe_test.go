package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestMA40MultiFrameExact(t *testing.T) {
	a, ap := lr28Read(t, "lua.tar.zst"), lr28Read(t, "lua.tar")
	b, bp := lr28Read(t, "lua-next.tar.zst"), lr28Read(t, "lua-next.tar")
	c, cp := lr28Read(t, "synthetic-raw-frame.tar.zst"), lr28Read(t, "synthetic-raw-frame.tar")
	payload := []byte("release corpus provenance")
	skip := binary.LittleEndian.AppendUint32(nil, repZSmagicSkip)
	skip = binary.LittleEndian.AppendUint32(skip, uint32(len(payload)))
	skip = append(skip, payload...)
	want := bytes.Join([][]byte{ap, bp, cp}, nil)
	raw := bytes.Join([][]byte{a, skip, b, c}, nil)
	for _, explicit := range []bool{false, true} {
		var units, decoded, out bytes.Buffer
		p, e := repZSParse(bytes.NewReader(raw), &decoded, &units, repZSOptions{NoSeqModel: explicit, CheckpointEvery: 4})
		if e != nil || !bytes.Equal(decoded.Bytes(), want) {
			t.Fatalf("multi-frame decode: %v", e)
		}
		if p.Stats.Frames != 3 || p.Stats.Skippable != 1 {
			t.Fatalf("frame coverage: %+v", p.Stats)
		}
		n, e := repZSReplay(&out, p.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
		if e != nil || n != int64(len(raw)) || !bytes.Equal(out.Bytes(), raw) {
			t.Fatalf("multi-frame whole replay: %v", e)
		}
		for _, i := range []int{1, len(p.Checkpoints) / 2, len(p.Checkpoints) - 1} {
			mark := p.Checkpoints[i]
			out.Reset()
			rs, e := repZSReplayFrom(&out, p.Skeleton, &mark, bytes.NewReader(units.Bytes()[mark.UnitOff:]), bytes.NewReader(want), int64(len(raw)))
			if e != nil || rs.Out != int64(out.Len()) || !bytes.Equal(raw[mark.CompOff:], out.Bytes()) {
				t.Fatalf("multi-frame anchor=%+v: %v", mark, e)
			}
			t.Logf("MA40MULTI explicit=%t frame=%d offset=%d out=%d hash=%x", explicit, mark.Frame, mark.CompOff, rs.Out, sha256.Sum256(out.Bytes()))
		}
	}
}
