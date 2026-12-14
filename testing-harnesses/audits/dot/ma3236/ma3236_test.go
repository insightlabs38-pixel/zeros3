package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func ma3236Data(t testing.TB, s *Store, n int) {
	t.Helper()
	for _, bucket := range []string{"b", "other", "empty"} {
		if e := s.CreateBucket(bucket); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < n; i++ {
		bucket := "b"
		if i%3 == 0 {
			bucket = "other"
		}
		body := []byte(fmt.Sprintf("common content %d", i%23))
		if _, e := s.PutObject(bucket, fmt.Sprintf("p/k%05d", i), body, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 5; i++ {
		if _, e := s.PutObject("b", "history", []byte(fmt.Sprintf("known version %d", i)), "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	id, e := s.CreateMultipartUpload("b", "p/active", "application/octet-stream", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.UploadPart("b", "p/active", id, 1, []byte("still pending")); e != nil {
		t.Fatal(e)
	}
}
func TestMA3236CompleteStats(t *testing.T) {
	defer ma3236Fast.Store(false)
	dir := t.TempDir()
	s := b3Store(t, dir, true)
	ma3236Data(t, s, 270)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	ro, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer ro.Close()
	for _, sel := range []statsScope{{}, {bucket: "empty"}, {bucket: "absent"}, {bucket: "b"}, {bucket: "b", prefix: "p/"}, {bucket: "b", key: "history"}, {bucket: "other", key: "p/k00000"}} {
		ma3236Fast.Store(false)
		want, e := ro.computeStats(sel)
		mustOK(t, e)
		ma3236Fast.Store(true)
		got, e := ro.computeStats(sel)
		mustOK(t, e)
		if !reflect.DeepEqual(want, got) {
			t.Fatalf("stats changed at %+v\nold=%+v\nnew=%+v", sel, want, got)
		}
		if sel.bucket == "" && (got.BucketCount != 3 || got.HistoricalVersionCount < 2 || got.ActiveMultipartUploadCount != 1) {
			t.Fatal("fixture failed to exercise complete Stats")
		}
		if sel.bucket == "empty" && (got.BucketCount != 1 || got.CurrentObjectCount != 0) {
			t.Fatal("empty bucket vanished")
		}
	}
	t.Log("MA3236 complete exact Stats scopes=7")
}
func TestMA3236LateNamespaceDamage(t *testing.T) {
	defer ma3236Fast.Store(false)
	root := t.TempDir()
	a := b3Store(t, root, true)
	ma3236Data(t, a, 1500)
	mustOK(t, a.nsConsolidate(true))
	mustOK(t, a.Close())
	for _, fast := range []bool{false, true} {
		q := fb01Copy(t, root)
		s := b3Store(t, q, true)
		s.ns.cache = newNSPageCache()
		s.ns.gen.cache = s.ns.cache
		f, e := os.OpenFile(filepath.Join(q, "journal", nsGenName), os.O_WRONLY, 0)
		mustOK(t, e)
		_, e = f.WriteAt([]byte{0xA5, 0x5A}, int64(s.ns.obj.dir.Off[3])+20)
		mustOK(t, e)
		mustOK(t, f.Close())
		ma3236Fast.Store(fast)
		v, e := s.computeStats(statsScope{bucket: "b"})
		if !errors.Is(e, errNSCorrupt) || !reflect.DeepEqual(v, StatsResult{}) {
			t.Fatalf("partial Stats after namespace damage fast=%v err=%v", fast, e)
		}
		mustOK(t, s.Close())
	}
	t.Log("MA3236 exact late namespace failure without partial report")
}

var ma3236Sink StatsResult

func BenchmarkMA3236FullStats(b *testing.B) {
	for _, n := range []int{256, 2048} {
		root := b.TempDir()
		s, openErr := openStore(root, true, true)
		if openErr != nil {
			b.Fatal(openErr)
		}
		s.ns.auto = false
		ma3236Data(b, s, n)
		if e := s.nsConsolidate(true); e != nil {
			b.Fatal(e)
		}
		if e := s.Close(); e != nil {
			b.Fatal(e)
		}
		ro, e := OpenStoreShared(root)
		if e != nil {
			b.Fatal(e)
		}
		b.Cleanup(func() { ro.Close() })
		for arm := range 3 {
			b.Run(fmt.Sprintf("%d/arm%d", n, arm), func(b *testing.B) {
				ma3236Fast.Store(arm == 1)
				b.Cleanup(func() { ma3236Fast.Store(false) })
				sel := statsScope{bucket: "b", prefix: "p/"}
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var e error
					ma3236Sink, e = ro.computeStats(sel)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
