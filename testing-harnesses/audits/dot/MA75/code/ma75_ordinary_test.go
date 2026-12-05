package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
)

func TestMA75ActualFloatModelWindows(t *testing.T) {
	const body = 2 * 1024 * 1024
	input := m75Make(body+112, 30918, false)
	for i := 60; i+4 <= 60+body; i += 4 {
		b := binary.LittleEndian.Uint32(input[i:])
		if b&0x7f800000 == 0x7f800000 {
			b ^= 0x00800000
		}
		binary.LittleEndian.PutUint32(input[i:], b)
	}
	layout := &ncNumcoreLayout{Size: int64(len(input)), T: []ncNumcoreTensor{{Name: "model.weight", DT: ncNumcoreDF32, Off: 60, Len: body, Cols: 512}}}
	ctx := context.Background()
	var enc bytes.Buffer
	stats, e := ncNumcoreEncode(ctx, &enc, bytes.NewReader(input), layout, nil, nil, nil, ncNumcoreEncOpts{Workers: 2, NoNarrow: true})
	m75Okay(t, e)
	o, e := ncNumcoreOpenObject(bytes.NewReader(enc.Bytes()), int64(enc.Len()))
	m75Okay(t, e)
	var got bytes.Buffer
	ds, e := o.DecodeTo(ctx, &got, nil, ncNumcoreDecOpts{Workers: 4})
	m75Okay(t, e)
	if !bytes.Equal(got.Bytes(), input) || ds.Windows != stats.Windows {
		t.Fatal("ordinary model output")
	}
	for _, v := range [][2]int64{{0, 61}, {60, 256 << 10}, {(256 << 10) + 53, 137}, {int64(len(input)) - 511, 511}} {
		p, _, e := o.ReadRange(ctx, v[0], v[1], nil, ncNumcoreDecOpts{Workers: 3})
		m75Okay(t, e)
		if !bytes.Equal(p, input[v[0]:v[0]+v[1]]) {
			t.Fatalf("different range %v", v)
		}
	}
	m75Log(t, map[string]any{"window_count": stats.Windows, "record_B": enc.Len(), "record_sha": fmt.Sprintf("%x", sha256.Sum256(enc.Bytes())), "file_sha": fmt.Sprintf("%x", sha256.Sum256(input))})
}

func BenchmarkMA75OrdinaryWindows(b *testing.B) {
	for _, width := range []int{32 << 10, 256 << 10} {
		for _, workers := range []int{1, 4} {
			b.Run(fmt.Sprintf("%d/w%d", width, workers), func(b *testing.B) {
				_, raw, o := m75Wire(b, 64, width, 1)
				opt := ncNumcoreDecOpts{Workers: workers, CacheBytes: 12 << 20}
				b.SetBytes(int64(len(raw)))
				b.ReportAllocs()
				for b.Loop() {
					_, e := o.DecodeTo(context.Background(), io.Discard, nil, opt)
					m75Okay(b, e)
				}
			})
		}
	}
}
