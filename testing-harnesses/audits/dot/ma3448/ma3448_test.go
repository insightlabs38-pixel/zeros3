package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3448LostJournalReservePrice(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	defer ma3448ChainReserve.Store(false)
	old := segTargetBytes
	segTargetBytes = 64 << 20
	defer func() { segTargetBytes = old }()
	rows, rounds := []int{128, 4096}, 3
	if os.Getenv("MA3448_RACE") == "1" {
		rows, rounds = []int{128, 1024}, 1
	}
	for _, n := range rows {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			body := func(i int) string { return fmt.Sprintf("native journal unit payload %05d", i) }
			for i := 0; i < n; i++ {
				_, e := s.PutObject("b", fmt.Sprintf("k/%05d", i), []byte(body(i)), "text/plain", nil)
				mustOK(t, e)
			}
			format := s.formatSnapshot()
			want := nsDump(t, s)
			mustOK(t, s.Close())
			units, e := txnUnitsOf(root, format, false, nil)
			mustOK(t, e)
			if len(units) != n {
				t.Fatalf("native roster %d != %d", len(units), n)
			}
			off := units[0].off
			for j := 1; j < len(units); j++ {
				if units[j].off != units[j-1].end() {
					t.Fatal("not a contiguous actual suffix")
				}
			}
			span := units[len(units)-1].end() - off
			if (n == 128) != (span < 64<<10) {
				t.Fatalf("threshold control incorrect: %d", span)
			}
			original := df56Read(t, filepath.Join(root, "journal", "visibility.log"))
			for r := 0; r < rounds; r++ {
				for _, arm := range []int{r % 2, 1 - r%2} {
					t.Run(fmt.Sprintf("round=%d/mode=%d", r, arm), func(t *testing.T) {
						d := df56Image(t, root, off)
						p := filepath.Join(d, "journal", "visibility.log")
						ma3448ChainReserve.Store(arm != 0)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						o, e := OpenStore(d)
						mustOK(t, e)
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						defer o.Close()
						if o.txnRedone != n || nsDump(t, o) != want || !bytes.Equal(df56Read(t, p), original) {
							t.Fatal("lost journal repair changed bytes, state or redo count")
						}
						creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
						const region = "us-east-1"
						ts := httptest.NewServer(NewServer(o, creds, region))
						defer ts.Close()
						for i := 0; i < n; i += n / 16 {
							got := getSyncObjectBytes(t, ts, creds, region, "b", fmt.Sprintf("k/%05d", i))
							if string(got) != body(i) {
								t.Fatal("signed response after repair differs")
							}
						}
						t.Logf("MA3448 sample units=%d span=%d round=%d mode=%d ns=%d bytes=%d allocs=%d", n, span, r, arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					})
				}
			}
		})
	}
	t.Log("MA3448 exact: native small and large lost suffixes restored identical journals and signed objects")
}
