package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func ma2690Snapshots(t testing.TB) (*Store, []string) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("other"); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(os.Getenv("MA2690_CURL"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	type file struct {
		key     string
		payload []byte
	}
	var rows []file
	for len(rows) < 180 {
		h, e := tr.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 16384 {
			continue
		}
		data, e := io.ReadAll(tr)
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, file{h.Name, data})
	}
	put := func(bucket string, r file) {
		t.Helper()
		if _, e = s.PutObject(bucket, r.key, r.payload, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	capture := func(bucket string) string {
		t.Helper()
		es, e := s.captureSnapshotEntries(bucket, "")
		if e != nil {
			t.Fatal(e)
		}
		id := newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: bucket, Entries: es}); e != nil {
			t.Fatal(e)
		}
		return id
	}
	for _, r := range rows[:90] {
		put("b", r)
	}
	base := capture("b")
	identical := capture("b")
	for _, r := range rows[90:110] {
		put("b", r)
	}
	mixed := capture("b")
	for _, r := range rows[110:] {
		put("other", r)
	}
	return s, []string{base, identical, mixed, capture("other")}
}

func TestMA2690DeltaExportExact(t *testing.T) {
	s, ids := ma2690Snapshots(t)
	for _, p := range []struct {
		name string
		a, b string
	}{{"self", ids[0], ids[0]}, {"no-new-records", ids[0], ids[1]}, {"partial", ids[0], ids[2]}, {"disjoint", ids[0], ids[3]}} {
		t.Run(p.name, func(t *testing.T) {
			for _, changes := range []bool{false, true} {
				for _, compress := range []bool{false, true} {
					var a, b bytes.Buffer
					ast, ae := s.ma2690StockExportDeltaMode(p.a, p.b, &a, compress, changes)
					bst, be := s.exportDeltaMode(p.a, p.b, &b, compress, changes)
					if (p.name == "self" || p.name == "no-new-records") && bst.PayloadChunks != 0 {
						t.Fatal("expected no payload", bst)
					}
					if ae != nil || be != nil || !bytes.Equal(a.Bytes(), b.Bytes()) || !reflect.DeepEqual(ast, bst) {
						t.Fatal(p.name, compress, changes, ae, be)
					}
					t.Logf("MA2690 %s changes=%v compress=%v payload=%d refs=%d bytes=%d exact", p.name, changes, compress, bst.PayloadChunks, bst.BaseReusedChunks, b.Len())
				}
			}
		})
	}
	x := bundleChunkDesc{sha: sha256.Sum256([]byte("record")), length: 2}
	y := x
	y.length = 3
	_, a := deltaCount([]bundleChunkDesc{x}, []bundleChunkDesc{y})
	_, _, b := deltaCountAndBits([]bundleChunkDesc{x}, []bundleChunkDesc{y})
	if a == nil || b == nil || a.Error() != b.Error() {
		t.Fatal(a, b)
	}
}

var ma2690Stats deltaCounts
var ma2690Bool []bool
var ma2690Bits []uint64

func BenchmarkMA2690DeltaClassify(b *testing.B) {
	const n = 1 << 19
	want := make([]bundleChunkDesc, n)
	for i := range want {
		binary.BigEndian.PutUint64(want[i].sha[:8], uint64(i)*2)
		want[i].length = 65536
	}
	for _, overlap := range []int{0, 50, 100} {
		base := append([]bundleChunkDesc(nil), want...)
		for i := range base {
			if i%100 >= overlap {
				base[i].sha[7] |= 1
			}
		}
		for _, one := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%t", overlap, one), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if one {
						ma2690Stats, ma2690Bits, _ = deltaCountAndBits(want, base)
						continue
					}
					ma2690Stats, _ = deltaCount(want, base)
					ret := make([]bool, len(want))
					k := 0
					if e := deltaClassify(want, base, func(_ bundleChunkDesc, in bool) error { ret[k] = in; k++; return nil }); e != nil {
						b.Fatal(e)
					}
					ma2690Bool = ret
				}
			})
		}
	}
}
