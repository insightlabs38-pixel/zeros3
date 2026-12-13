package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type ma2668ReadFunc func(io.Reader, bundleSink) (BundleStats, error)

func ma2668Bundle(b testing.TB, press bool, wide bool) ([]byte, BundleStats) {
	b.Helper()
	archive, err := os.ReadFile(os.Getenv("MA2668_CMAKE"))
	if err != nil {
		b.Fatal(err)
	}
	text, err := os.ReadFile(os.Getenv("MA2668_SOURCE"))
	if err != nil {
		b.Fatal(err)
	}
	dir := b.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	if e := store.CreateBucket("b"); e != nil {
		b.Fatal(e)
	}
	if _, e := store.PutObject("b", "release.tar.gz", archive, "application/gzip", nil); e != nil {
		b.Fatal(e)
	}
	if _, e := store.PutObject("b", "engine.go", text, "text/plain", nil); e != nil {
		b.Fatal(e)
	}
	if wide {
		for i := range 384 {
			if _, e := store.PutObject("b", fmt.Sprintf("tiny/%04d", i), genRandomBytes(int64(266800+i), 2048), "application/octet-stream", nil); e != nil {
				b.Fatal(e)
			}
		}
	}
	entries, err := store.captureSnapshotEntries("b", "")
	if err != nil {
		b.Fatal(err)
	}
	id := newUUIDv7()
	if e := store.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
		b.Fatal(e)
	}
	var out bytes.Buffer
	ex, err := store.exportBundle(id, &out, press)
	if err != nil {
		b.Fatal(err)
	}
	if ex.RawRecords == 0 || press && ex.CompressedRecords == 0 || !press && ex.CompressedRecords != 0 {
		b.Fatalf("wrong coding mix: %+v", ex)
	}
	return out.Bytes(), ex
}

func ma2668Readers() []struct {
	name string
	fn   ma2668ReadFunc
} {
	return []struct {
		name string
		fn   ma2668ReadFunc
	}{
		{"stock", ma2668StockreadBundle}, {"rawScratch", ma2668RawreadBundle}, {"lazyLabels", ma2668LabelsreadBundle}, {"both", readBundle}}
}

func TestMA2668ExactBundleRecordsAcrossReaderVariants(t *testing.T) {
	for _, press := range []bool{false, true} {
		t.Run(fmt.Sprint(press), func(t *testing.T) {
			raw, ex := ma2668Bundle(t, press, false)
			var wantSums [][32]byte
			var wantStats BundleStats
			for i, arm := range ma2668Readers() {
				var sums [][32]byte
				sum := sha256.New()
				stats, e := arm.fn(bytes.NewReader(raw), bundleSink{record: func(d [32]byte, data, wire []byte, codec byte) error {
					if sha256.Sum256(data) != d {
						t.Fatal("reader delivered mismatched bytes")
					}
					sum.Write([]byte{codec})
					sum.Write(wire)
					sums = append(sums, d)
					return nil
				}})
				mustOK(t, e)
				copyStats := stats
				if len(sums) != int(ex.UniqueChunks) || stats.RawRecords != ex.RawRecords || stats.CompressedRecords != ex.CompressedRecords {
					t.Fatalf("%s: report counts differ", arm.name)
				}
				t.Logf("MA2668 codec=%v arm=%s exact_records=%d logical=%d wire_sum=%x", press, arm.name, len(sums), stats.UniqueLogicalBytes, sum.Sum(nil))
				if i == 0 {
					wantSums, wantStats = sums, copyStats
				} else if !reflect.DeepEqual(sums, wantSums) || !reflect.DeepEqual(copyStats, wantStats) {
					t.Fatalf("%s reported another plan", arm.name)
				}
			}
		})
	}
}

func BenchmarkMA2668VerifiedRead(b *testing.B) {
	for _, m := range []struct {
		name        string
		press, wide bool
	}{{"raw", false, false}, {"mixed", true, false}, {"many", true, true}} {
		raw, ex := ma2668Bundle(b, m.press, m.wide)
		for _, arm := range ma2668Readers() {
			b.Run(m.name+"/"+arm.name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				b.ReportMetric(float64(ex.UniqueChunks), "records")
				for i := 0; i < b.N; i++ {
					s, e := arm.fn(bytes.NewReader(raw), bundleSink{})
					if e != nil || s.UniqueChunks != ex.UniqueChunks {
						b.Fatal(e, s.UniqueChunks)
					}
				}
			})
		}
	}
}
