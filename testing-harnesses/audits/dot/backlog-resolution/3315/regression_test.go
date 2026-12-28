package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeParquetExplicitBindings3315(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var source struct {
		SourceSHA    map[string]string `json:"source_sha"`
		SourceBytes  int64             `json:"source_bytes"`
		LogicalBytes int64             `json:"logical_bytes"`
		Rows         int
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3138/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &source))
	var ext struct {
		Receipts []struct {
			Mode, File string
			WireSHA    string `json:"wire_sha"`
			Rows       int
		}
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3307/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &ext))
	var subset []struct {
		Mode, File, SHA string
		Rows            int
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3313/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &subset))
	base := "/workspace/scratch/59970b1bf780"
	put := func(file, name, pin string) {
		b, e := os.ReadFile(file)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("actual source pin", name)
		}
		f, e := w.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
	}
	for name, pin := range source.SourceSHA {
		put(filepath.Join(base, "zs-cog-history3110", name), name, pin)
	}
	for _, x := range ext.Receipts {
		put(filepath.Join(base, "zs-annotated-file3307", x.File), x.File, x.WireSHA)
	}
	for _, x := range subset {
		if x.Mode == "locator" {
			put(filepath.Join(base, "zs-file-subsets3313", x.File), x.File, x.SHA)
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	tree := func(name string) ComposeSource {
		return ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + name}
	}
	var bindings, unhashed []ParquetFileBinding
	for name, sha := range source.SourceSHA {
		b := ParquetFileBinding{URI: name, Source: tree(name), SourceSHA256: sha}
		bindings = append(bindings, b)
		b.SourceSHA256 = ""
		unhashed = append(unhashed, b)
	}
	inspect := ParquetFileReferenceLimits{MaxSourceBytes: 40 << 20, MaxReadBytes: 80 << 20, MaxFooter: 4 << 20, MaxPageBytes: 16 << 20, MaxInlineBytes: 16 << 20, MaxTextBytes: 2 << 20, MaxRowGroups: 32, MaxColumns: 64, MaxChunks: 1024, MaxPages: 10000, MaxPageHeaderBytes: 64 << 10, MaxValue: 4 << 20, MaxRows: 2000}
	lim := ParquetFileBindingLimits{MaxBindings: 10, MaxDistinctRanges: 1000, MaxSourceProofBytes: 16 << 20, MaxRangeBytes: 16 << 20, RequireExternal: true}
	for _, x := range ext.Receipts {
		r, e := s.VerifyParquetFileBindings(ctx, tree(x.File), "asset", nil, inspect, bindings, lim)
		must(e)
		if !r.Complete || len(r.References) != source.Rows {
			t.Fatal("actual complete", x.Mode, len(r.References))
		}
		var total int64
		for _, v := range r.References {
			total += v.Bytes
			if v.Reference.InlineBytes != nil && v.Reference.InlineSHA256 != v.SHA256 {
				t.Fatal("inline SHA differs", v)
			}
			if x.Mode != "inline" && (v.Source == nil || v.Source.Generation != root.Gen || v.LocatorChecksumStatus != "verified") {
				t.Fatal("actual bound checksum failed", v)
			}
		}
		if total != source.LogicalBytes {
			t.Fatal("actual logical content extent", x.Mode, total)
		}
		if x.Mode == "inline" {
			if r.RangeBytes != 0 || r.SourceProofBytes != 0 {
				t.Fatal("unneeded sources read", r)
			}
		} else {
			if r.SourceProofBytes != source.SourceBytes || r.SourceProofs != 3 || r.RangeBytes > source.LogicalBytes || r.RangeReads+r.ReusedRanges != source.Rows {
				t.Fatal("actual explicit source proof budget", x.Mode, r.RangeBytes, r.SourceProofBytes, r.SourceProofs)
			}
		}
		t.Logf("actual bound %s rows=%d proof=%d locator=%d repeated=%d", x.Mode, len(r.References), r.SourceProofBytes, r.RangeBytes, r.ReusedRanges)
	}
	repeat, e := s.VerifyParquetFileBindings(ctx, tree("locator-subset.parquet"), "asset", nil, inspect, unhashed, lim)
	must(e)
	if !repeat.Complete || repeat.SourceProofBytes != 0 || repeat.RangeReads != 3 || repeat.ReusedRanges != 471 || repeat.RangeBytes != source.SourceBytes {
		t.Fatal("repeated actual whole-file references", repeat.RangeReads, repeat.ReusedRanges, repeat.RangeBytes)
	}
	for _, r := range repeat.References {
		if r.Reference.URI == nil || r.SHA256 != source.SourceSHA[*r.Reference.URI] || r.LocatorChecksumStatus != "absent" {
			t.Fatal("whole-file identity", r)
		}
	}
	t.Logf("actual repeated whole-file URI refs=%d distinct reads=%d reused=%d physical-native logical reads=%d", len(repeat.References), repeat.RangeReads, repeat.ReusedRanges, repeat.RangeBytes)
	part, e := s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", []int{2}, inspect, bindings, lim)
	must(e)
	if !part.Complete || part.SourceProofs != 1 || len(part.References) != 158 {
		t.Fatal("selected group proof", part.SourceProofs, len(part.References))
	}
	unmapped, e := s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", nil, inspect, nil, lim)
	must(e)
	if unmapped.Complete || unmapped.RangeBytes != 0 {
		t.Fatal("unbound URI implicitly read")
	}
	for _, r := range unmapped.References {
		if r.Status != "unbound_locator" {
			t.Fatal(r.Status)
		}
	}
	wrong := append([]ParquetFileBinding(nil), unhashed...)
	for i := range wrong {
		if wrong[i].URI == "v0.tif" {
			wrong[i].Source = tree("v1.tif")
		}
	}
	bad, e := s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", []int{0}, inspect, wrong, lim)
	must(e)
	if bad.Complete {
		t.Fatal("stale same-offset source verified")
	}
	var misses int
	for _, r := range bad.References {
		if r.Status == "locator_checksum_mismatch" || r.Status == "invalid_bound_range" {
			misses++
		}
	}
	if misses != 158 {
		t.Fatal("actual wrong source mismatch", misses)
	}
	for i := range wrong {
		if wrong[i].URI == "v0.tif" {
			wrong[i].SourceSHA256 = source.SourceSHA["v0.tif"]
		}
	}
	if _, e = s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", []int{0}, inspect, wrong, lim); e == nil {
		t.Fatal("wrong whole-source proof accepted")
	}
	for _, l := range []ParquetFileBindingLimits{func() ParquetFileBindingLimits { x := lim; x.MaxDistinctRanges = 1; return x }(), func() ParquetFileBindingLimits { x := lim; x.MaxRangeBytes = 0; return x }(), func() ParquetFileBindingLimits { x := lim; x.MaxSourceProofBytes = 0; return x }()} {
		if _, e = s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", nil, inspect, bindings, l); e == nil {
			t.Fatal("binding budget ignored", l)
		}
	}
	mutable := append([]ParquetFileBinding(nil), bindings...)
	mutable[0].Source.Generation = 0
	mutable[0].Source.Commitment = ""
	if _, e = s.VerifyParquetFileBindings(ctx, tree("locator-file.parquet"), "asset", nil, inspect, mutable, lim); e == nil {
		t.Fatal("mutable source binding accepted")
	}
	report, e := s.Verify(true)
	must(e)
	if !report.OK() {
		t.Fatal(report.Issues)
	}
}
