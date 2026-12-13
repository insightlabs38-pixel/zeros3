package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func ma2683ManifestFixture(b testing.TB) ([]byte, []bundleManifestRef) {
	b.Helper()
	f, e := os.Open(os.Getenv("MA2683_CURL"))
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		b.Fatal(e)
	}
	defer z.Close()
	t := tar.NewReader(z)
	st, e := OpenStore(b.TempDir())
	if e != nil {
		b.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		b.Fatal(e)
	}
	n := 0
	for n < 900 {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			b.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 64<<10 {
			continue
		}
		raw, e := io.ReadAll(t)
		if e != nil {
			b.Fatal(e)
		}
		if _, e = st.PutObject("b", h.Name, raw, "application/octet-stream", nil); e != nil {
			b.Fatal(e)
		}
		n++
	}
	wide, e := os.ReadFile(os.Getenv("MA2683_SOURCE"))
	if e != nil {
		b.Fatal(e)
	}
	if _, e = st.PutObject("b", "native-engine.go", wide, "application/octet-stream", nil); e != nil {
		b.Fatal(e)
	}
	rows, e := st.captureSnapshotEntries("b", "")
	if e != nil {
		b.Fatal(e)
	}
	id := newUUIDv7()
	if e = st.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: rows}); e != nil {
		b.Fatal(e)
	}
	p, e := st.planBundleSnapshot(id)
	if e != nil {
		b.Fatal(e)
	}
	var out bytes.Buffer
	if e = st.writeBundleManifestRecords(&out, p.refs); e != nil {
		b.Fatal(e)
	}
	return out.Bytes(), p.refs
}

type ma2683Reader func(io.Reader, []bundleManifestRef, func(string, []byte, [32]byte) error) ([]bundleChunkDesc, error)

func ma2683Stock(r io.Reader, refs []bundleManifestRef, emit func(string, []byte, [32]byte) error) ([]bundleChunkDesc, error) {
	return ma2683StockRead(r, refs, func(k string, b []byte) error { return emit(k, b, sha256.Sum256(b)) })
}

type ma2683Observed struct {
	k string
	d [32]byte
}

func TestMA2683OneManifestPassPreservesDescriptors(t *testing.T) {
	data, refs := ma2683ManifestFixture(t)
	var a, b []ma2683Observed
	old, e := ma2683Stock(bytes.NewReader(data), refs, func(k string, _ []byte, d [32]byte) error { a = append(a, ma2683Observed{k, d}); return nil })
	mustOK(t, e)
	new, e := readBundleManifests(bytes.NewReader(data), refs, func(k string, _ []byte, d [32]byte) error { b = append(b, ma2683Observed{k, d}); return nil })
	mustOK(t, e)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(old, new) || len(new) < len(refs) {
		t.Fatal("descriptor or manifest stream changed")
	}
	t.Logf("MA2683 manifests=%d chunk_occurrences=%d exact=true", len(refs), len(new))
}

var ma2683Sink []bundleChunkDesc

func BenchmarkMA2683ManifestRead(b *testing.B) {
	data, refs := ma2683ManifestFixture(b)
	for _, arm := range []struct {
		name string
		fn   ma2683Reader
	}{{"stock", ma2683Stock}, {"one-pass", readBundleManifests}} {
		b.Run(arm.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ReportMetric(float64(len(refs)), "manifests")
			for i := 0; i < b.N; i++ {
				count := 0
				got, e := arm.fn(bytes.NewReader(data), refs, func(string, []byte, [32]byte) error { count++; return nil })
				if e != nil || count != len(refs) {
					b.Fatal(fmt.Sprint(count), e)
				}
				ma2683Sink = got
			}
		})
	}
}
