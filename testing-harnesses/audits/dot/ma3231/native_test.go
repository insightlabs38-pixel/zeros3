package main

import (
	"bytes"
	"errors"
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

func TestMA3231GroupedMaintenanceKeepsSharedParts(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	root := t.TempDir()
	s := b4OpenMaint(t, root)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	now := time.Now().UTC()
	old := make([]string, 16)
	sharedA, sharedB := b4Body(1201, 70<<10), b4Body(1202, 70<<10)
	for i := range old {
		id, e := s.createMultipartUpload("b", "old", "application/octet-stream", nil, now.Add(-96*time.Hour))
		mustOK(t, e)
		old[i] = id
		body := b4Body(1210+i, 70<<10)
		if i == 0 {
			body = sharedA
		}
		if i == 1 {
			body = sharedB
		}
		_, e = s.UploadPart("b", "old", id, 1, body)
		mustOK(t, e)
	}
	keep, e := s.createMultipartUpload("b", "old", "application/octet-stream", nil, now)
	mustOK(t, e)
	_, e = s.UploadPart("b", "old", keep, 1, sharedA)
	mustOK(t, e)
	_, e = s.PutObject("b", "retained-object", sharedB, "application/octet-stream", nil)
	mustOK(t, e)
	opt := b4Opts()
	opt.MultipartExpiry = &multipartExpiryRule{Bucket: "b", Prefix: "old", Days: 1}
	result, e := s.maintainOnline(t.Context(), opt)
	mustOK(t, e)
	if !result.LiveSetOK || result.ExpiredUploads != 16 {
		t.Fatal("wrong real maintenance outcome", result.LiveSetOK, result.ExpiredUploads)
	}
	mustOK(t, s.Close())
	s = nil
	s = b4OpenMaint(t, root)
	for _, id := range old {
		if _, e = s.ListPartsPage("b", "old", id, 0, 1); !errors.Is(e, errNoSuchUpload) {
			t.Fatal("old upload survived", e)
		}
	}
	s.mu.Lock()
	live := s.uploads[keep]
	var refs []chunkRef
	if live != nil && live.parts[1] != nil {
		refs = append(refs, live.parts[1].chunks...)
	}
	s.mu.Unlock()
	if len(refs) == 0 {
		t.Fatal("expected retained younger part refs")
	}
	var got bytes.Buffer
	for _, r := range refs {
		sum, e := decodeHexSHA256(r.SHA256)
		mustOK(t, e)
		data, e := s.casRead(sum)
		mustOK(t, e)
		if int64(len(data)) != r.Length {
			t.Fatal("wrong retained record length")
		}
		got.Write(data)
	}
	if !bytes.Equal(got.Bytes(), sharedA) {
		t.Fatal("retained multipart bytes changed")
	}
	_, body, e := s.GetObject("b", "retained-object")
	mustOK(t, e)
	if !bytes.Equal(body, sharedB) {
		t.Fatal("ordinary object lost shared bytes")
	}
	t.Logf("MA3231 exact grouped maintenance expired=%d remaining shared bodies=2 chunks_deleted=%d", result.ExpiredUploads, result.ChunksDeleted)
}
