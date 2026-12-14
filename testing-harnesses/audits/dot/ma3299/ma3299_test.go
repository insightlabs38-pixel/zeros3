package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA3299EpochSignedFirstPart(t *testing.T) {
	for _, fast := range []bool{false, true} {
		t.Run(fmt.Sprint(fast), func(t *testing.T) {
			ma3299SkipEmpty.Store(fast)
			defer ma3299SkipEmpty.Store(false)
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
			for i := range 32 {
				doCreateMultipartUpload(t, c, fr.URL, sign, "b", fmt.Sprintf("empty/%02d", i))
			}
			oldBytes := bytes.Repeat([]byte("old exact part "), 991)
			newBytes := bytes.Repeat([]byte("new exact part "), 991)
			_, st, body := doUploadPart(t, c, fr.URL, sign, "b", "older", active, 1, oldBytes)
			if st != http.StatusOK {
				t.Fatal(st, string(body))
			}
			old, e := s.ListParts("b", "older", active)
			mustOK(t, e)
			if len(old) != 1 || len(old[0].chunks) == 0 {
				t.Fatal("old verified root missing")
			}
			var lateETag string
			func() {
				s.maintMu.Lock()
				defer s.maintMu.Unlock()
				ep, e := s.maintBegin()
				mustOK(t, e)
				defer s.maintEnd(ep)
				expected := 34
				if fast {
					expected = 1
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
				got, e := s.reachabilityScanOpts(reachOpts{deep: true, snapRoots: true, dependencies: true, mark: &maintMark{ep: ep, mans: m, parts: p, jEnd: end}})
				mustOK(t, e)
				if !got.OK() || got.MultipartRootCount != 2 {
					t.Fatal("wrong two-root epoch", got.MultipartRootCount, got.Issues)
				}
				got.materializeChunkMaps()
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
			page, e := reopened.ListMultipartUploads("b", "", "", "", "", 1000)
			mustOK(t, e)
			if len(page.uploads) != 33 {
				t.Fatal("empty sessions lost", len(page.uploads))
			}
			t.Logf("MA3299 exact fast=%t original_pinned=1 replayed_first_part=1 visible_after_reopen=33", fast)
		})
	}
}

func TestMA3299CapturePrices(t *testing.T) {
	defer ma3299SkipEmpty.Store(false)
	for _, every := range []int{0, 7, 1} {
		s := ma3247Shape(t, 1, 0, 0, false)
		s.mu.Lock()
		var sample *multipartPart
		for _, u := range s.uploads {
			sample = u.parts[1]
			if sample != nil {
				break
			}
		}
		if sample == nil {
			s.mu.Unlock()
			t.Fatal("missing verified seed")
		}
		active := 1
		for i := range 32768 {
			k := fmt.Sprintf("bench-epoch/%05d", i)
			u := &multipartUpload{bucket: "b", key: k, uploadID: k}
			if every != 0 && i%every == 0 {
				u.parts = map[int]*multipartPart{1: sample}
				active++
			}
			s.uploads[k] = u
		}
		s.mu.Unlock()
		for r := range 4 {
			for arm := range 3 {
				fast := arm == 1
				ma3299SkipEmpty.Store(fast)
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				now := time.Now()
				ep, e := s.maintBegin()
				elapsed := time.Since(now)
				runtime.ReadMemStats(&post)
				mustOK(t, e)
				want := 32769
				if fast {
					want = active
				}
				if len(ep.uploads) != want {
					t.Fatal("bad capture", len(ep.uploads), want)
				}
				s.maintEnd(ep)
				t.Logf("MA3299 sample density=%d round=%d arm=%d rows=%d ns=%d bytes=%d mallocs=%d",
					every, r, arm, want, elapsed.Nanoseconds(), post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs)
			}
		}
		mustOK(t, s.Close())
	}
}
