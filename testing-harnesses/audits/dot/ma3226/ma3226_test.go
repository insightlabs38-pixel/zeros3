package main

import (
	"errors"
	"fmt"
	"syscall"
	"testing"
	"time"
)

func TestMA3226ExpiryWatermarkCut(t *testing.T) {
	for _, drop := range []bool{false, true} {
		t.Run(fmt.Sprint(drop), func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			t.Setenv("ZEROS3_PUBLICATION", "split")
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			mustOK(t, s.CreateBucket("b"))
			now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
			rule := &multipartExpiryRule{Bucket: "b", Prefix: "pending", Days: 1}
			for i := 0; i < 24; i++ {
				_, e = s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now.Add(-96*time.Hour))
				mustOK(t, e)
			}
			young, e := s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now)
			mustOK(t, e)
			if s.journal.wm == nil {
				t.Fatal("missing J2 ack watermark in fixture")
			}
			set := s.eligibleMultipartExpiry(rule, now, 128)
			_, start := s.journalEnd()
			liveBefore := 8
			reported := 16
			if drop {
				liveBefore = 24
				reported = 0
			}
			func() {
				old := testJournalFault
				defer func() { testJournalFault = old }()
				testJournalFault = func(point string, n int) (int, error) {
					if point == faultWatermarkWrite || drop && point == faultWatermarkDrop {
						return 0, syscall.EIO
					}
					return n, nil
				}
				n, e := s.ma3221ExpireCandidates(t.Context(), set)
				if n != reported || !errors.Is(e, syscall.EIO) {
					t.Fatalf("reported=%d expected=%d error=%v", n, reported, e)
				}
			}()
			_, end := s.journalEnd()
			if end-start != 16 {
				t.Fatal("wrong durable prefix", start, end)
			}
			if n := len(s.eligibleMultipartExpiry(rule, now, 128)); n != liveBefore {
				t.Fatal("wrong in-memory scope", n)
			}
			if _, e := s.CreateMultipartUpload("b", "later", "application/octet-stream", nil); e == nil {
				t.Fatal("poisoned writer continued")
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(root)
			mustOK(t, e)
			for i, u := range set {
				_, e = s.ListPartsPage("b", u.key, u.uploadID, 0, 32)
				if i < 16 && !errors.Is(e, errNoSuchUpload) || i >= 16 && e != nil {
					t.Fatalf("scope mismatch at position %d, remaining=%v", i, e)
				}
			}
			if _, e := s.ListPartsPage("b", "pending", young, 0, 32); e != nil {
				t.Fatal("young same-key lost", e)
			}
			t.Logf("MA3226 exact durable=16 reported=%d remaining=8 drop_failure=%v", reported, drop)
		})
	}
}
