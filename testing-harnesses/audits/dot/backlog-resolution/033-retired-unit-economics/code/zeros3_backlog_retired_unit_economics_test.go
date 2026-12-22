//go:build backloglab && linux

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func backlogUnitBody(i, size int) []byte {
	r := rand.New(rand.NewPCG(uint64(i)+300, 57))
	b := make([]byte, size)
	for j := range b {
		b[j] = byte(r.Uint32())
	}
	return b
}
func TestBacklogRetiredUnitEconomics(t *testing.T) {
	for _, shape := range []struct{ n, size int }{{6000, 1024}, {4000, 4096}} {
		for _, arm := range []struct {
			mode string
			util int
		}{{"txn", 75}, {"txn", 90}, {"txn", 100}, {"split", 75}} {
			t.Run(fmt.Sprintf("%d-%d-%s-%d", shape.n, shape.size, arm.mode, arm.util), func(t *testing.T) {
				t.Setenv("ZEROS3_PUBLICATION", arm.mode)
				root := t.TempDir()
				s, e := OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				start := time.Now()
				for i := range shape.n {
					if _, e = backlogLabPut(s, "b", fmt.Sprintf("k/%08d", i), backlogUnitBody(i, shape.size), "application/octet-stream"); e != nil {
						t.Fatal(e)
					}
				}
				s.sealSegments()
				put := time.Since(start)
				units := s.txnUnitBytes.Load()
				if arm.mode == "txn" && units == 0 {
					t.Fatal("no native publication units")
				}
				if arm.mode == "split" && units != 0 {
					t.Fatal("split control emitted units")
				}
				rr, e := s.computeReachability(false)
				if e != nil || !rr.OK() {
					t.Fatalf("reach: %v", e)
				}
				us := s.packUsagesLive(rr.liveSet())
				var reclaim, records, packBytes, manifestRawUpper int64
				for _, u := range us {
					reclaim += u.Reclaimable
					records += int64(u.DeadRecords)
					packBytes += u.Size
					manifestRawUpper += u.LiveManifestLogicalBytes + int64(u.LiveManifestRecords)*u.recBytes()
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				before, _, e := backlogBudgetDisk(root)
				if e != nil {
					t.Fatal(e)
				}
				start = time.Now()
				if _, e = gcCollect(root, true); e != nil {
					t.Fatal(e)
				}
				r, e := repackStore(root, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: arm.util, Compress: true})
				if e != nil || !r.LiveSetOK {
					t.Fatalf("repack %v %+v", e, r)
				}
				elapsed := time.Since(start)
				after, _, e := backlogBudgetDisk(root)
				if e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				for i := range shape.n {
					_, b, e := backlogLabGet(s, "b", fmt.Sprintf("k/%08d", i))
					if e != nil || !bytes.Equal(b, backlogUnitBody(i, shape.size)) {
						t.Fatalf("read %d: %v", i, e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatalf("verify: %v", e)
				}
				t.Logf("mode=%s utilization=%d n=%d bytes=%d units-issued=%d pre-dead-records=%d pre-reclaimable=%d pre-pack-bytes=%d manifest-mirror-raw-record-bytes=%d allocated-before=%d after=%d selected=%d rewritten=%d written=%d deleted=%d reclaimed=%d put=%v maintenance=%v", arm.mode, arm.util, shape.n, shape.n*shape.size, units, records, reclaim, packBytes, manifestRawUpper, before, after, r.PacksSelected, r.PacksRewritten, r.BytesWritten, r.BytesDeleted, r.BytesReclaimed, put, elapsed)
			})
		}
	}
}
