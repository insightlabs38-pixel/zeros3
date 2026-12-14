package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMA3267RootCaptureKeepsAllVisibleSessions(t *testing.T) {
	defer ma3267PartRoots.Store(false)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	_, e = s.PutObject("b", "regular", []byte("kept ordinary data"), "application/octet-stream", nil)
	mustOK(t, e)
	active, e := s.CreateMultipartUpload("b", "active", "application/octet-stream", nil)
	mustOK(t, e)
	first, e := s.CreateMultipartUpload("b", "becomes-live", "application/octet-stream", nil)
	mustOK(t, e)
	const visible = 66
	for i := range visible - 2 {
		_, e = s.CreateMultipartUpload("b", fmt.Sprintf("empty/%03d", i), "application/octet-stream", nil)
		mustOK(t, e)
	}
	_, e = s.UploadPart("b", "active", active, 1, []byte("same verified part"))
	mustOK(t, e)
	for n := 1; n <= 2; n++ {
		var ref reachabilityResult
		var report StatsResult
		var page listMultipartUploadsPage
		for _, fast := range []bool{false, true} {
			ma3267PartRoots.Store(fast)
			got, e := s.reachabilityScanOpts(reachOpts{deep: true, dependencies: true, snapRoots: true})
			mustOK(t, e)
			st, e := s.computeStats(statsScope{bucket: "b"})
			mustOK(t, e)
			p, e := s.ListMultipartUploads("b", "", "", "", "", 1000)
			mustOK(t, e)
			if !got.OK() || got.MultipartRootCount != n || len(p.uploads) != visible || st.ActiveMultipartUploadCount != visible {
				t.Fatal("coverage invariant", got.Issues, got.MultipartRootCount, len(p.uploads), st.ActiveMultipartUploadCount)
			}
			if !fast {
				ref, report, page = got, st, p
				continue
			}
			if !reflect.DeepEqual(ref, got) || !reflect.DeepEqual(st, report) || !reflect.DeepEqual(p, page) {
				t.Fatal("reachability, Stats or LIST changed", n)
			}
		}
		if n == 1 {
			_, e = s.UploadPart("b", "becomes-live", first, 1, []byte("same verified part"))
			mustOK(t, e)
		}
	}
	t.Logf("MA3267 exact current and multipart proofs, Stats and %d visible sessions", visible)
}

var ma3267Sink reachabilityResult

func BenchmarkMA3267CaptureDensity(b *testing.B) {
	defer ma3267PartRoots.Store(false)
	for _, n := range []int{1024, 65536} {
		for _, every := range []int{0, 7, 1} {
			s := ma3247Shape(b, 1, 1, 0, false)
			s.mu.Lock()
			var p *multipartPart
			for _, u := range s.uploads {
				if u.parts[1] != nil {
					p = u.parts[1]
					break
				}
			}
			if p == nil {
				b.Fatal("missing real verified seed")
			}
			for i := range n {
				k := fmt.Sprintf("capture/%07d", i)
				var parts = make(map[int]*multipartPart)
				if every > 0 && i%every == 0 {
					parts[1] = p
				}
				s.uploads[k] = &multipartUpload{uploadID: k, key: k, bucket: "b", parts: parts}
			}
			s.mu.Unlock()
			for arm := range 3 {
				b.Run(fmt.Sprintf("%d/%d/arm%d", n, every, arm), func(b *testing.B) {
					ma3267PartRoots.Store(arm == 1)
					b.ReportAllocs()
					for range b.N {
						var e error
						ma3267Sink, e = s.reachabilityScanOpts(reachOpts{dependencies: true, snapRoots: true})
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
