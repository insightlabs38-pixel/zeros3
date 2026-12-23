package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogVolume198Object(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{4097, 4 << 20, 24 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			// Actual ordinary object with an independently checked native digest.
			done := s.beginOp()
			o, e := s.appendObject(appendRequest{bucket: "b", key: "source", off: 0, size: int64(size), id: "root", contentType: "application/octet-stream"}, bytes.NewReader(raw[:size]))
			done()
			if e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			v, e := s.VolumeImportObject("b", "source", VolumeGeometry{})
			if e != nil || v.Size != int64(size) || v.Gen != 1 {
				t.Fatal(v, e)
			}
			wall := time.Since(at)
			count, e := s.Volumes()
			if e != nil || len(count) != 1 {
				t.Fatal(count, e)
			}
			if _, e = s.VolumeImportObject("b", "missing", VolumeGeometry{}); e == nil {
				t.Fatal("missing source accepted")
			}
			sentinel := errors.New("controlled source verification refusal")
			if _, e = s.volumeImport(bytes.NewReader(raw[:size]), int64(size), VolumeGeometry{}, func() error { return sentinel }); !errors.Is(e, sentinel) {
				t.Fatal("proof failure", e)
			}
			count, e = s.Volumes()
			if e != nil || len(count) != 1 {
				t.Fatal("proof failure published", count, e)
			}

			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.VolumeOpenReader(v.Volume, v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			got := make([]byte, size)
			n, e := r.ReadAt(got, 0)
			r.Close()
			if e != nil || n != size || !bytes.Equal(got, raw[:size]) {
				t.Fatal("imported body", n, e)
			}
			// Mutate the imported volume and publish it through the existing inverse API.
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			patch := raw[size : size+1024]
			atOff := size / 2
			if n, e = w.WriteAt(patch, int64(atOff)); e != nil || n != len(patch) {
				t.Fatal(n, e)
			}
			changed, e := w.Commit()
			w.Close()
			if e != nil {
				t.Fatal(e)
			}
			exported, e := s.VolumeExportObject(changed.Volume, changed.Gen, "b", "exported")
			if e != nil {
				t.Fatal(e)
			}
			expected := bytes.Clone(raw[:size])
			copy(expected[atOff:], patch)
			_, m, e := s.headServed("b", "exported")
			if e != nil {
				t.Fatal(e)
			}
			out, e := s.readServedRange(m, 0, int64(size))
			if e != nil || !bytes.Equal(out, expected) {
				t.Fatal("exported body", e)
			}
			old, m, e := s.headServed("b", "source")
			if e != nil || old.manifestSHA256 != o.manifestSHA256 {
				t.Fatal("source identity changed", e)
			}
			out, e = s.readServedRange(m, 0, int64(size))
			if e != nil || !bytes.Equal(out, raw[:size]) {
				t.Fatal("source bytes", e)
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
			t.Logf("size=%d import_wall=%s new_volume=%s exported_object=%x source_sha=%x", size, wall, v.Volume, exported.manifestSHA256, sha256.Sum256(out))
		})
	}
}
func TestBacklogVolume198Fixture(t *testing.T) {
	dir := os.Getenv("ZEROS3_VOL198_FIXTURE")
	if dir == "" {
		t.Skip("CLI fixture path absent")
	}
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	done := s.beginOp()
	_, e = s.appendObject(appendRequest{bucket: "b", key: "source", off: 0, size: 1 << 20, id: "fixture"}, bytes.NewReader(raw[:1<<20]))
	done()
	if e != nil {
		t.Fatal(e)
	}
}

func TestBacklogVolume198ConcurrentSource(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const size = 8 << 20
	old, newer := raw[:size], raw[size:2*size]
	for rep := range 3 {
		t.Run(fmt.Sprint(rep), func(t *testing.T) {
			s, e := openStoreWith(t.TempDir(), true, nsCheckpointDefault(), true)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			put := func(q []byte) error {
				done := s.beginOp()
				defer done()
				ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
				if e != nil {
					return e
				}
				_, e = s.commitIngested("b", "source", ing, "application/octet-stream", nil, putCondition{})
				return e
			}
			if e = put(old); e != nil {
				t.Fatal(e)
			}
			type result struct {
				v *VolumeRoot
				e error
			}
			ch := make(chan result, 1)
			start := make(chan struct{})
			go func() { <-start; v, e := s.VolumeImportObject("b", "source", VolumeGeometry{}); ch <- result{v, e} }()
			close(start)
			if e = put(newer); e != nil {
				t.Fatal(e)
			}
			// Retire ordinary old object history while the independent import may
			// still be reading its captured source. Native GC/reader epochs decide
			// when blocks can physically retire.
			keep := 0
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "source", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&plan); e != nil {
				t.Fatal(e)
			}
			rep, e := s.maintainOnline(context.Background(), MaintOptions{GC: true})
			if e != nil || !rep.LiveSetOK {
				t.Fatal(e, rep.Issues)
			}
			res := <-ch
			if res.e != nil {
				t.Fatal("captured object import", res.e)
			}
			r, e := s.VolumeOpenReader(res.v.Volume, res.v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			got := make([]byte, size)
			n, e := r.ReadAt(got, 0)
			r.Close()
			if e != nil || n != size || (!bytes.Equal(got, old) && !bytes.Equal(got, newer)) {
				t.Fatal("mixed object import", e)
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
		})
	}
}
