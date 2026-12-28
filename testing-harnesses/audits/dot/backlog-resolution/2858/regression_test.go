package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func (s *Store) planBundleSnapshotStock2858(d snapshotDescriptorV1, frame []byte) (bundleSnapshotPlan, error) {
	sp := bundleSnapshotPlan{d: d, frame: frame}
	var err error
	if len(sp.frame) > maxBundleDescriptor {
		return sp, bundleErr("snapshot descriptor of %d bytes is too large for a bundle", len(sp.frame))
	}
	if sp.refs, err = bundleManifestRefs(sp.d); err != nil {
		return sp, err
	}
	for refs := sp.refs; len(refs) > 0; { // read side by side, in order otherwise
		n := min(len(refs), 1024)
		parts := make([][]bundleChunkDesc, n)
		if err := exportWorkers(n, func(i int, _ []byte) error {
			_, m, err := s.readBundleManifest(refs[i])
			if err == nil {
				parts[i], err = appendManifestChunks(nil, m)
			}
			return err
		}); err != nil {
			return sp, err
		}
		sp.plan = append(sp.plan, slices.Concat(parts...)...)
		refs = refs[n:]
	}
	sp.occurrences = int64(len(sp.plan))
	if sp.plan, err = planBundleChunks(sp.plan); err != nil {
		return sp, err
	}
	for _, c := range sp.plan {
		sp.uniqueBytes += int64(c.length)
	}
	return sp, nil
}

func (s *Store) exportBundleStock2858(id string, w io.Writer, compress bool, limit ...int) (BundleStats, error) {
	d0, frame0, err := s.readSnapshotFrame(id)
	if err != nil {
		return BundleStats{}, err
	}
	sp, err := s.planBundleSnapshotStock2858(d0, frame0)
	if err != nil {
		return BundleStats{}, err
	}
	d, frame, refs, plan, uniqueBytes := sp.d, sp.frame, sp.refs, sp.plan, sp.uniqueBytes

	st := bundleDescriptorStats(d, len(refs))
	st.Status, st.ChunkOccurrences, st.UniqueChunks, st.UniqueLogicalBytes = "exported", sp.occurrences, int64(len(plan)), uniqueBytes

	hw := &bundleHashWriter{w: w, h: sha256.New()}
	hdr := make([]byte, bundleHeaderSize)
	copy(hdr, bundleMagic)
	binary.BigEndian.PutUint16(hdr[8:], bundleFormatVersion)
	binary.BigEndian.PutUint32(hdr[12:], uint32(len(frame)))
	binary.BigEndian.PutUint32(hdr[16:], uint32(len(refs)))
	binary.BigEndian.PutUint64(hdr[20:], uint64(len(plan)))
	binary.BigEndian.PutUint64(hdr[28:], uint64(uniqueBytes))
	if _, err := hw.Write(hdr); err != nil {
		return BundleStats{}, err
	}
	if _, err := hw.Write(frame); err != nil {
		return BundleStats{}, err
	}
	if err := s.writeBundleManifestRecords(hw, refs); err != nil {
		return BundleStats{}, err
	}
	rec := make([]byte, bundleChunkHdr)
	err = s.codeBundleChunks(plan, func(int) bool { return true }, compress, func(i int, c *bundleCodedChunk) error {
		if err := writeBundleChunkRecord(hw, rec, plan[i], c.payload, c.codec); err != nil {
			return err
		}
		st.StoredPayloadBytes += int64(len(c.payload))
		if c.codec == bundleCodecDeflate {
			st.CompressedRecords++
		} else {
			st.RawRecords++
		}
		return nil
	}, limit...)
	if err != nil {
		return BundleStats{}, err
	}
	foot := make([]byte, 32)
	copy(foot, bundleFooterMagic)
	binary.BigEndian.PutUint64(foot[8:], uint64(st.StoredPayloadBytes))
	binary.BigEndian.PutUint64(foot[16:], uint64(st.RawRecords))
	binary.BigEndian.PutUint64(foot[24:], uint64(st.CompressedRecords))
	if _, err := hw.Write(foot); err != nil {
		return BundleStats{}, err
	}
	if _, err := w.Write(hw.h.Sum(nil)); err != nil {
		return BundleStats{}, err
	}
	st.BundleBytes = hw.n + sha256.Size
	st.finish()
	return st, nil
}

func TestBacklogNativeBundlePlanLifetime2858(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "base", raw, "application/octet-stream", nil)
	must(e)
	for i := 0; i < 768; i++ {
		_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "fixture", SrcKey: "base", DstBucket: "fixture", DstKey: fmt.Sprintf("alias/%04d", i), Directive: metadataDirectiveCopy})
		must(e)
	}
	id := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	d, frame, e := s.readSnapshotFrame(id)
	must(e)
	stock, e := s.planBundleSnapshotStock2858(d, frame)
	must(e)
	got, e := s.planBundleSnapshotFrame(d, frame)
	must(e)
	if !slices.Equal(got.plan, stock.plan) || !slices.Equal(got.refs, stock.refs) || got.occurrences != stock.occurrences || got.uniqueBytes != stock.uniqueBytes || !bytes.Equal(got.frame, stock.frame) {
		t.Fatal("exact native planning difference")
	}
	if cap(stock.plan)-len(stock.plan) < (1<<20)/36 || cap(got.plan) > 2*len(got.plan) {
		t.Fatal("actual large shared plan not compacted", len(stock.plan), cap(stock.plan), cap(got.plan))
	}
	t.Logf("native alias catalogue refs=%d occ=%d unique=%d stock backing bytes=%d candidate backing bytes=%d", len(got.refs), got.occurrences, len(got.plan), 36*cap(stock.plan), 36*cap(got.plan))
	// Match complete old and new wire bytes, not just digest plan, via
	// independently extracted exact original export function.
	for _, compressed := range []bool{false, true} {
		a, b := sha256.New(), sha256.New()
		want, e := s.exportBundleStock2858(id, a, compressed)
		must(e)
		result, e := s.exportBundle(id, b, compressed)
		must(e)
		if !bytes.Equal(a.Sum(nil), b.Sum(nil)) || !reflect.DeepEqual(want, result) {
			t.Fatal("native full export wire mismatch", compressed, want, result)
		}
		t.Logf("actual exact old/new wire compress=%v bytes=%d sha=%x", compressed, result.BundleBytes, b.Sum(nil))
	}
	// Verify the actual portable current bundle through native reader.
	f, e := os.CreateTemp(t.TempDir(), "bundle-*.zsb")
	must(e)
	_, e = s.exportBundle(id, f, false)
	must(e)
	_, e = f.Seek(0, io.SeekStart)
	must(e)
	r, e := readBundle(f, bundleSink{})
	must(e)
	must(f.Close())
	if r.UniqueChunks != int64(len(got.plan)) {
		t.Fatal("native portable roundtrip")
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			arm := (i + j) % 2
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			at := time.Now()
			var p bundleSnapshotPlan
			if arm == 0 {
				p, e = s.planBundleSnapshotStock2858(d, frame)
			} else {
				p, e = s.planBundleSnapshotFrame(d, frame)
			}
			must(e)
			elapsed := time.Since(at)
			runtime.ReadMemStats(&m1)
			runtime.KeepAlive(p)
			t.Logf("paired native plan arm=%d repeat=%d bytes=%d wall=%s retained cap=%d", arm, i, m1.TotalAlloc-m0.TotalAlloc, elapsed, 36*cap(p.plan))
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
