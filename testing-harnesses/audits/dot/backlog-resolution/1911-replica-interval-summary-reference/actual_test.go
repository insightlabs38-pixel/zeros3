package main

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestActualHistorySummary1911(t *testing.T) {
	log, e := os.ReadFile("/tmp/zs-resume/studies/1905/out/panel.txt")
	if e != nil {
		t.Fatal(e)
	}
	var row string
	for _, l := range strings.Split(string(log), "\n") {
		if i := strings.Index(l, "ACTUAL_HISTORY_1905="); i >= 0 {
			row = l[i+len("ACTUAL_HISTORY_1905="):]
			break
		}
	}
	var native CaptureHistory
	if e = json.Unmarshal([]byte(row), &native); e != nil || len(native.Generations) != 256 {
		t.Fatal("actual native receipt", e, len(native.Generations))
	}
	t.Logf("actual history receipt SHA256=%x rows=%d", sha256.Sum256([]byte(row)), len(native.Generations))
	for mode := 0; mode < 7; mode++ {
		src, dst := native, native
		src.Generations = slices.Clone(native.Generations)
		dst.Generations = slices.Clone(native.Generations)
		switch mode {
		case 1:
			dst.Generations = dst.Generations[:224]
		case 2:
			src.Generations = src.Generations[:224]
		case 3:
			src.Generations = src.Generations[32:]
		case 4:
			var keep []CaptureGeneration
			for i, g := range src.Generations {
				if i%17 != 0 {
					keep = append(keep, g)
				}
			}
			src.Generations = keep
		case 5:
			dst.Generations[100].Commitment = "explicit changed-commitment control"
		case 6:
			dst.Generations = nil
		}
		a0, _ := json.Marshal(&src)
		b0, _ := json.Marshal(&dst)
		want := compareReplica(&src, &dst)
		for _, width := range []uint64{16, 64, 256, 1024} {
			a, am, ab := summarize1911(&src, width)
			b, bm, bb := summarize1911(&dst, width)
			got, cb, count := comparePages1911(&src, &dst, a, b, am, bm)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("actual native history view differs", mode, width)
			}
			t.Logf("native rows=256 mode=%d width=%d originalJSON=%d summaryJSON=%d changedJSON=%d changedBlocks=%d exactState=%s", mode, width, len(a0)+len(b0), ab+bb, cb, count, got.State)
		}
	}
}
