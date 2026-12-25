package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func stockUploads814(uploads map[string]*multipartUpload) []nsUploadRec {
	var out []nsUploadRec
	if len(uploads) != 0 {
		out = make([]nsUploadRec, 0, len(uploads))
	}
	for id, u := range uploads {
		rec := nsUploadRec{ID: id, Bucket: u.bucket, Key: u.key, ContentType: u.contentType, Metadata: u.metadata, Created: u.createdAt}
		if len(u.parts) != 0 {
			rec.Parts = make([]nsPartRec, 0, len(u.parts))
		}
		for n, p := range u.parts {
			saved := nsPartRec{Number: n, Size: p.size, ETag: p.etag, Pages: p.pages, Proof: p.proof, Uploaded: p.uploadedAt}
			if p.pages == "" {
				saved.Chunks = p.chunks
			}
			rec.Parts = append(rec.Parts, saved)
		}
		out = append(out, rec)
	}
	return out
}
func order814(v []nsUploadRec) {
	slices.SortFunc(v, func(a, b nsUploadRec) int { return cmp.Compare(a.ID, b.ID) })
	for i := range v {
		slices.SortFunc(v[i].Parts, func(a, b nsPartRec) int { return cmp.Compare(a.Number, b.Number) })
	}
}
func part814(s *Store, k, id string, n int, b []byte) (string, error) {
	done := s.beginOp()
	defer done()
	tap := s.startMultipartHash("b", k, id, n)
	ing, e := s.ingestStream(tap.wrap(bytes.NewReader(b)), true, ingestOptions{size: int64(len(b)), noObject: tap == nil})
	if e != nil {
		return "", e
	}
	tap.finish(&ing)
	return s.commitPart("b", k, id, n, ing)
}
func TestBacklogNSUpload814(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_814_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range [][3]int{{4, 4, 128}, {512, 512, 2}, {512, 8, 2}, {512, 128, 2}, {512, 24, 2}, {512, 256, 3}, {512, 128, 5}} {
		if os.Getenv("ZEROS3_814_RACE_SMALL") != "" && p[0] > 128 {
			p[0] = 128
			if p[1] > 128 {
				p[1] = 128
			}
		}
		t.Run(fmt.Sprint(p), func(t *testing.T) {
			d := t.TempDir()
			s, e := OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ids := make([]string, p[0])
			keys := make([]string, p[0])
			for i := range ids {
				keys[i] = fmt.Sprintf("k/%04d", i)
				ids[i], e = s.CreateMultipartUpload("b", keys[i], "application/octet-stream", map[string]string{"kind": "fixture"})
				if e != nil {
					t.Fatal(e)
				}
				if i >= p[1] {
					continue
				}
				for n := 1; n <= p[2]; n++ {
					at := (i*19391 + n*7301) % (len(src) - 2048)
					if _, e = part814(s, keys[i], ids[i], n, src[at:at+2048]); e != nil {
						t.Fatal(e)
					}
				}
			}
			s.mu.Lock()
			stock := stockUploads814(s.uploads)
			native := nsCaptureUploads(s.uploads)
			s.mu.Unlock()
			order814(stock)
			order814(native)
			if !reflect.DeepEqual(stock, native) {
				t.Fatal("exact frozen metadata")
			}
			for _, r := range native {
				if len(r.Parts) != cap(r.Parts) {
					t.Fatal("part subspan capacity not clipped")
				}
			}
			if os.Getenv("ZEROS3_814_RACE_SMALL") == "" {
				for rep := 0; rep < 4; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var count int
						for i := 0; i < 128; i++ {
							s.mu.Lock()
							var rows []nsUploadRec
							if mode == 0 {
								rows = stockUploads814(s.uploads)
							} else {
								rows = nsCaptureUploads(s.uploads)
							}
							s.mu.Unlock()
							count += len(rows)
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&b)
						if count != 128*p[0] {
							t.Fatal("capture count")
						}
						t.Logf("nsupload814 sessions=%d nonempty=%d parts=%d mode=%d rep=%d alloc=%d allocs=%d lock_capture_wall=%s", p[0], p[1], p[1]*p[2], mode, rep, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed)
					}
				}
			}
			s.commitMu.Lock()
			snap, e := s.nsFreeze(true)
			s.commitMu.Unlock()
			if e != nil {
				t.Fatal(e)
			}
			// Compare complete native canonical generation bytes, same frozen roots and binding, one-key metadata maps.
			a, b := *snap, *snap
			a.uploads = stock
			b.uploads = native
			a.buckets = slices.Clone(snap.buckets)
			b.buckets = slices.Clone(snap.buckets)
			ga, pa, e := s.nsWriteGeneration(&a)
			if e != nil {
				t.Fatal(e)
			}
			ga.release()
			gb, pb, e := s.nsWriteGeneration(&b)
			if e != nil {
				t.Fatal(e)
			}
			gb.release()
			ba, e := os.ReadFile(pa)
			if e != nil {
				t.Fatal(e)
			}
			bb, e := os.ReadFile(pb)
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(ba, bb) {
				t.Fatal("generation bytes differ", len(ba), len(bb))
			}
			os.Remove(pa)
			os.Remove(pb)
			// With frozen snapshot still owned, commit replacement and abort before publishing checkpoint.
			etag, e := part814(s, keys[0], ids[0], 1, src[10000:12048])
			if e != nil {
				t.Fatal(e)
			}
			if e = s.AbortMultipartUpload("b", keys[1], ids[1]); e != nil {
				t.Fatal(e)
			}
			frozen := slices.Clone(snap.uploads)
			order814(frozen)
			if !reflect.DeepEqual(frozen, stock) {
				t.Fatal("late mutation changed frozen snapshot")
			}
			gen, e := s.nsBuild(snap)
			if e = s.nsSwap(snap, gen, e); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			got, e := s.ListParts("b", keys[0], ids[0])
			if e != nil || len(got) != p[2] || got[0].etag != etag || got[0].size != 2048 {
				t.Fatal("late replacement missing on replay", e)
			}
			if _, e = s.ListParts("b", keys[1], ids[1]); e == nil {
				t.Fatal("aborted late upload reappeared")
			}
			if len(s.uploads) != p[0]-1 {
				t.Fatal("suffix replay session count", len(s.uploads))
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep", e, q.Issues)
			}
			t.Logf("nsupload814 same_generation_bytes=%d reopened_sessions=%d exact late replacement and abort", len(ba), len(s.uploads))
		})
	}
}
