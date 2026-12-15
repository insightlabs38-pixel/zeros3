package main

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

func TestMA3592DetachedActualMarkers(t *testing.T) {
	for _, prefix := range []string{"", "prefix/é/"} {
		s := &Store{buckets: map[string]*bucketEntry{"b": nil}, uploads: map[string]*multipartUpload{}}
		names := []string{"a", "b", "c"}
		ptr := map[*byte]bool{}
		for g, name := range names {
			for i := 0; i < 1600; i++ {
				id := fmt.Sprintf("I%d_%04d", g, i)
				key := fmt.Sprintf("%s%s--%04d%s", prefix, name, i, strings.Repeat("j", 700))
				ptr[unsafe.StringData(key)] = true
				s.uploads[id] = &multipartUpload{bucket: "b", key: key, uploadID: id}
			}
		}
		marker, id := "", ""
		for g, name := range names {
			page, e := s.ListMultipartUploads("b", prefix, "--", marker, id, 1)
			mustOK(t, e)
			if len(page.commonPrefixes) != 1 || page.commonPrefixes[0] != prefix+name+"--" || len(page.uploads) != 0 {
				t.Fatal("grouping changed")
			}
			if ptr[unsafe.StringData(page.commonPrefixes[0])] {
				t.Fatal("short group kept the whole source key allocation")
			}
			if g < len(names)-1 {
				expected := fmt.Sprintf("%s%s--1599%s", prefix, name, strings.Repeat("j", 700))
				if !page.truncated || page.nextKeyMarker != expected || page.nextUploadIDMarker != fmt.Sprintf("I%d_1599", g) {
					t.Fatal("raw underlying group-exit marker changed")
				}
			} else if page.truncated || page.nextKeyMarker != "" || page.nextUploadIDMarker != "" {
				t.Fatal("last page emitted extra continuation")
			}
			marker, id = page.nextKeyMarker, page.nextUploadIDMarker
		}
	}
	t.Log("MA3592 exact: detached returned key bytes with exact underlying continuation")
}
