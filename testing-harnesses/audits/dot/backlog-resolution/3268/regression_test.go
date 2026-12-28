package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeParquetProjectRetainedRoots3268(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", "zs-pq-bloom3249", "data_index_bloom_encoding_stats.parquet"))
	must(e)
	if sha(b) != "66d53151197819919343972c997837845503ce82665c9c4481c866ef57dde0eb" {
		t.Fatal("actual legacy source")
	}
	expected := "3d46588c3f2434ed5d6c71dea5c912b702104a5f11a72cc0dd7881c890ab27c0"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("snapshot"))
	_, e = s.PutObject("snapshot", "data.parquet", b, "application/octet-stream", nil)
	must(e)
	id := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "snapshot"}, s.publishSnapshotData)
	must(e)
	_, e = s.PutObject("snapshot", "data.parquet", []byte("replaced after committed snapshot"), "application/octet-stream", nil)
	must(e)
	v, e := s.VolumeCreate(int64(len(b)), VolumeGeometry{})
	must(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	must(e)
	_, e = w.WriteAt(b, 0)
	must(e)
	v, e = w.Commit()
	must(e)
	must(w.Close())
	w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
	must(e)
	_, e = w.WriteAt([]byte("replacement"), 0)
	must(e)
	_, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ParquetProjectionLimits{MaxSourceBytes: 64 << 20, MaxMetadataRead: 64 << 20, MaxOutputBytes: 64 << 20, MaxFooter: 64 << 20, MaxPageBytes: 64 << 20, MaxBloomBytes: 64 << 20, MaxRowGroups: 1000, MaxColumns: 1000, MaxChunks: 10000, MaxPages: 100000, MaxPageHeaderBytes: 65536}
	ctx := context.Background()
	for _, src := range []ComposeSource{{Snapshot: id, Key: "data.parquet"}, {Volume: v.Volume, Generation: v.Gen, Commitment: fmt.Sprintf("%x", v.Commitment())}} {
		r, e := s.FileTreeProjectParquetRowGroups(ctx, ComposeInto{Tree: "new", Path: "/projected.parquet", Create: true}, src, []int{0}, lim)
		must(e)
		if r.Rows != 14 || r.BloomFilters != 1 || r.Bytes != 1643 {
			t.Fatal("retained projection receipt", r)
		}
		if src.Snapshot != "" && (r.Source.Version == "" || r.Source.SHA256 != sha(b)) || src.Volume != "" && (r.Source.Generation != v.Gen || r.Source.Commitment != src.Commitment) {
			t.Fatal("retained source identity", r.Source)
		}
		rr, e := s.FileTreeOpenReader(r.Destination.Tree, r.Destination.Generation)
		must(e)
		f, e := rr.Open("/projected.parquet")
		must(e)
		out := make([]byte, r.Bytes)
		must(repPQreadFull(f, out, 0))
		must(rr.Close())
		if sha(out) != expected {
			t.Fatal("retained source bytes", src, sha(out))
		}
	}
	rep, e := s.Verify(true)
	must(e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
}
