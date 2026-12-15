package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma3528Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("outside"))
	ids := map[string]string{}
	put := func(bucket, key string, at time.Time) {
		id, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, at)
		mustOK(t, e)
		ids[bucket+"/"+key] = id
	}
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	for i := 0; i < n; i++ {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(-time.Minute))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}
func ma3528Inspect(t *testing.T, s *Store, ids map[string]string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	missing := 0
	for key, id := range ids {
		_, ok := s.uploads[id]
		if strings.HasPrefix(key, "b/tmp/old-") {
			if !ok {
				missing++
			}
		} else if !ok {
			t.Fatal("outside/boundary session removed")
		}
	}
	return missing
}

func TestMA3528ExpiryGroupDurability(t *testing.T) {
	useProductionLayout(t)
	defer ma3528ExpiryWidth.Store(0)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			for _, width := range []int32{1, 8, 16, 32} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					ma3528ExpiryWidth.Store(width)
					dir := t.TempDir()
					s, e := OpenStore(dir)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					now := time.Unix(1760000000, 0).UTC()
					ids, rule := ma3528Fixture(t, s, now, 147)
					old := testJournalFault
					defer func() { testJournalFault = old }()
					syncs := 0
					testJournalFault = func(point string, _ int) (int, error) {
						if point == faultJournalSync {
							syncs++
							time.Sleep(100 * time.Microsecond)
						}
						return 0, nil
					}
					start := time.Now()
					count, e := s.expireMultipart(t.Context(), rule, now)
					ns := time.Since(start).Nanoseconds()
					testJournalFault = old
					mustOK(t, e)
					if count != 128 || ma3528Inspect(t, s, ids) != 128 {
						t.Fatalf("cap was not preserved: %d", count)
					}
					expected := 128 / int(width)
					if syncs != expected {
						t.Fatalf("expected %d append barriers, got %d", expected, syncs)
					}
					mustOK(t, s.Close())
					s = nil
					s, e = OpenStore(dir)
					mustOK(t, e)
					if ma3528Inspect(t, s, ids) != 128 {
						t.Fatal("reopen retained expired sessions")
					}
					n, e := s.expireMultipart(t.Context(), rule, now)
					mustOK(t, e)
					if n != 19 || ma3528Inspect(t, s, ids) != 147 {
						t.Fatal("next expiry lost or over-expired sessions")
					}
					t.Logf("MA3528 price j2=%t width=%d ns=%d syncs=%d expired=%d", layout == "j2", width, ns, syncs, count)
				})
			}
		})
	}
	t.Log("MA3528 exact: capped durable expiry, scope/boundary and reopen in v1 and j2")
}

func TestMA3528ExpiryFailedGroup(t *testing.T) {
	useProductionLayout(t)
	defer ma3528ExpiryWidth.Store(0)
	const width = 16
	ma3528ExpiryWidth.Store(width)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			now := time.Unix(1760000000, 0).UTC()
			ids, rule := ma3528Fixture(t, s, now, 33)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			n, e := s.expireMultipart(ctx, rule, now)
			if n != 0 || !errors.Is(e, context.Canceled) || ma3528Inspect(t, s, ids) != 0 {
				t.Fatal("pre-canceled expiry changed live uploads")
			}
			old := testJournalFault
			defer func() { testJournalFault = old }()
			syncs := 0
			testJournalFault = func(point string, _ int) (int, error) {
				if point == faultJournalSync {
					syncs++
					if syncs == 2 {
						return 0, syscall.ENOSPC
					}
				}
				return 0, nil
			}
			n, e = s.expireMultipart(t.Context(), rule, now)
			testJournalFault = old
			if n != width || !errors.Is(e, syscall.ENOSPC) || ma3528Inspect(t, s, ids) != width {
				t.Fatalf("failed unit appeared published: n=%d err=%v", n, e)
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			if ma3528Inspect(t, s, ids) != width {
				t.Fatal("failed unit replay differs from known completed prefix")
			}
			n, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if n != 17 || ma3528Inspect(t, s, ids) != 33 {
				t.Fatalf("retry did not converge: %d", n)
			}
		})
	}
	t.Log("MA3528 exact: canceled no-op, confirmed prior group, clean rollback and retry")
}
