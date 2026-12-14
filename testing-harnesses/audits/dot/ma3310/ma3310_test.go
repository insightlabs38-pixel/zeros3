package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"

	"testing"
)

func TestMA3310EpochSignedFirstPart(t *testing.T) {
	for _, fast := range []bool{true} {
		t.Run(fmt.Sprint(fast), func(t *testing.T) {

			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			api, sign := newTestServerAndSignerFor(t, s)
			fr := httptest.NewServer(api)
			defer fr.Close()
			c := fr.Client()
			active := doCreateMultipartUpload(t, c, fr.URL, sign, "b", "older")
			late := doCreateMultipartUpload(t, c, fr.URL, sign, "b", "late")
			blank := doCreateMultipartUpload(t, c, fr.URL, sign, "b", "zero-byte-part")
			blankETag, zeroCode, detail := doUploadPart(t, c, fr.URL, sign, "b", "zero-byte-part", blank, 1, []byte{})
			if zeroCode != http.StatusOK {
				t.Fatal("zero-byte part not accepted", zeroCode, string(detail))
			}

			var after string
			for i := range 32 {
				id := doCreateMultipartUpload(t, c, fr.URL, sign, "b", fmt.Sprintf("empty/%02d", i))
				if i == 0 {
					after = id
				}
			}
			oldBytes := bytes.Repeat([]byte("old exact part "), 991)
			newBytes := bytes.Repeat([]byte("new exact part "), 991)
			// Reuse a pre-T0 physical chunk that no live part owns at T0.
			// Merely writing a new chunk could also be protected by age.
			afterBytes := bytes.Repeat([]byte("post-journal-cut bytes "), 977)
			spare := doCreateMultipartUpload(t, c, fr.URL, sign, "b", "unreferenced-before-epoch")
			_, code, detail := doUploadPart(t, c, fr.URL, sign, "b", "unreferenced-before-epoch", spare, 1, afterBytes)
			if code != http.StatusOK {
				t.Fatal(code, string(detail))
			}
			orphan, e := s.ListParts("b", "unreferenced-before-epoch", spare)
			mustOK(t, e)
			if len(orphan) != 1 || len(orphan[0].chunks) == 0 {
				t.Fatal("missing pre-T0 physical chunk")
			}
			if code := doAbortMultipartUpload(t, c, fr.URL, sign, "b", "unreferenced-before-epoch", spare); code != http.StatusNoContent {
				t.Fatal("pre-T0 abort", code)
			}

			_, st, body := doUploadPart(t, c, fr.URL, sign, "b", "older", active, 1, oldBytes)
			if st != http.StatusOK {
				t.Fatal(st, string(body))
			}
			old, e := s.ListParts("b", "older", active)
			mustOK(t, e)
			if len(old) != 1 || len(old[0].chunks) == 0 {
				t.Fatal("old verified root missing")
			}
			var lateETag, afterETag string
			func() {
				s.maintMu.Lock()
				defer s.maintMu.Unlock()
				ep, e := s.maintBegin()
				mustOK(t, e)
				defer s.maintEnd(ep)
				expected := 35
				if fast {
					expected = 2
				}
				if len(ep.uploads) != expected {
					t.Fatal("wrong T0 capture rows", len(ep.uploads), expected)
				}
				var st int
				var body []byte
				lateETag, st, body = doUploadPart(t, c, fr.URL, sign, "b", "late", late, 1, newBytes)
				if st != http.StatusOK {
					t.Fatal(st, string(body))
				}
				if code := doAbortMultipartUpload(t, c, fr.URL, sign, "b", "older", active); code != http.StatusNoContent {
					t.Fatal("abort", code)
				}
				now, e := s.ListParts("b", "late", late)
				mustOK(t, e)
				if len(now) != 1 || len(now[0].chunks) == 0 {
					t.Fatal("late verified root missing")
				}
				end, _ := s.journalEnd()
				m, p, e := s.journalRoots(ep.jOff, end, ep.jSeq)
				mustOK(t, e)
				if len(m) != 0 || len(p) != 1 || p[0].uploadID != late {
					t.Fatal("wrong reconciled roots", len(m), len(p))
				}
				afterETag, st, body = doUploadPart(t, c, fr.URL, sign, "b", "empty/00", after, 1, afterBytes)
				if st != http.StatusOK {
					t.Fatal(st, string(body))
				}
				afterParts, e := s.ListParts("b", "empty/00", after)
				mustOK(t, e)
				if len(afterParts) != 1 || !slices.Equal(orphan[0].chunks, afterParts[0].chunks) {
					t.Fatal("post-cut part missing")
				}
				for _, ch := range afterParts[0].chunks {
					dig, e := decodeHexSHA256(ch.SHA256)
					mustOK(t, e)
					shard := ep.pins.shard(&dig)
					shard.mu.Lock()
					pin := shard.m[dig]
					shard.mu.Unlock()
					if pin.flags&pinPinned == 0 {
						t.Fatal("post-cut live chunk not pinned", ch.SHA256)
					}
				}
				got, e := s.reachabilityScanOpts(reachOpts{deep: true, snapRoots: true, dependencies: true, mark: &maintMark{ep: ep, mans: m, parts: p, jEnd: end}})
				mustOK(t, e)
				if !got.OK() || got.MultipartRootCount != 3 {
					t.Fatal("wrong three-root epoch", got.MultipartRootCount, got.Issues)
				}
				got.materializeChunkMaps()
				for _, ch := range afterParts[0].chunks {
					if got.ReferencedChunks[ch.SHA256] {
						t.Fatal("post-cut chunk unexpectedly entered frozen mark", ch.SHA256)
					}
				}
				for _, parts := range [][]*multipartPart{old, now} {
					for _, p := range parts {
						for _, x := range p.chunks {
							if !got.ValidChunks[x.SHA256] || got.ChunkLength[x.SHA256] != x.Length {
								t.Fatal("unprotected epoch part", x)
							}
						}
					}
				}
			}()
			fr.Close()
			mustOK(t, s.Close())
			reopened, e := OpenStore(root)
			mustOK(t, e)
			defer reopened.Close()
			survived, e := reopened.ListParts("b", "late", late)
			mustOK(t, e)
			if len(survived) != 1 || survived[0].etag != lateETag {
				t.Fatal("late durable ETag differs", lateETag)
			}
			afterPart, e := reopened.ListParts("b", "empty/00", after)
			mustOK(t, e)
			if len(afterPart) != 1 || afterPart[0].etag != afterETag {
				t.Fatal("post-cut ETag did not survive reopen")
			}
			blankPart, e := reopened.ListParts("b", "zero-byte-part", blank)
			mustOK(t, e)
			if len(blankPart) != 1 || blankPart[0].size != 0 || blankPart[0].etag != blankETag {
				t.Fatal("zero-byte part changed")
			}
			page, e := reopened.ListMultipartUploads("b", "", "", "", "", 1000)
			mustOK(t, e)
			if len(page.uploads) != 34 {
				t.Fatal("empty sessions lost", len(page.uploads))
			}
			t.Logf("MA3310 exact fast=%t original_pinned=1 replayed_first_part=1 post_cut_pinned=1 zero_part=1 visible_after_reopen=34", fast)
		})
	}
}
