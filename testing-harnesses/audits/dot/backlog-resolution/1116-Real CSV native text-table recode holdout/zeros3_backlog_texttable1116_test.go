package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogTextTable1116(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1116_ROOT")
	old := packTables
	defer func() { packTables = old }()
	files := []string{"texttable1116-study/corpus/seattle-weather.csv", "texttable1116-study/corpus/airports.csv", "texttable1116-study/corpus/gdp.csv", "texttable1116-study/corpus/population.csv", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}
	for _, name := range files {
		body, e := os.ReadFile(filepath.Join(w, name))
		if e != nil {
			t.Fatal(e)
		}
		if len(body) > 1<<20 {
			body = body[:1<<20]
		}
		for trial := 0; trial < 3; trial++ {
			for j := 0; j < 2; j++ {
				mode := (trial + j) % 2
				t.Run(fmt.Sprintf("%s/%d/%d", filepath.Base(name), trial, mode), func(t *testing.T) {
					packTables = mode == 1
					tbMade.mu.Lock()
					tbMade.m = nil
					tbMade.order = nil
					tbMade.bytes = 0
					tbMade.mu.Unlock()
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					if _, e = s.PutObject("b", "body", body, "", nil); e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					rep, e := repackStore(dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, RawMinBenefit: .01})
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					var physical, stored, logical int64
					codecs := map[byte]int{}
					for _, p := range s.packSnap().packs {
						fi, e := os.Stat(p.path)
						if e != nil {
							t.Fatal(e)
						}
						physical += fi.Size()
						_, entries, e := loadPackFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						for _, r := range entries {
							codecs[r.codec]++
							stored += int64(r.stored)
							logical += int64(r.logical)
						}
					}
					var cold, warm int64
					for i := 0; i < 5; i++ {
						at = time.Now()
						_, got, e := s.GetObject("b", "body")
						if e != nil || !bytes.Equal(got, body) || sha256.Sum256(got) != sha256.Sum256(body) {
							t.Fatal("whole", e)
						}
						if i == 0 {
							cold = time.Since(at).Nanoseconds()
						} else {
							warm += time.Since(at).Nanoseconds()
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("deep", e, v)
					}
					t.Logf("texttable1116 file=%s trial=%d mode=%d logical_source=%d pack_physical=%d pack_stored=%d pack_logical=%d codec_counts=%v recode_ns=%d recode_alloc=%d first_read_ns=%d repeat_read_mean_ns=%d rewritten=%d table_selected=%d", filepath.Base(name), trial, mode, len(body), physical, stored, logical, codecs, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, cold, warm/4, rep.PacksRewritten, rep.TableSelected)
				})
			}
		}
	}
}
