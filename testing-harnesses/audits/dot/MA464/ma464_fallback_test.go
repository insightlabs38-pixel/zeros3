package main

import "testing"

func TestMA464FallbackKeepsReplay(t *testing.T) {
	// One raw literal, one sequence, three RLE sequence tables, and end bit.
	// The sequence emits three further copies of x at the initial repeat offset.
	payload := []byte{8, 'x', 1, 0x54, 1, 0, 0, 1}
	frame := repZSFrameRec{Blocks: []repZSBlockRec{
		{Type: repZSBlockFallback, CompLen: uint32(len(payload)), DecLen: 4},
		{Type: repZSBlockRaw, DecLen: 4},
	}}
	z := zsSeek{
		s:        &repZSSkeleton{Frames: []repZSFrameRec{frame}},
		hdrs:     []*repZSframeHdr{{window: 1024}},
		units:    []zsUnit{{inline: payload, size: int64(len(payload))}},
		segs:     []zsSeg{{frame: 0, block: -1}, {frame: 0, block: 0, unit: 0}, {frame: 0, block: 1, unit: 1}},
		first:    []int{0},
		fallback: []bool{true},
	}
	st, e := z.state(nil, z.segs[2])
	if e != nil {
		t.Fatal(e)
	}
	want := []uint8{1, 0, 0}
	for i, f := range st.fse {
		if f == nil || f.kind != 1 || len(f.dec) != 1 || f.dec[0].sym != want[i] {
			t.Fatalf("fallback table %d = %+v", i, f)
		}
	}
}
