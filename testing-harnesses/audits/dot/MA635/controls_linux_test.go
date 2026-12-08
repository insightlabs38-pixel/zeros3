package main

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA635Controls(t *testing.T) {
	if os.Getenv("MA635_BENCH") != "1" {
		t.Skip("explicit paired controls")
	}
	useProductionLayout(t)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("bench"))
	body := genRandomBytes(636, 512<<10)
	entry := mustPutObject(t, s, "bench", "payload", body, "application/octet-stream", nil)
	s.sealSegments()
	sm, err := s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
	mustOK(t, err)
	if sm.chunkCount() < 2 {
		t.Fatal("needs at least two chunks")
	}
	at := sm.length(0)
	tests := []struct {
		name    string
		rg      byteRange
		n       int
		disable bool
	}{
		{"cache-disabled-final", byteRange{71, 262}, 2000, true},
		{"warm-cross-chunk", byteRange{at - 97, at + 94}, 25000, false},
		{"warm-complete-chunk", byteRange{0, at - 1}, 12000, false},
	}
	if os.Getenv("MA635_REVERSE") == "1" {
		slices.Reverse(tests)
	}
	for _, caseN := range tests {
		run := func() {
			r := s.newServedReader(sm, caseN.rg)
			if caseN.disable {
				r.cc, r.admit = nil, false
			}
			cursor := caseN.rg.start
			for {
				got, e := r.next()
				if e == io.EOF {
					break
				}
				mustOK(t, e)
				next := cursor + int64(len(got))
				if next > caseN.rg.end+1 || !bytes.Equal(got, body[cursor:next]) {
					t.Fatalf("control bytes differ: %s", caseN.name)
				}
				cursor = next
			}
			if cursor != caseN.rg.end+1 {
				t.Fatal("control range truncated")
			}
		}
		for range 16 {
			run()
		}
		var ns, bs, os []int64
		for range 5 {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			for range caseN.n {
				run()
			}
			ns = append(ns, time.Since(start).Nanoseconds()/int64(caseN.n))
			runtime.ReadMemStats(&b)
			bs = append(bs, int64(b.TotalAlloc-a.TotalAlloc)/int64(caseN.n))
			os = append(os, int64(b.Mallocs-a.Mallocs)/int64(caseN.n))
		}
		slices.Sort(ns)
		slices.Sort(bs)
		slices.Sort(os)
		t.Logf("MA635 control=%s n=%d ns=%v bytes=%v objects=%v", caseN.name, caseN.n, ns, bs, os)
	}
}
