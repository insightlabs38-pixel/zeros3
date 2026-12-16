package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestMA4140SSTFrameGeometry(t *testing.T) {
	defer func() { ma4140Mode = 0 }()
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_MA4110_DIR"), "data", "rocksdb-zstd.sst"))
	mustOK(t, e)
	digest := sha256.Sum256(raw)
	if len(raw) != 6059 || hex.EncodeToString(digest[:]) != "e71480149b583b21cad8d043a20220337370672888e0142055f4c42c1b594cd7" {
		t.Fatal("fixture changed")
	}
	// Independently walked and decoded with libzstd at acquisition.
	frames := []struct{ off, n, plain, window int }{{2, 2789, 5243, 5243}, {2798, 1299, 3893, 3893}, {4104, 860, 2505, 2505}}
	modeled := 0
	for _, f := range frames {
		ma4140Mode = 0
		encoded := raw[f.off : f.off+f.n]
		var plain, units bytes.Buffer
		got, e := repZSParse(bytes.NewReader(encoded), &plain, &units, repZSOptions{repZSLimits: repZstdLimits()})
		mustOK(t, e)
		if plain.Len() != f.plain || len(got.Skeleton.Frames) != 1 {
			t.Fatal("frame differs")
		}
		hdr, e := repZSparseFrameHeader(got.Skeleton.Frames[0].Header, repZstdLimits())
		mustOK(t, e)
		if hdr.window != int64(f.window) {
			t.Fatal("advertised window differs")
		}
		for _, block := range got.Skeleton.Frames[0].Blocks {
			if block.Model {
				modeled++
			}
		}
		for _, arm := range []int{0, 1, 2, 4, 7} {
			ma4140Mode = arm
			var out bytes.Buffer
			var ring, head, hist int
			_, e := repZSReplayObserved(&out, got.Skeleton, bytes.NewReader(units.Bytes()), bytes.NewReader(plain.Bytes()),
				func(r *repZSreplayFrame, fi, bi int, start int64) error {
					if r.model != nil {
						ring = max(ring, cap(r.model.prev))
						head = max(head, cap(r.model.head))
					}
					hist = max(hist, cap(r.hist.buf))
					return nil
				})
			mustOK(t, e)
			if !bytes.Equal(out.Bytes(), encoded) {
				t.Fatal("first-party native replay changes frame", arm, f.off)
			}
			t.Logf("MA4140 geometry offset=%d decoded=%d arm=%d ring_bytes=%d head_bytes=%d history_bytes=%d",
				f.off, f.plain, arm, ring*4, head*4, hist)
		}
	}
	t.Logf("MA4140 SST modeled blocks=%d", modeled)
}
