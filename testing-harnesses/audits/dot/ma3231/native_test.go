package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMA3231JournalSelectionAndSmallSets(t *testing.T) {
	for _, format := range []string{"", "j2"} {
		for _, n := range []int{1, 7, 8, 17, 128} {
			t.Run(fmt.Sprintf("%q/%d", format, n), func(t *testing.T) {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", format)
				t.Setenv("ZEROS3_PUBLICATION", "split")
				p := t.TempDir()
				s, e := OpenStore(p)
				mustOK(t, e)
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				now := time.Date(2026, 7, 22, 0, 0, 0, 0, time.UTC)
				rule := &multipartExpiryRule{Bucket: "b", Prefix: "old", Days: 1}
				for i := 0; i < n; i++ {
					_, e = s.createMultipartUpload("b", "old", "application/octet-stream", nil, now.Add(-72*time.Hour))
					mustOK(t, e)
				}
				keep, e := s.createMultipartUpload("b", "old", "application/octet-stream", nil, now)
				mustOK(t, e)
				seqBeforeBytes, seq := s.journalEnd()
				calls := 0
				func() {
					old := testJournalFault
					defer func() { testJournalFault = old }()
					testJournalFault = func(point string, n int) (int, error) {
						if point == faultJournalSync {
							calls++
						}
						return n, nil
					}
					expired, e := s.expireMultipart(t.Context(), rule, now)
					mustOK(t, e)
					if expired != n {
						t.Fatal("bad expiry count", expired, n)
					}
				}()
				want := n
				if format == "j2" && n >= 8 {
					want = (n + 15) / 16
				}
				off, end := s.journalEnd()
				if calls != want || end-seq != uint64(n) {
					t.Fatal("unexpected grouping", calls, want, end-seq, n)
				}
				mustOK(t, s.Close())
				s = nil
				s, e = OpenStore(p)
				mustOK(t, e)
				if len(s.uploads) != 1 || s.uploads[keep] == nil {
					t.Fatal("wrong reopened survivor")
				}
				t.Logf("MA3231 exact eligibility format=%q n=%d sync_calls=%d bytes=%d", format, n, calls, off-seqBeforeBytes)
			})
		}
	}
}
