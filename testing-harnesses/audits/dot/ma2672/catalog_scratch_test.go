package main

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func ma2672Fixture(tb testing.TB, paged bool, snapshots int) *Store {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("b"); e != nil {
		tb.Fatal(e)
	}
	if paged {
		if e = s.enableSnapshotPages(); e != nil {
			tb.Fatal(e)
		}
	}
	for i := range 320 {
		k := fmt.Sprintf("catalog/%06d", i)
		if _, e = s.PutObject("b", k, []byte(k), "application/octet-stream", nil); e != nil {
			tb.Fatal(e)
		}
	}
	entries, e := s.captureSnapshotEntries("b", "catalog")
	if e != nil {
		tb.Fatal(e)
	}
	for i := range snapshots {
		stamp := time.Unix(1750000000+int64(i), 0).UTC()
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: stamp, SourceBucket: "b", SourcePrefix: "catalog", Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			tb.Fatal(e)
		}
	}
	if xs, issues := s.scanSnapshotCatalog(func(string) bool { return false }, nil); len(xs) != snapshots || len(issues) != 0 {
		tb.Fatalf("failed to warm catalog: %d %v", len(xs), issues)
	}
	return s
}

func TestMA2672CatalogScratchMatchesStock(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s := ma2672Fixture(t, paged, 12)
			var gotPages, wantPages [][32]byte
			full := func(string) bool { return false }
			a, ae := s.ma2672StockscanSnapshotCatalog(full, func(h [32]byte) { wantPages = append(wantPages, h) })
			b, be := s.scanSnapshotCatalog(full, func(h [32]byte) { gotPages = append(gotPages, h) })
			if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(ae, be) || !reflect.DeepEqual(wantPages, gotPages) || len(a) != 12 || paged && len(gotPages) == 0 {
				t.Fatal("memo, errors, or referenced page stream changed")
			}
			t.Logf("MA2672 paged=%v snapshots=%d exact_page_callbacks=%d", paged, len(a), len(gotPages))
		})
	}
}

var ma2672CatalogSink []snapshotCatalogEntry

func BenchmarkMA2672WarmCatalog(b *testing.B) {
	for _, paged := range []bool{false, true} {
		for _, n := range []int{12, 48} {
			s := ma2672Fixture(b, paged, n)
			for _, a := range []struct {
				name string
				fn   func(func(string) bool, func([32]byte)) ([]snapshotCatalogEntry, []VerifyIssue)
			}{
				{"stock", s.ma2672StockscanSnapshotCatalog}, {"scratch", s.scanSnapshotCatalog},
			} {
				b.Run(fmt.Sprintf("%t/%d/%s", paged, n, a.name), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						x, issues := a.fn(func(string) bool { return false }, nil)
						if len(x) != n || len(issues) != 0 {
							b.Fatal("catalog changed", len(x), issues)
						}
						ma2672CatalogSink = x
					}
				})
			}
		}
	}
}
