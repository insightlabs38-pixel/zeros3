package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// Healthy fixture reference only: existing ordered serial mutation and journal
// format, multiple existing abort frames per durability call. Cancellation
// checks at batch boundaries are not equivalent to per-item stock checks.
func expiryBatch1162(s *Store, ctx context.Context, group []*multipartUpload) (int, error) {
	if e := ctx.Err(); e != nil {
		return 0, e
	}
	n := 0
	e := s.submitSerialMutation(func() error {
		if e := ctx.Err(); e != nil {
			return e
		}
		s.commitMu.Lock()
		defer s.commitMu.Unlock()
		s.mu.Lock()
		defer s.mu.Unlock()
		var rows []journalFrameIn
		var ids []string
		for _, u := range group {
			if _, e := s.lookupUploadLocked(u.bucket, u.key, u.uploadID); errors.Is(e, errNoSuchUpload) {
				continue
			} else if e != nil {
				return e
			}
			payload, e := json.Marshal(journalAbortMultipartPayload{UploadID: u.uploadID})
			if e != nil {
				return e
			}
			rows = append(rows, journalFrameIn{recType: recordTypeAbortMultipartUpload, payload: payload})
			ids = append(ids, u.uploadID)
		}
		if len(rows) == 0 {
			return nil
		}
		s.mu.Unlock()
		_, e := func() (uint64, error) { defer s.mu.Lock(); return s.journal.appendFrames(rows) }()
		if e != nil {
			return e
		}
		for _, id := range ids {
			delete(s.uploads, id)
			s.nsMetadataDebtApplied()
		}
		n = len(ids)
		return nil
	})
	return n, e
}
func expiryCPU1162() int64 {
	var x syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
	return x.Utime.Nano() + x.Stime.Nano()
}
func TestBacklogExpiryBatch1162(t *testing.T) {
	for _, form := range []string{"", "j2"} {
		t.Setenv("ZEROS3_JOURNAL_FORMAT", form)
		for _, count := range []int{1, 16, 128} {
			for rot := range 3 {
				for j := range 2 {
					cap := 1
					if (rot+j)%2 == 1 {
						cap = 16
					}
					t.Run(fmt.Sprintf("format=%s/n=%d/rot=%d/cap=%d", form, count, rot, cap), func(t *testing.T) {
						dir := t.TempDir()
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer func() {
							if s != nil {
								s.Close()
							}
						}()
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						if e = s.CreateBucket("control"); e != nil {
							t.Fatal(e)
						}
						for j := range count {
							_, e = s.CreateMultipartUpload("b", fmt.Sprintf("expire/%04d", j), "", nil)
							if e != nil {
								t.Fatal(e)
							}
						}
						// An unrelated bucket, unrelated prefix, and one live part on a retained upload.
						keep, e := s.CreateMultipartUpload("b", "keep/part", "", nil)
						if e != nil {
							t.Fatal(e)
						}
						keep2, e := s.CreateMultipartUpload("control", "expire/foreign", "", nil)
						if e != nil {
							t.Fatal(e)
						}
						body := bytes.Repeat([]byte("owned fixture data"), 1024)
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
						if e == nil {
							_, e = s.commitPart("b", "keep/part", keep, 1, ing)
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
						selected := s.eligibleMultipartExpiry(&multipartExpiryRule{Bucket: "b", Prefix: "expire/", Days: 1}, time.Now().AddDate(0, 0, 3), maxMultipartExpiryPerPass)
						if len(selected) != count {
							t.Fatal("exact eligible", len(selected), count)
						}
						// Select first; complete an ordinary abort before the measured pass to
						// model an exact already-absent identity, not a fabricated state.
						u := selected[0]
						if e = s.AbortMultipartUpload(u.bucket, u.key, u.uploadID); e != nil {
							t.Fatal(e)
						}
						ctx, cancel := context.WithCancel(t.Context())
						cancel()
						if n, e := expiryBatch1162(s, ctx, selected); n != 0 || !errors.Is(e, context.Canceled) {
							t.Fatal("pre-canceled", n, e)
						}
						var syncs atomic.Int64
						prior := testHook
						defer func() { testHook = prior }()
						testHook = func(point string) {
							if point == hookAfterJournalSync {
								syncs.Add(1)
							}
							if prior != nil {
								prior(point)
							}
						}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), expiryCPU1162()
						n := 0
						if cap == 1 {
							for _, u := range selected {
								e := s.AbortMultipartUpload(u.bucket, u.key, u.uploadID)
								if errors.Is(e, errNoSuchUpload) {
									continue
								}
								if e != nil {
									t.Fatal(e)
								}
								n++
							}
						} else {
							for i := 0; i < len(selected); i += cap {
								m, e := expiryBatch1162(s, t.Context(), selected[i:min(i+cap, len(selected))])
								if e != nil {
									t.Fatal(e)
								}
								n += m
							}
						}
						elapsed, used := time.Since(at), expiryCPU1162()-cpu
						runtime.ReadMemStats(&b)
						testHook = prior
						if n != count-1 {
							t.Fatal("actual count", n, count)
						}
						exact := func() {
							s.mu.Lock()
							ok := len(s.uploads) == 2 && s.uploads[keep] != nil && s.uploads[keep2] != nil
							s.mu.Unlock()
							if !ok {
								t.Fatal("independent session retention")
							}
							v, e := s.Verify(true)
							if e != nil || !v.OK() {
								t.Fatal("native deep", e, v.Issues)
							}
						}
						exact()
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						exact()
						t.Logf("expiry1162 form=%q count=%d rot=%d cap=%d completed=%d sync_callbacks=%d cpu=%d wall=%d alloc=%d", form, count, rot, cap, n, syncs.Load(), used, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					})
				}
			}
		}
	}
}
