package main

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func ma3249Fixture(t testing.TB, n, nmatch int) *Store {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e := s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e := s.CreateBucket("other"); e != nil {
		t.Fatal(e)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range n {
		b := "other"
		if i < nmatch {
			b = "b"
		}
		id := fmt.Sprintf("id-%08d", i)
		s.uploads[id] = &multipartUpload{bucket: b, key: fmt.Sprintf("grp/猫<&/%06d", i/4), uploadID: id, createdAt: time.Unix(int64(1700000000+i), 0).UTC()}
	}
	s.uploads["empty-key-test"] = &multipartUpload{bucket: "b", uploadID: "empty-key-test"}
	return s
}
func TestMA3249ReserveExact(t *testing.T) {
	defer ma3235Fast.Store(false)
	defer ma3249Reserve.Store(false)
	ma3235Fast.Store(true)
	for _, match := range []int{0, 32, 4096, 16384, 32768} {
		s := ma3249Fixture(t, 32768, match)
		for _, x := range [][4]string{{"b", "", "", ""}, {"other", "", "", ""}, {"b", "gr", "", ""}, {"b", "", "/", ""}, {"b", "", "", "grp/猫<&/000001"}, {"absent", "", "", ""}} {
			for _, limit := range []int{0, 32, 1000, 1001} {
				ma3249Reserve.Store(false)
				a, ae := s.ListMultipartUploads(x[0], x[1], x[2], x[3], "id-00000004", limit)
				ma3249Reserve.Store(true)
				b, be := s.ListMultipartUploads(x[0], x[1], x[2], x[3], "id-00000004", limit)
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(ae, be) {
					t.Fatalf("not exact %d %v %d", match, x, limit)
				}
			}
		}
		t.Logf("MA3249 exact density=%d pages=24", match)
	}
}

var ma3249Page listMultipartUploadsPage

func BenchmarkMA3249ReserveDensity(b *testing.B) {
	ma3235Fast.Store(true)
	defer ma3235Fast.Store(false)
	defer ma3249Reserve.Store(false)
	for _, density := range []int{512, 4096, 32768, 57344, 65536} {
		s := ma3249Fixture(b, 65536, density)
		for arm := range 3 {
			b.Run(fmt.Sprintf("%d/arm%d", density, arm), func(b *testing.B) {
				ma3249Reserve.Store(arm == 1)
				b.ReportAllocs()
				for range b.N {
					var e error
					ma3249Page, e = s.ListMultipartUploads("b", "", "", "", "", 32)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
