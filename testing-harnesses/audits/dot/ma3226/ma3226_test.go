package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestMA3226ExpiryWatermarkCut(t *testing.T) {
	for _, drop := range []bool{false, true} {
		t.Run(fmt.Sprint(drop), func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
			t.Setenv("ZEROS3_JOURNAL_WATERMARK", "lazy")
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
				t.Fatal("missing J1 ack watermark in fixture")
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

func TestMA3226J2AfterSyncBeforeApply(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	if s.journal.group == nil || s.journal.wm != nil {
		t.Fatal("expected J2 framing without J1 watermark")
	}
	mustOK(t, s.CreateBucket("b"))
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	rule := &multipartExpiryRule{Bucket: "b", Prefix: "pending", Days: 1}
	for i := 0; i < 24; i++ {
		_, e = s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now.Add(-96*time.Hour))
		mustOK(t, e)
	}
	younger, e := s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now)
	mustOK(t, e)
	set := s.eligibleMultipartExpiry(rule, now, 128)
	saved := t.TempDir()
	var snapErr error
	stillLive := 0
	func() {
		prev := testHook
		defer func() { testHook = prev }()
		testHook = func(point string) {
			if point == hookAfterJournalSync {
				stillLive = len(s.eligibleMultipartExpiry(rule, now, 128))
				snapErr = os.CopyFS(saved, os.DirFS(s.root))
			}
		}
		n, e := s.ma3221ExpireCandidates(t.Context(), set[:16])
		mustOK(t, e)
		if n != 16 {
			t.Fatal("did not issue one J2 group", n)
		}
	}()
	mustOK(t, snapErr)
	if stillLive != 24 || len(s.eligibleMultipartExpiry(rule, now, 128)) != 8 {
		t.Fatal("incorrect apply boundary", stillLive)
	}
	reopened, e := OpenStore(saved)
	mustOK(t, e)
	defer reopened.Close()
	for i, u := range set {
		_, e = reopened.ListPartsPage("b", u.key, u.uploadID, 0, 1)
		if i < 16 && !errors.Is(e, errNoSuchUpload) || i >= 16 && e != nil {
			t.Fatal("wrong J2 replay", i, e)
		}
	}
	if _, e = reopened.ListPartsPage("b", "pending", younger, 0, 1); e != nil {
		t.Fatal("unrelated acknowledged session lost", e)
	}
	t.Log("MA3226 exact J2 durable replay before in-memory apply")
}
