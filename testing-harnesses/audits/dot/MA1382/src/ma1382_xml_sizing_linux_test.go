package main

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"
)

type ma1382Sink struct {
	h         hash.Hash
	header    http.Header
	status, n int
}

func (w *ma1382Sink) Header() http.Header         { return w.header }
func (w *ma1382Sink) WriteHeader(status int)      { w.status = status }
func (w *ma1382Sink) Write(b []byte) (int, error) { w.n += len(b); return w.h.Write(b) }

func TestMA1382Sizing(t *testing.T) {
	g1CDCSpecific(t, "layout")
	creds := Credentials{AccessKeyID: "AKIAMA1382LOCAL001", SecretAccessKey: "MA1382LocalFixtureOnly000000000000"}
	for _, shape := range []string{"ascii-short", "ascii-long", "unicode-heavy", "isolated-tail", "skewed-holdout", "safe-skewed", "one-heavy", "unicode-xml"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			q := "list-type=2&max-keys=1000"
			if shape != "unicode-xml" {
				q += "&encoding-type=url"
			}
			for i := range 1100 {
				k := fmt.Sprintf("tree/k-%06d", i)
				switch shape {
				case "ascii-long":
					k += strings.Repeat("Abz-0._~", 28)
				case "unicode-heavy", "unicode-xml":
					k += strings.Repeat(" a+%&日本 ", 16)
				case "skewed-holdout":
					if i%23 == 11 {
						k += strings.Repeat(" ø?+中文 ", 67)
					}
				case "safe-skewed":
					if i%17 == 16 {
						k += strings.Repeat("AZ1_abc-~", 55)
					}
				case "one-heavy":
					if i == 713 {
						k += strings.Repeat(" ?...中文 ", 78)
					}
				case "isolated-tail":
					if i%17 == 16 {
						k += strings.Repeat(" a+%&日本 ", 40)
					}
				}
				_, e = s.PutObject("b", k, df72Text(1900+i, 1024), "text/plain", nil)
				mustOK(t, e)
				_, _, e = s.HeadObject("b", k)
				mustOK(t, e)
			}
			s.sealSegments()
			srv := NewServer(s, creds, "us-east-1")
			defer ma1382XMLSizing.Store(0)
			p, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			t.Logf("MA1382 shape=%s gate=%t tail=%t", shape, ma1382ShouldMeasureKeyLengths(p), ma1382ShouldMeasureLongTail(p))
			newSink := func() *ma1382Sink { return &ma1382Sink{sha256.New(), make(http.Header), 0, 0} }
			old := newSink()
			srv.handleListObjectsV2(old, "b", q)
			if old.status != 200 {
				t.Fatal(old.status)
			}
			var expect [32]byte
			copy(expect[:], old.h.Sum(nil))
			for pair := range 7 {
				for slot := range 4 {
					mode := (pair + slot) % 4
					ma1382XMLSizing.Store(int32(mode))
					w := newSink()
					const repeats = 24
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for range repeats {
						w.h.Reset()
						w.n, w.status = 0, 0
						srv.handleListObjectsV2(w, "b", q)
						var got [32]byte
						w.h.Sum(got[:0])
						if w.status != 200 || w.n != old.n || got != expect {
							t.Fatal("response divergence", w.status, w.n)
						}
					}
					dt := time.Since(t0)
					runtime.ReadMemStats(&b)
					t.Logf("MA1382 lane=%s mode=%d pair=%d wall=%d alloc=%d bytes=%d", shape, mode, pair, dt.Nanoseconds()/repeats, (b.TotalAlloc-a.TotalAlloc)/repeats, w.n)
				}
			}
		})
	}
}
