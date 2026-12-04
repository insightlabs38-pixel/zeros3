package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA23FixedRelayProfile(t *testing.T) {
	src, dst := ma23Peer(t, "profile-src"), ma23Peer(t, "profile-dst")
	d, _ := ma23Payload(t, src, 64, 4096)
	pol := bulkPolicy{maxRecords: 32, targetBytes: 64 << 10}
	ma23ResetFrames()
	defer ma23ResetFrames()
	relay := func() {
		if e := relayBulkChunks(context.Background(), 4, src.cfg, dst.cfg, pol, d, "local fixed profile"); e != nil {
			t.Fatal(e)
		}
	}
	for range 3 {
		relay()
	}
	runtime.GC()
	var x, y runtime.MemStats
	runtime.ReadMemStats(&x)
	var times [36]int64
	for i := range times {
		begin := time.Now()
		relay()
		times[i] = time.Since(begin).Nanoseconds()
	}
	runtime.ReadMemStats(&y)
	slices.Sort(times[:])
	idle, _ := ma23FreeBytes()
	fmt.Printf("PROFILE,%d,%d,%d,%d,%d,%d,%d\n", times[17], times[34], y.NumGC-x.NumGC, y.PauseTotalNs-x.PauseTotalNs, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, idle)
}

// This uses the actual on-disk reread and signed v1 upload with a known sparse
// set. Its input arrives through the ordinary local plan, not cached bytes.
func BenchmarkMA23SparseUpload(b *testing.B) {
	for _, rows := range []int{256, 4096} {
		b.Run(fmt.Sprint(rows), func(b *testing.B) {
			d := ma23Peer(b, "sparse-dst")
			file := filepath.Join(b.TempDir(), "sample")
			var data bytes.Buffer
			work := make([]syncLocalChunk, rows)
			want := map[string]bool{}
			for i := range work {
				p := bytes.Repeat([]byte{byte(i), byte(i >> 8), 42, 64}, 256)
				sum := sha256.Sum256(p)
				h := hex.EncodeToString(sum[:])
				work[i] = syncLocalChunk{SHA256: h, Length: int64(len(p)), Offset: int64(data.Len())}
				data.Write(p)
				if i%64 == 0 {
					want[h] = true
				}
			}
			if e := os.WriteFile(file, data.Bytes(), 0600); e != nil {
				b.Fatal(e)
			}
			d.cfg.LocalPath = file
			plan := buildSyncPlan(work, int64(data.Len()))
			b.ReportAllocs()
			for b.Loop() {
				bytes, e := uploadMissingSyncChunks(d.cfg, plan, want)
				if e != nil || bytes != int64(len(want)*1024) {
					b.Fatal(bytes, e)
				}
			}
		})
	}
}
