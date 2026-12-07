package main

import (
	"bytes"
	"testing"
)

func TestMA493MemoScope(t *testing.T) {
	for _, tc := range []struct {
		file        string
		shouldShare bool
	}{
		{"parquetz3/wide-16-i32.parquet", false},
		{"parquetz3/wide-128-i32.parquet", true},
		{"parquetz3/wide-1024-i32.parquet", true},
		{"parquetz3/pa_zstd_v1.parquet", false},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data, wire, r, get, lim := ma465Build(t, tc.file)
			seen := make(map[*repPQReplayPage]*repPQSeg)
			pages, shared := 0, 0
			for i := range r.Segs {
				s := &r.Segs[i]
				if s.Page == nil {
					continue
				}
				pages++
				if a := seen[s.Page]; a != nil {
					shared++
					if !bytes.Equal(s.Hdr, a.Hdr) || s.Off == a.Off {
						t.Fatal("different bytes or missing segment-local offset")
					}
				} else {
					seen[s.Page] = s
				}
			}
			if pages < 2 || tc.shouldShare && (shared != pages-1) || !tc.shouldShare && shared != 0 {
				t.Fatalf("pages=%d shared=%d, expected sharing=%t", pages, shared, tc.shouldShare)
			}
			var out bytes.Buffer
			mustOK(t, repPQDecode(&out, wire, get, lim))
			if !bytes.Equal(out.Bytes(), data) {
				t.Fatal("whole read differs")
			}
			t.Logf("header metadata objects: %d for %d pages", len(seen), pages)
		})
	}
}
