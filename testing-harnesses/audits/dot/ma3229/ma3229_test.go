package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMA3229ExpiryPhysicalPrefixCuts(t *testing.T) {
	for _, fmtName := range []string{"", "j2"} {
		t.Run(fmt.Sprintf("%q", fmtName), func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", fmtName)
			t.Setenv("ZEROS3_PUBLICATION", "split")
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
			rule := &multipartExpiryRule{Bucket: "b", Prefix: "old", Days: 1}
			for i := 0; i < 16; i++ {
				_, e = s.createMultipartUpload("b", "old", "application/octet-stream", nil, now.Add(-96*time.Hour))
				mustOK(t, e)
			}
			young, e := s.createMultipartUpload("b", "old", "application/octet-stream", nil, now)
			mustOK(t, e)
			other, e := s.createMultipartUpload("b", "other", "application/octet-stream", nil, now.Add(-96*time.Hour))
			mustOK(t, e)
			old := s.eligibleMultipartExpiry(rule, now, 128)
			start, _ := s.journalEnd()
			saved := t.TempDir()
			var snapshotErr error
			hits := 0
			func() {
				prev := testHook
				defer func() { testHook = prev }()
				testHook = func(tag string) {
					if tag == hookAfterJournalWriteBeforeSync {
						hits++
						snapshotErr = os.CopyFS(saved, os.DirFS(root))
					}
				}
				n, e := s.ma3221ExpireCandidates(t.Context(), old)
				mustOK(t, e)
				if n != 16 || hits != 1 {
					t.Fatal("capture did not witness one actual group", n, hits)
				}
			}()
			mustOK(t, snapshotErr)
			data, e := os.ReadFile(fb01Journal(saved))
			mustOK(t, e)
			end := int64(len(data))
			frame := start
			if fmtName == "j2" {
				frame += journalGroupBegin
			}
			after := frame + journalHeaderSize + 4 + int64(binary.BigEndian.Uint32(data[frame+16:frame+20]))
			if after <= start || after >= end-7 {
				t.Fatal("unexpected cut boundaries", start, after, end)
			}
			type cut struct {
				name   string
				pos    int64
				j1, j2 int
			}
			for _, x := range []cut{{"first-incomplete", after - 1, 0, 0}, {"first-complete", after, 1, 0}, {"tail-nearly-complete", end - 7, 15, 0}, {"full-unacknowledged-bytes", end, 16, 16}} {
				t.Run(x.name, func(t *testing.T) {
					path := fb01Copy(t, saved)
					mustOK(t, os.Truncate(fb01Journal(path), x.pos))
					opened, e := OpenStore(path)
					mustOK(t, e)
					defer opened.Close()
					n := x.j1
					if fmtName == "j2" {
						n = x.j2
					}
					for i, u := range old {
						_, e = opened.ListPartsPage("b", "old", u.uploadID, 0, 1)
						if i < n && !errors.Is(e, errNoSuchUpload) || i >= n && e != nil {
							t.Fatal("wrong prefix replay", i, n, e)
						}
					}
					if _, e = opened.ListPartsPage("b", "old", young, 0, 1); e != nil {
						t.Fatal("lost acknowledged young upload", e)
					}
					if _, e = opened.ListPartsPage("b", "other", other, 0, 1); e != nil {
						t.Fatal("lost acknowledged other prefix", e)
					}
					t.Logf("MA3229 exact cut=%s format=%q replayed=%d", x.name, fmtName, n)
				})
			}
		})
	}
}
