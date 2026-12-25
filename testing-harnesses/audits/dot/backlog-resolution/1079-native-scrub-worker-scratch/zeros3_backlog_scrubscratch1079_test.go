package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogScrubScratch1079(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1079_ROOT")
	source, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	for _, compress := range []bool{false, true} {
		t.Run(fmt.Sprint(compress), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := map[string][]byte{}
			seen := map[[32]byte]bool{}
			off := 0
			for len(want) < 128 {
				n := 4096 + (len(want)%5)*2048
				p := source[off : off+n]
				off += n
				id := sha256.Sum256(p)
				if seen[id] {
					continue
				}
				seen[id] = true
				k := fmt.Sprintf("key/%04d", len(want))
				if _, e = s.PutObject("b", k, p, "", nil); e != nil {
					t.Fatal(e)
				}
				want[k] = p
			}
			s.Close()
			co := defaultCompactOptions()
			co.TargetBytes, co.MinBytes, co.Compress = 1024, 1, compress
			if _, e = compactStore(dir, co); e != nil {
				t.Fatal(e)
			}
			format, e := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
			if e != nil {
				t.Fatal(e)
			}
			inv, e := listPackInventory(dir, format.StoreFormatVersion)
			if e != nil || len(inv) < 100 {
				t.Fatal("actual packs", len(inv), e)
			}
			var raw, other int
			for _, p := range inv {
				_, entries, e := statPackFile(p.path)
				if e != nil {
					t.Fatal(e)
				}
				for _, r := range entries {
					if r.codec == packCodecRaw {
						raw++
					} else {
						other++
					}
				}
			}
			full, e := scrubSealedPacks1079Stock(dir, format.StoreFormatVersion, 0, 1, "")
			if e != nil || full.IssueCount != 0 {
				t.Fatal("stock", full, e)
			}
			if compress && other == 0 {
				t.Fatal("compressed control not exercised")
			}
			variant := []func(string, int, int64, int, string) (packScrubReport, error){scrubSealedPacks1079Stock, scrubSealedPacks}
			for _, workers := range []int{1, 4} {
				for _, budget := range []int64{0, full.AssignedBytes / 3} {
					var prior packScrubReport
					for i, f := range variant {
						rr, e := f(dir, format.StoreFormatVersion, budget, workers, "")
						if e != nil || rr.IssueCount != 0 {
							t.Fatal(e, rr)
						}
						if i == 0 {
							prior = rr
						} else if !reflect.DeepEqual(rr, prior) {
							t.Fatal("report mismatch", rr, prior)
						}
					}
					if prior.Last != "" && prior.Next != "" {
						a, e := variant[0](dir, format.StoreFormatVersion, budget, workers, prior.Last)
						if e != nil {
							t.Fatal(e)
						}
						b, e := variant[1](dir, format.StoreFormatVersion, budget, workers, prior.Last)
						if e != nil || !reflect.DeepEqual(a, b) {
							t.Fatal("cursor mismatch", e, a, b)
						}
					}
				}
				for trial := 0; trial < 3; trial++ {
					for j := 0; j < 2; j++ {
						i := (j + trial) % 2
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						rr, e := variant[i](dir, format.StoreFormatVersion, 0, workers, "")
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						if e != nil || !reflect.DeepEqual(rr, full) {
							t.Fatal("complete report", e, rr)
						}
						t.Logf("scrubscratch1079 compress=%t packs=%d raw=%d other=%d workers=%d trial=%d arm=%d ns=%d alloc=%d mallocs=%d", compress, len(inv), raw, other, workers, trial, i, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for k, b := range want {
				_, data, e := s.GetObject("b", k)
				if e != nil || !bytes.Equal(data, b) {
					t.Fatal("native body", k, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
		})
	}
}
