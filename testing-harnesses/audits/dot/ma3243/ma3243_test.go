package main

import (
	"fmt"
	"reflect"
	"testing"
)

func ma3243Data(t testing.TB, s *Store, count, width int) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, b := range []string{"b", "other", "empty"} {
		must(s.CreateBucket(b))
	}
	for j := 0; j < count; j++ {
		bucket := "b"
		if j%5 == 0 {
			bucket = "other"
		}
		key := fmt.Sprintf("p/k%04d", j)
		for i := 0; i < 4; i++ {
			_, e := s.PutObject(bucket, key, []byte(fmt.Sprintf("version-%d-%d", j%7, i)), "application/octet-stream", nil)
			must(e)
		}
		id, e := s.CreateMultipartUpload(bucket, key, "application/octet-stream", nil)
		must(e)
		if j%7 == 0 {
			continue
		}
		for i := 1; i <= width; i++ {
			_, e = s.UploadPart(bucket, key, id, i, []byte(fmt.Sprintf("part-%d-%d", j%7, i%5)))
			must(e)
		}
		_, e = s.UploadPart(bucket, key, id, 1, []byte("last replacement metadata"))
		must(e)
	}
}
func TestMA3243ExactStatsScope(t *testing.T) {
	defer ma3243Fast.Store(false)
	p := t.TempDir()
	w, e := OpenStore(p)
	mustOK(t, e)
	defer w.Close()
	ma3243Data(t, w, 28, 6)
	r, e := OpenStoreShared(p)
	mustOK(t, e)
	defer r.Close()
	// The earlier open's exact inventory must not be silently refreshed by
	// the optimization, even while the owner advances the underlying journal.
	_, e = w.PutObject("b", "owner-only", []byte("new after reader open"), "application/octet-stream", nil)
	mustOK(t, e)
	compare := func(s *Store) {
		t.Helper()
		for _, scope := range []statsScope{{}, {bucket: "b"}, {bucket: "b", prefix: "p/k00"}, {bucket: "b", key: "p/k0001"}, {bucket: "other"}, {bucket: "empty"}, {bucket: "absent"}} {
			ma3243Fast.Store(false)
			a, e := s.computeStats(scope)
			mustOK(t, e)
			ma3243Fast.Store(true)
			b, e := s.computeStats(scope)
			mustOK(t, e)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("Stats scope %+v changed\nold=%+v\nnew=%+v", scope, a, b)
			}
			if scope.bucket == "" && (a.HistoricalVersionCount == 0 || a.ActiveMultipartUploadCount != 28 || a.ActiveMultipartLogicalBytes == 0) {
				t.Fatal("fixture did not exercise scalar observers")
			}
		}
	}
	compare(r)
	compare(w)
	t.Log("MA3243 exact scope=7 each shared/owner fallback")
}

var ma3243Sink StatsResult

func BenchmarkMA3243FullStats(b *testing.B) {
	for _, dims := range [][2]int{{64, 4}, {128, 16}} {
		p := b.TempDir()
		w, e := OpenStore(p)
		if e != nil {
			b.Fatal(e)
		}
		ma3243Data(b, w, dims[0], dims[1])
		if e = w.Close(); e != nil {
			b.Fatal(e)
		}
		s, e := OpenStoreShared(p)
		if e != nil {
			b.Fatal(e)
		}
		b.Cleanup(func() { s.Close() })
		for arm := 0; arm < 3; arm++ {
			b.Run(fmt.Sprintf("%d-%d/arm%d", dims[0], dims[1], arm), func(b *testing.B) {
				ma3243Fast.Store(arm == 1)
				b.Cleanup(func() { ma3243Fast.Store(false) })
				scope := statsScope{bucket: "b", prefix: "p/"}
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var e error
					ma3243Sink, e = s.computeStats(scope)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
