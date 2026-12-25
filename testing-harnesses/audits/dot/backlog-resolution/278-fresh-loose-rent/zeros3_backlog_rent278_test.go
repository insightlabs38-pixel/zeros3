package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBacklogRent278FreshCohorts(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, scale := range []float64{1, 0.25, 4} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			oldNow, oldRent := maintNow, segRotateRentHours
			defer func() { maintNow, segRotateRentHours = oldNow, oldRent }()
			segRotateRentHours = scale
			// Simulated logical time only; actual source bytes, files, publication,
			// allocation, native maintenance and all verification are real.
			base := time.Now().Add(-48 * time.Hour)
			now := base
			maintNow = func() time.Time { return now }
			dir, e := os.MkdirTemp(root, "rent278-")
			if e != nil {
				t.Fatal(e)
			}
			defer os.RemoveAll(dir)
			s, e := openStoreWith(dir, true, true, true)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const cohorts = 8
			const per = 64
			total := 0
			known := map[[32]byte]bool{}
			payload := func(i int) []byte { p := i * 7919 % (len(raw) - 1024); return raw[p : p+256+i%512] }
			opt := MaintOptions{GC: true, Repack: true, TargetBytes: 1 << 20, MaxSourcePacks: 1, MaxLivePercent: 50, Wait: 2 * time.Second}
			var byteHours float64
			var lastLoose int64
			lastMinute := 0
			var written int64
			var packs int
			minutes := []int{0, 15, 30, 45, 60, 75, 90, 105, 120, 180, 240, 360, 480, 720, 1440, 2880}
			for _, minute := range minutes {
				byteHours += float64(lastLoose) * float64(minute-lastMinute) / 60
				lastMinute = minute
				now = base.Add(time.Duration(minute) * time.Minute)
				if minute < cohorts*15 {
					for j := 0; j < per; j++ {
						i := total
						body := payload(i)
						sum := sha256.Sum256(body)
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), sink: looseSink{s.newCASBatch()}})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
						if !known[sum] {
							path := s.chunkPath(sum)
							if e = os.Chtimes(path, now, now); e != nil {
								t.Fatal("valid loose cohort timestamp", i, e)
							}
							known[sum] = true
						}
						total++
					}
				}
				rep, e := s.maintainOnline(context.Background(), opt)
				if e != nil {
					t.Fatal(e)
				}
				written += rep.BytesWritten
				packs += rep.PacksWritten
				lastLoose = 0
				looseCount := 0
				for h := range known {
					fi, e := os.Stat(s.chunkPath(h))
					if os.IsNotExist(e) {
						continue
					}
					if e != nil {
						t.Fatal(e)
					}
					if st, ok := fi.Sys().(*syscall.Stat_t); ok {
						lastLoose += st.Blocks * 512
					} else {
						t.Fatal("physical allocation unavailable")
					}
					looseCount++
				}
				t.Logf("scale=%.2f minute=%d keys=%d loose_count=%d loose_alloc=%d packed=%d dropped=%d packs=%d written=%d", scale, minute, total, looseCount, lastLoose, rep.LoosePacked, rep.LooseDropped, packs, written)
			}
			for i := 0; i < total; i++ {
				done := s.beginOp()
				_, m, e := s.headServed("b", fmt.Sprint(i))
				if e != nil {
					done()
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(payload(i))))
				done()
				if e != nil || !bytes.Equal(got, payload(i)) {
					t.Fatal("exact native body", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			t.Logf("scale=%.2f total=%d unique=%d simulated_loose_byte_hours=%.0f final_loose=%d written=%d packs=%d", scale, total, len(known), byteHours, lastLoose, written, packs)
		})
	}
}
