package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func ma2679Input(tb testing.TB, compressed bool) ([]byte, BundleStats) {
	tb.Helper()
	archive, e := os.ReadFile(os.Getenv("MA2679_CMAKE"))
	if e != nil {
		tb.Fatal(e)
	}
	text, e := os.ReadFile(os.Getenv("MA2679_SOURCE"))
	if e != nil {
		tb.Fatal(e)
	}
	src, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	defer src.Close()
	if e = src.CreateBucket("b"); e != nil {
		tb.Fatal(e)
	}
	for _, x := range []struct {
		name    string
		content []byte
	}{{"release.tar.gz", archive}, {"engine.go", text}} {
		if _, e = src.PutObject("b", x.name, x.content, "application/octet-stream", nil); e != nil {
			tb.Fatal(e)
		}
	}
	entries, e := src.captureSnapshotEntries("b", "")
	if e != nil {
		tb.Fatal(e)
	}
	id := newUUIDv7()
	if e = src.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
		tb.Fatal(e)
	}
	var out bytes.Buffer
	st, e := src.exportBundle(id, &out, compressed)
	if e != nil {
		tb.Fatal(e)
	}
	return out.Bytes(), st
}

func TestMA2679BundleProofCopiesStayExactOnHealthyReuse(t *testing.T) {
	for _, packed := range []bool{false, true} {
		t.Run(fmt.Sprint(packed), func(t *testing.T) {
			raw, expect := ma2679Input(t, packed)
			root := t.TempDir()
			if packed {
				root = df90CompressedLevelStore(t)
			}
			dst, e := OpenStore(root)
			mustOK(t, e)
			defer dst.Close()
			initial, e := dst.importBundle(bytes.NewReader(raw))
			mustOK(t, e)
			if initial.ChunksImported != expect.UniqueChunks {
				t.Fatal("fixture did not import all expected chunks")
			}
			old, e := dst.ma2679StockImport(bytes.NewReader(raw))
			mustOK(t, e)
			got, e := dst.importBundle(bytes.NewReader(raw))
			mustOK(t, e)
			if !reflect.DeepEqual(old, got) || got.ChunksReused != expect.UniqueChunks || got.ChunksRepaired != 0 || got.ChunksImported != 0 || !got.SnapshotReused {
				t.Fatalf("reused results differ: stock=%+v pool=%+v", old, got)
			}
			verify, e := dst.Verify(true)
			mustOK(t, e)
			if !verify.OK() {
				t.Fatal("destination no longer deep verifies")
			}
			t.Logf("MA2679 packed=%t records_reused=%d exact_summary=true", packed, got.ChunksReused)
		})
	}
}

func BenchmarkMA2679VerifiedReplay(b *testing.B) {
	for _, compressed := range []bool{false, true} {
		raw, expect := ma2679Input(b, compressed)
		dst, e := OpenStore(b.TempDir())
		if e != nil {
			b.Fatal(e)
		}
		b.Cleanup(func() { dst.Close() })
		st, e := dst.importBundle(bytes.NewReader(raw))
		if e != nil || st.ChunksImported != expect.UniqueChunks {
			b.Fatal(e, st)
		}
		for _, v := range []struct {
			name string
			fn   func(io.Reader) (BundleImportResult, error)
		}{
			{"clone", dst.ma2679StockImport}, {"pool", dst.importBundle},
		} {
			b.Run(fmt.Sprintf("compressed=%t/%s", compressed, v.name), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for i := 0; i < b.N; i++ {
					x, e := v.fn(bytes.NewReader(raw))
					if e != nil || x.ChunksReused != expect.UniqueChunks || !x.SnapshotReused {
						b.Fatal(e, x)
					}
				}
			})
		}
	}
}
