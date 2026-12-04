package main

import (
	"strings"
	"testing"
)

func BenchmarkMA14Flat(b *testing.B) {
	for _, lane := range []struct {
		name, marker, id string
		num, limit       int
	}{
		{"first-large-20", "", "", 12000, 20},
		{"first-large-100", "", "", 12000, 100},
		{"first-large-128", "", "", 12000, 128},
		{"late-large-100", "prefix/g0280/name 005610", "00011222", 12000, 100},
		{"first-small-100", "", "", 128, 100},
		{"threshold-129", "", "", 12000, 129},
	} {
		s := ma14Uploads(lane.num)
		b.Run(lane.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma14U, _ = s.ListMultipartUploads("audit", "prefix/", "", lane.marker, lane.id, lane.limit)
			}
		})
	}
}

func TestMA14FlatPair(t *testing.T) {
	s := ma14Uploads(12500)
	all, err := s.ListMultipartUploads("audit", "prefix/", "", "", "", 20000)
	if err != nil {
		t.Fatal(err)
	}
	for _, cap := range []int{1, 20, 100, 128, 129, 512} {
		for _, start := range []int{0, 2, 384, 8795, len(all.uploads) - 1} {
			lastKey, lastID := "", ""
			if start > 0 {
				lastKey, lastID = all.uploads[start-1].key, all.uploads[start-1].uploadID
			}
			p, e := s.ListMultipartUploads("audit", "prefix/", "", lastKey, lastID, cap)
			end := min(len(all.uploads), start+cap)
			if e != nil || len(p.uploads) != end-start || p.truncated != (end < len(all.uploads)) {
				t.Fatalf("bad page %d %d %+v %v", start, cap, p, e)
			}
			for i, up := range p.uploads {
				if up != all.uploads[start+i] || !strings.HasPrefix(up.key, "prefix/") {
					t.Fatalf("different page %d %d", start+i, cap)
				}
			}
			if p.truncated && (p.nextKeyMarker != all.uploads[end-1].key || p.nextUploadIDMarker != all.uploads[end-1].uploadID) {
				t.Fatal("wrong marker")
			}
		}
	}
}
