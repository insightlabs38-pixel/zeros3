package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
)

func ma3234Bounds(a ma3230Arena, key, id string, lim int) (int, int) {
	if key == "" {
		id = ""
	}
	start := sort.Search(len(a.rows), func(i int) bool {
		r := a.rows[i]
		return afterMultipartMarker(a.keys[r.start:r.middle], a.keys[r.middle:r.end], key, id)
	})
	return start, start + min(max(lim, 0), len(a.rows)-start)
}
func ma3234XML(r listMultipartUploadsResult, a ma3230Arena, start, end int) []byte {
	rows := a.rows[start:end]
	size := 512
	for _, p := range rows {
		size += 96 + int(p.end-p.start)
	}
	b := r.appendUploadsHeader(make([]byte, 0, size))
	var stamp uint32
	if start > 0 {
		stamp = a.rows[start-1].stampEnd
	}
	for _, u := range rows {
		b = append(b, "<Upload>"...)
		b = xmlAppendElem(b, "Key", a.keys[u.start:u.middle])
		b = xmlAppendElem(b, "UploadId", a.keys[u.middle:u.end])
		b = append(b, "<Initiated>"...)
		// The range was produced using the same canonical ISO emitter,
		// so there is nothing that can need an XML escaping pass.
		b = append(b, a.times[stamp:u.stampEnd]...)
		b = append(b, "</Initiated></Upload>"...)
		stamp = u.stampEnd
	}
	return append(b, "</ListMultipartUploadsResult>"...)
}
func ma3234Frozen(t testing.TB, s *Store) ma3230Arena {
	t.Helper()
	a, ok := ma3224New(s, "b", 4<<20)
	if !ok {
		t.Fatal("base rejected")
	}
	z, ok := ma3230Freeze(a, 4<<20)
	if !ok {
		t.Fatal("frozen rejected")
	}
	return z
}
func ma3234Model(t testing.TB, s *Store, key, id string, n int) (listMultipartUploadsResult, listMultipartUploadsPage) {
	t.Helper()
	p, e := s.ListMultipartUploads("b", "", "", key, id, n)
	if e != nil {
		t.Fatal(e)
	}
	r := listMultipartUploadsResult{Bucket: "b", KeyMarker: key, UploadIdMarker: id, MaxUploads: n, NextKeyMarker: p.nextKeyMarker, NextUploadIdMarker: p.nextUploadIDMarker, IsTruncated: p.truncated}
	return r, p
}
func TestMA3234ExactDirectXML(t *testing.T) {
	for label, s := range ma3224Fixtures(t) {
		t.Run(label, func(t *testing.T) {
			a := ma3234Frozen(t, s)
			for _, key := range []string{"", "a", "same/猫<&", "src/", "zzzz"} {
				for _, id := range []string{"", "custom-0", "custom-2", "zz"} {
					for _, n := range []int{0, 1, 8, 32, 1000} {
						r, p := ma3234Model(t, s, key, id, n)
						x, y := ma3234Bounds(a, key, id, n)
						if !bytes.Equal(r.appendCapturedUploads(p), ma3234XML(r, a, x, y)) {
							t.Fatal("XML bytes differ", key, id, n)
						}
					}
				}
			}
			t.Log("MA3234 exact direct XML pages=100")
		})
	}
}

var ma3234Sink []byte

func BenchmarkMA3234DirectTimestamps(b *testing.B) {
	for name, s := range ma3224Fixtures(b) {
		a := ma3234Frozen(b, s)
		for _, n := range []int{1, 32, 1000} {
			for _, frozen := range []bool{false, true} {
				b.Run(fmt.Sprintf("%s/%d/%v", name, n, frozen), func(b *testing.B) {
					r, p := ma3234Model(b, s, "", "", n)
					l, u := ma3234Bounds(a, "", "", n)
					if !bytes.Equal(r.appendCapturedUploads(p), ma3234XML(r, a, l, u)) {
						b.Fatal("renderer model differs")
					}
					b.ReportAllocs()
					b.ResetTimer()
					for j := 0; j < b.N; j++ {
						if frozen {
							ma3234Sink = ma3234XML(r, a, l, u)
						} else {
							ma3234Sink = r.appendCapturedUploads(p)
						}
					}
				})
			}
		}
	}
}
