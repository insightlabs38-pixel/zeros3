package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

// Test-only choice, both arms use native verified loose publication and
// native maintenance, with the original delete and byte limits unchanged.
var backlogLoose276Cap bool

func TestBacklogLoose276FileCap(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const count = 1024
	for _, capOn := range []bool{false, true} {
		t.Run(fmt.Sprint(capOn), func(t *testing.T) {
			backlogLoose276Cap = capOn
			defer func() { backlogLoose276Cap = false }()
			oldNow := maintNow
			defer func() { maintNow = oldNow }()
			now := time.Now().Add(72 * time.Hour)
			maintNow = func() time.Time { return now }
			dir, e := os.MkdirTemp(root, "loose276-")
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
			payload := func(i int) []byte { p := i * 7919 % (len(raw) - 1024); return raw[p : p+256+i%512] }
			for i := 0; i < count; i++ {
				body := payload(i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), sink: looseSink{s.newCASBatch()}})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			// All data are deliberately stored via the real loose sink, not forged files.
			opt := MaintOptions{GC: true, Repack: true, TargetBytes: 1 << 20, MaxSourcePacks: 1, MaxDeletes: 128, MaxLivePercent: 50, Wait: 2 * time.Second}
			var cumulativePacked, cumulativeDropped int
			var peak time.Duration
			for pass := 0; pass < 16; pass++ {
				stop := make(chan struct{})
				var wg sync.WaitGroup
				var lat []time.Duration
				var readErr error
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; ; i++ {
						select {
						case <-stop:
							return
						default:
						}
						k := i * 37 % count
						at := time.Now()
						done := s.beginOp()
						_, m, e := s.headServed("b", fmt.Sprint(k))
						var got []byte
						if e == nil {
							got, e = s.readServedRange(m, 0, int64(len(payload(k))))
						}
						done()
						if e != nil || !bytes.Equal(got, payload(k)) {
							readErr = fmt.Errorf("read %d: %v", k, e)
							return
						}
						lat = append(lat, time.Since(at))
						time.Sleep(time.Millisecond)
					}
				}()
				at := time.Now()
				rep, e := s.maintainOnline(context.Background(), opt)
				wall := time.Since(at)
				close(stop)
				wg.Wait()
				if e != nil || readErr != nil {
					t.Fatal(e, readErr)
				}
				if capOn && rep.LoosePacked > opt.MaxDeletes {
					t.Fatal("file cap exceeded")
				}
				cumulativePacked += rep.LoosePacked
				cumulativeDropped += rep.LooseDropped
				peak = max(peak, wall)
				var p95 time.Duration
				if len(lat) > 0 {
					slices.Sort(lat)
					p95 = lat[len(lat)*95/100]
				}
				t.Logf("cap=%t pass=%d packed=%d dropped=%d deferred=%d wall=%s read_samples=%d read_p95=%s written=%d", capOn, pass, rep.LoosePacked, rep.LooseDropped, rep.LooseDeferred, wall, len(lat), p95, rep.BytesWritten)
				if rep.LooseDeferred == 0 && rep.LoosePacked == 0 && rep.LooseDropped == 0 {
					break
				}
			}
			if cumulativePacked < 128 || cumulativePacked != cumulativeDropped {
				t.Fatalf("packing not converged: %d/%d", cumulativePacked, cumulativeDropped)
			}
			for i := 0; i < count; i++ {
				done := s.beginOp()
				_, m, e := s.headServed("b", fmt.Sprint(i))
				if e != nil {
					done()
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(payload(i))))
				done()
				if e != nil || !bytes.Equal(got, payload(i)) {
					t.Fatal("final body", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			t.Logf("cap=%t total packed=%d dropped=%d maxpass=%s", capOn, cumulativePacked, cumulativeDropped, peak)
		})
	}
}
