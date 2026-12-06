package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA145DeclaredSmallLayouts(t *testing.T) {
	for _, mode := range []string{"true-loose", "segmented"} {
		t.Run(mode, func(t *testing.T) {
			prev := smallObjectSegments
			smallObjectSegments = mode == "segmented"
			defer func() { smallObjectSegments = prev }()
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			var packed, loose int
			for i := 0; i < 48; i++ {
				data := bytes.Repeat([]byte{byte(i)}, 32<<10)
				binary.LittleEndian.PutUint64(data, uint64(i))
				_, e := s.PutObject("b", fmt.Sprint(i), data, "application/octet-stream", nil)
				mustOK(t, e)
				key := sha256.Sum256(data)
				if _, ok := s.packLookup(key); ok {
					packed++
				}
				if _, e := os.Stat(s.chunkPath(key)); e == nil {
					loose++
				} else if !os.IsNotExist(e) {
					t.Fatal(e)
				}
			}
			if mode == "true-loose" && (loose != 48 || packed != 0) || mode == "segmented" && (packed != 48 || loose != 0) {
				t.Fatalf("wrong %s layout: %d packed %d loose", mode, packed, loose)
			}
			for i := 0; i < 6; i++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				report, e := s.Verify(true)
				mustOK(t, e)
				t1 := time.Since(t0).Microseconds()
				runtime.ReadMemStats(&b)
				if !report.OK() || report.ChunksChecked != 48 {
					t.Fatal("report drift", report)
				}
				payload, e := json.Marshal(report)
				mustOK(t, e)
				fmt.Printf("LAYOUT145\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", mode, i, packed, loose, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, t1, sha256.Sum256(payload))
			}
		})
	}
}
