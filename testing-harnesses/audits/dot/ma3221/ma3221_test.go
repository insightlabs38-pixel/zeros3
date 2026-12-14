package main

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"testing"
	"time"
)

func TestMA3221BoundedExpiry(t *testing.T) {
	for _, format := range []string{"", "j2"} {
		for _, selected := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q/%v", format, selected), func(t *testing.T) {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", format)
				ma3221Group.Store(selected)
				defer ma3221Group.Store(false)
				path := t.TempDir()
				s, e := OpenStore(path)
				mustOK(t, e)
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				day := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
				rule := &multipartExpiryRule{Bucket: "b", Prefix: "eligible/", Days: 1}
				older := func(name string) string {
					t.Helper()
					id, e := s.createMultipartUpload("b", name, "application/octet-stream", nil, day.Add(-72*time.Hour))
					mustOK(t, e)
					return id
				}
				for i := 0; i < 136; i++ {
					older("eligible/same")
				}
				keep, e := s.createMultipartUpload("b", "eligible/same", "application/octet-stream", nil, day.Add(time.Hour))
				mustOK(t, e)
				other := older("elsewhere/old")
				canceled, stop := context.WithCancel(t.Context())
				stop()
				n, e := s.expireMultipart(canceled, rule, day)
				if n != 0 || !errors.Is(e, context.Canceled) {
					t.Fatal("pre-cancel", n, e)
				}
				before, seq := s.journalEnd()
				var syncs int
				func() {
					save := testJournalFault
					defer func() { testJournalFault = save }()
					testJournalFault = func(point string, size int) (int, error) {
						if point == faultJournalSync {
							syncs++
						}
						return size, nil
					}
					start := time.Now()
					n, e = s.expireMultipart(t.Context(), rule, day)
					mustOK(t, e)
					after, next := s.journalEnd()
					t.Logf("MA3221 format=%q candidate=%v elapsed_ns=%d syncs=%d bytes=%d frames=%d", format, selected, time.Since(start).Nanoseconds(), syncs, after-before, next-seq)
					want := 128
					if selected {
						want = 8
					}
					if n != 128 || syncs != want || next-seq != 128 {
						t.Fatal(n, syncs, next-seq)
					}
				}()
				mustOK(t, s.Close())
				s = nil
				s, e = OpenStore(path)
				mustOK(t, e)
				if len(s.eligibleMultipartExpiry(rule, day, 128)) != 8 {
					t.Fatal("wrong exact remaining expiry count")
				}
				if _, e = s.ListPartsPage("b", "eligible/same", keep, 0, 10); e != nil {
					t.Fatal("young same-key lost", e)
				}
				if _, e = s.ListPartsPage("b", "elsewhere/old", other, 0, 10); e != nil {
					t.Fatal("other prefix lost", e)
				}
			})
		}
	}
}

func TestMA3221ShortWriteRollback(t *testing.T) {
	for _, format := range []string{"", "j2"} {
		t.Run(fmt.Sprintf("%q", format), func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", format)
			path := t.TempDir()
			s, e := OpenStore(path)
			mustOK(t, e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			mustOK(t, s.CreateBucket("b"))
			day := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
			rule := &multipartExpiryRule{Bucket: "b", Prefix: "eligible", Days: 1}
			for i := 0; i < 16; i++ {
				_, e = s.createMultipartUpload("b", "eligible", "application/octet-stream", nil, day.Add(-72*time.Hour))
				mustOK(t, e)
			}
			staged := s.eligibleMultipartExpiry(rule, day, 16)
			already := staged[0]
			mustOK(t, s.AbortMultipartUpload(already.bucket, already.key, already.uploadID))
			before, seq := s.journalEnd()
			func() {
				save := testJournalFault
				defer func() { testJournalFault = save }()
				testJournalFault = func(point string, size int) (int, error) {
					if point == faultJournalWrite {
						return min(size, 71), syscall.ENOSPC
					}
					return size, nil
				}
				n, e := s.ma3221ExpireCandidates(t.Context(), staged)
				if n != 0 || !errors.Is(e, syscall.ENOSPC) {
					t.Fatal("unexpected failed group", n, e)
				}
			}()
			off, next := s.journalEnd()
			if off != before || next != seq {
				t.Fatal("failure advanced visibility")
			}
			if len(s.eligibleMultipartExpiry(rule, day, 16)) != 15 {
				t.Fatal("failure retired in-memory sessions")
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(path)
			mustOK(t, e)
			if len(s.eligibleMultipartExpiry(rule, day, 16)) != 15 {
				t.Fatal("durable rollback lost sessions")
			}
			n, e := s.ma3221ExpireCandidates(t.Context(), staged)
			mustOK(t, e)
			if n != 15 || len(s.uploads) != 0 {
				t.Fatal("stale candidate recheck", n)
			}
			t.Log("MA3221 exact rollback and stale candidate recheck")
		})
	}
}
