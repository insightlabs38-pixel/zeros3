package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogScrubScratch1079Holdout(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1079_ROOT")
	text, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	compressed, e := os.Open("/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer compressed.Close()
	gz, e := io.ReadAll(io.LimitReader(compressed, 2<<20))
	if e != nil || len(gz) != 2<<20 {
		t.Fatal(e, len(gz))
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	for _, target := range []int64{128 << 10, 512 << 10} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			srcs := [][]byte{text, gz}
			want := map[string][]byte{}
			for i := 0; i < 96; i++ {
				j := i % 2
				b := srcs[j]
				n := 8192 + (i%7)*2048
				off := (i * 17391) % (len(b) - n)
				k := fmt.Sprintf("k/%03d", i)
				want[k] = b[off : off+n]
				if _, e = s.PutObject("b", k, want[k], "", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.Close()
			co := defaultCompactOptions()
			co.TargetBytes, co.MinBytes, co.Compress = target, 1, true
			if _, e = compactStore(dir, co); e != nil {
				t.Fatal(e)
			}
			f, e := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
			if e != nil {
				t.Fatal(e)
			}
			inv, e := listPackInventory(dir, f.StoreFormatVersion)
			if e != nil || len(inv) < 2 {
				t.Fatal(e, len(inv))
			}
			raw, other, multi := 0, 0, 0
			for _, p := range inv {
				_, entries, e := statPackFile(p.path)
				if e != nil {
					t.Fatal(e)
				}
				if len(entries) > 1 {
					multi++
				}
				for _, r := range entries {
					if r.codec == packCodecRaw {
						raw++
					} else {
						other++
					}
				}
			}
			if raw == 0 || other == 0 || multi == 0 {
				t.Fatal("mixed control absent", raw, other, multi)
			}
			variants := []func(string, int, int64, int, string) (packScrubReport, error){scrubSealedPacks1079Stock, scrubSealedPacks}
			var oracle packScrubReport
			for trial := 0; trial < 4; trial++ {
				for j := 0; j < 2; j++ {
					i := (trial + j) % 2
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					r, e := variants[i](dir, f.StoreFormatVersion, 0, 1, "")
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil || r.IssueCount != 0 {
						t.Fatal(e, r)
					}
					if trial == 0 && i == 0 {
						oracle = r
					} else if !reflect.DeepEqual(oracle, r) {
						t.Fatal("exact report", oracle, r)
					}
					t.Logf("scrubscratch1079_holdout target=%d packs=%d raw=%d other=%d multi=%d trial=%d arm=%d ns=%d alloc=%d", target, len(inv), raw, other, multi, trial, i, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for k, b := range want {
				_, r, e := s.GetObject("b", k)
				if e != nil || !bytes.Equal(r, b) {
					t.Fatal("body", k, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
		})
	}
}
