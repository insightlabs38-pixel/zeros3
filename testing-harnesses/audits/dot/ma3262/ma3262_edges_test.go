package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMA3262ZeroAndOneSession(t *testing.T) {
	defer ma3248Run.Store(false)
	for n := range 2 {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			_, e = s.PutObject("b", "root", []byte("current body"), "application/octet-stream", nil)
			mustOK(t, e)
			if n == 1 {
				id, e := s.CreateMultipartUpload("b", "upload", "application/octet-stream", nil)
				mustOK(t, e)
				_, e = s.UploadPart("b", "upload", id, 1, []byte("pending data"))
				mustOK(t, e)
			}
			scan := func(fast bool) reachabilityResult {
				ma3248Run.Store(fast)
				r, e := s.reachabilityScanOpts(reachOpts{deep: true, dependencies: true, snapRoots: true})
				mustOK(t, e)
				return r
			}
			a, b := scan(false), scan(true)
			if !reflect.DeepEqual(a, b) || !a.OK() || a.CurrentRootCount != 1 || a.MultipartRootCount != n {
				t.Fatalf("zero/single stock fallback changed: sessions=%d issues=%v/%v", n, a.Issues, b.Issues)
			}
			t.Logf("MA3262 exact edge sessions=%d", n)
		})
	}
}
