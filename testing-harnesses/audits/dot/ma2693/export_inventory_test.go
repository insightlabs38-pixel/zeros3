package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"reflect"
	"testing"
)

var ma2693Plan bundleSnapshotPlan

func ma2693Inputs(tb testing.TB, packed bool) (*Store, snapshotDescriptorV1) {
	tb.Helper()
	s, refs := ma2687Store(tb, packed)
	d := snapshotDescriptorV1{}
	for _, r := range refs {
		d.Entries = append(d.Entries, snapshotEntryV1{ManifestUUID: r.uuid, ManifestSHA256: fmt.Sprintf("%x", r.sha)})
	}
	return s, d
}
func TestMA2693ExactSnapshotExportPlanningAndWire(t *testing.T) {
	for _, pack := range []bool{true, false} {
		t.Run(fmt.Sprintf("packed=%t", pack), func(t *testing.T) {
			s, d := ma2693Inputs(t, pack)
			a, e := s.ma2693OldPlan(d, nil)
			if e != nil {
				t.Fatal(e)
			}
			b, e := s.planBundleSnapshotFrame(d, nil)
			if e != nil || !reflect.DeepEqual(a, b) {
				t.Fatal("different export inventory", e)
			}
			var x, y bytes.Buffer
			e = s.ma2693OldEmit(&x, a.refs)
			if e != nil {
				t.Fatal(e)
			}
			e = s.writeBundleManifestRecords(&y, b.refs)
			if e != nil || !bytes.Equal(x.Bytes(), y.Bytes()) {
				t.Fatal("different export section", e)
			}
			t.Logf("MA2693 packed=%t refs=%d occurrences=%d records=%d section=%d exact", pack, len(a.refs), a.occurrences, len(a.plan), x.Len())
		})
	}
}

var ma2693Sum []byte

func BenchmarkMA2693ExportPlannerAndWriter(b *testing.B) {
	for _, pack := range []bool{true, false} {
		s, d := ma2693Inputs(b, pack)
		for _, v := range []struct {
			name string
			plan func(snapshotDescriptorV1, []byte) (bundleSnapshotPlan, error)
			emit func(io.Writer, []bundleManifestRef) error
		}{{"previous", s.ma2693OldPlan, s.ma2693OldEmit}, {"typed", s.planBundleSnapshotFrame, s.writeBundleManifestRecords}} {
			b.Run(fmt.Sprintf("%t/%s", pack, v.name), func(b *testing.B) {
				var h hash.Hash = sha256.New()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					h.Reset()
					p, e := v.plan(d, nil)
					if e != nil {
						b.Fatal(e)
					}
					if e = v.emit(h, p.refs); e != nil {
						b.Fatal(e)
					}
					ma2693Plan = p
					ma2693Sum = h.Sum(ma2693Sum[:0])
				}
			})
		}
	}
}
