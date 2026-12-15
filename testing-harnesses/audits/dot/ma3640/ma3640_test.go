package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3640Exact(t *testing.T) {
	at := time.Unix(1760000000, 123456801).UTC()
	v := &historyVersionEntry{versionID: "quoted\"\\<>\xC1\u2028", etag: "legacy\n\t\x00", contentType: "ú; x=<a&b>", size: -1, archivedAt: at.In(time.FixedZone("east", 5*3600)), reason: historyReasonDeleted}
	cur := &objectEntry{manifestUUID: "current\u2029", etag: "etag", size: 1, contentType: ""}
	for _, h := range [][]*historyVersionEntry{nil, {v}, {v, v}} {
		for _, c := range []*objectEntry{nil, cur} {
			var a, b bytes.Buffer
			mustOK(t, ma3604WriteVersions(&a, h, c, true, false))
			mustOK(t, ma3640DirectVersionJSON(&b, h, c))
			if !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatalf("direct bytes differ: %s vs %s", a.Bytes(), b.Bytes())
			}
		}
	}
	t.Log("MA3640 exact: Unicode, bad UTF-8, controls, escaped HTML, deletion and nil")
}
func TestMA3640Pricing(t *testing.T) {
	for _, n := range []int{128, 8192, 65536} {
		for _, esc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%v", n, esc), func(t *testing.T) {
				h := make([]*historyVersionEntry, n)
				for i := range h {
					media := "text/plain"
					if esc {
						media = "démo<&\t" + fmt.Sprint(i)
					}
					h[i] = &historyVersionEntry{versionID: fmt.Sprintf("%036x", i), etag: fmt.Sprintf("%032x", i*37), size: int64(i) * 19, contentType: media, archivedAt: time.Unix(1760000000+int64(i), int64(i)*8031).UTC()}
					if i%7 == 0 {
						h[i].reason = historyReasonDeleted
					}
				}
				expected := sha256.New()
				mustOK(t, ma3604WriteVersions(expected, h, nil, true, false))
				rounds := 5
				if os.Getenv("MA3640_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					seq := []int{0, 1, 2, 3}
					if r%2 == 1 {
						seq = []int{3, 2, 1, 0}
					}
					for _, mode := range seq {
						runtime.GC()
						sink := sha256.New()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						var e error
						if mode == 2 {
							e = ma3640DirectVersionJSON(sink, h, nil)
						} else {
							e = ma3604WriteVersions(sink, h, nil, true, mode != 0)
						}
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						if !bytes.Equal(sink.Sum(nil), expected.Sum(nil)) {
							t.Fatal("exact JSON output differs")
						}
						t.Logf("MA3640 price n=%d escaping=%v r=%d mode=%d ns=%d alloc=%d", n, esc, r, mode, ns, b.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
	t.Log("MA3640 exact: bounded and direct JSON checksums match the original full array")
}
