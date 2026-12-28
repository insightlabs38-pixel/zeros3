package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeParquetBloomRetainedRoots3277(t *testing.T) {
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
	var oracle []struct {
		File    string
		Queries []struct {
			Text, Hash string
			Block      uint32
			May        bool
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3251/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &oracle))
	var vals [][]byte
	var want []struct {
		Text, Hash string
		Block      uint32
		May        bool
	}
	for _, q := range oracle {
		if q.File == "data_index_bloom_encoding_stats.parquet" {
			want = q.Queries[:32]
			for _, z := range want {
				vals = append(vals, []byte(z.Text))
			}
		}
	}
	if len(vals) != 32 {
		t.Fatal("actual oracle")
	}
	lim := ParquetBloomLimits{MaxSourceBytes: 64 << 20, MaxWireBytes: 64 << 20, MaxFooterBytes: 64 << 20, MaxFilterBytes: 64 << 20, MaxQueryBytes: 64 << 20, MaxHeaderBytes: 65536, MaxQueries: 100000, MaxRowGroups: 10000, MaxColumns: 1000, MaxChunks: 10000}
	ctx := context.Background()
	for _, src := range []ComposeSource{{Snapshot: id, Key: "data.parquet"}, {Volume: v.Volume, Generation: v.Gen, Commitment: fmt.Sprintf("%x", v.Commitment())}} {
		r, e := s.ProbeParquetProducerBloom(ctx, src, []ParquetBloomRequest{{RowGroup: 0, Column: 0, Values: vals}}, lim)
		must(e)
		if len(r.Columns) != 1 || len(r.Columns[0].Probes) != len(want) {
			t.Fatal("retained bloom receipt", r)
		}
		if src.Snapshot != "" && (r.Source.Version == "" || r.Source.SHA256 != sha(b)) || src.Volume != "" && (r.Source.Generation != v.Gen || r.Source.Commitment != src.Commitment) {
			t.Fatal("retained source identity", r.Source)
		}
		for i, x := range r.Columns[0].Probes {
			q := want[i]
			if fmt.Sprintf("%016x", x.Hash) != q.Hash || x.Block != q.Block || x.ProducerMayContain != q.May {
				t.Fatal("retained source probe", i, x, q)
			}
		}
	}

	rep, e := s.Verify(true)
	must(e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
}
