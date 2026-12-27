package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeDatasetTree2113(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	dir := "/tmp/zs-resume/studies/2113"
	data, e := os.ReadFile("/tmp/zs-resume/studies/2093/air_temperature.nc")
	must(e)
	h := sha256.Sum256(data)
	if hex.EncodeToString(h[:]) != "c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b" {
		t.Fatal("real producer original")
	}
	cat, e := os.ReadFile("/tmp/zs-resume/studies/2104/native-catalog.json")
	must(e)
	refs, e := datasetCatalog(cat)
	must(e)
	storeDir := t.TempDir()
	s, e := OpenStore(storeDir)
	must(e)
	must(s.CreateBucket("scientific"))
	entry, e := s.PutObject("scientific", "source.nc", data, "application/x-netcdf", nil)
	must(e)
	source := ComposeSource{Bucket: "scientific", Key: "source.nc", Version: entry.manifestUUID, ETag: entry.etag}
	cuts, e := datasetCuts(refs, "s3://scientific/source.nc", int64(len(data)))
	must(e)
	n := int64(len(data))
	aligned, e := s.Compose(ctx, ComposeRequest{Version: 2, Bucket: "scientific", Key: "aligned.nc", Sources: []ComposeSource{source}, Ranges: cuts, Size: &n, SHA256: hex.EncodeToString(h[:]), CutAtRanges: true})
	must(e)
	// Put a new current source after saving the exact prior version. Explicit
	// binding continues to address the old version, not the new current body.
	changed := bytes.Clone(data)
	changed[len(changed)-1] ^= 1
	_, e = s.PutObject("scientific", "source.nc", changed, "application/x-netcdf", nil)
	must(e)
	results := []*DatasetTreeResult{}
	for _, arm := range []struct {
		name string
		src  ComposeSource
	}{{"historical", source}, {"aligned", ComposeSource{Bucket: "scientific", Key: "aligned.nc", Version: aligned.VersionID, ETag: aligned.ETag}}} {
		r, e := s.DatasetTree(ctx, "", cat, map[string]ComposeSource{"s3://scientific/source.nc": arm.src})
		must(e)
		if r.Generation != 1 || r.References != 14 || r.Bytes != 7749992+1610 || len(r.Sources) != 1 || r.Sources[0].Resolved.Version != arm.src.Version {
			t.Fatal("exact root source receipt", r)
		}
		rd, e := s.FileTreeOpenReader(r.Tree, r.Generation)
		must(e)
		for _, x := range refs {
			f, e := rd.Open(x.key)
			must(e)
			want := x.data
			if x.url != "" {
				want = data[x.off : x.off+x.n]
			}
			got := make([]byte, len(want))
			n, e := f.ReadAt(got, 0)
			must(e)
			if n != len(want) || !bytes.Equal(got, want) {
				t.Fatal("native exact tree", x.key)
			}
		}
		out, e := os.MkdirTemp(dir, "native-"+arm.name+"-")
		must(e)
		must(os.Remove(out))
		_, e = rd.Export("", out, false)
		must(e)
		rd.Close()
		t.Logf("actual native direct tree %s gen=%d refs=%d bytes=%d named=%d copied=%d resolved=%s export=%s", arm.name, r.Generation, r.References, r.Bytes, r.Named, r.Copied, r.Sources[0].Resolved.Version, out)
		results = append(results, r)
	}
	// Preflight failure leaves no published tree. These cases are ordinary
	// incompatible catalog descriptions, not external lookups.
	bad := [][]byte{
		[]byte(`{"version":1,"refs":{"a":"inline","a/b":"other"}}`),
		[]byte(`{"version":1,"refs":{"x":["s3://scientific/source.nc",999999999,1]}}`),
		[]byte(`{"version":1,"refs":{"x":["file:///not-local-reference"]}}`),
		[]byte(`{"version":1,"refs":{"x":["s3://scientific/absent.nc"]}}`),
	}
	for i, c := range bad {
		id := newUUIDv7()
		if _, e = s.DatasetTree(ctx, id, c, nil); e == nil {
			t.Fatal("preflight accepted", i)
		}
		if _, e = s.FileTreeRootAt(id, 0); !errors.Is(e, errNoSuchFileTree) {
			t.Fatal("unexpected published root", i, e)
		}
	}
	id := newUUIDv7()
	stale := source
	stale.ETag = "not-the-version"
	if _, e = s.DatasetTree(ctx, id, cat, map[string]ComposeSource{"s3://scientific/source.nc": stale}); e == nil {
		t.Fatal("stale version condition accepted")
	}
	if _, e = s.FileTreeRootAt(id, 0); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("stale root", e)
	}
	if _, e = s.DatasetTree(ctx, results[0].Tree, cat, nil); e == nil {
		t.Fatal("existing tree overwritten")
	}
	// Local default resolution and empty-inline/whole-reference control.
	min := []byte(`{"version":1,"refs":{"empty":"","whole":["s3://scientific/source.nc"],"zero":["s3://scientific/source.nc",0,0]}}`)
	r, e := s.DatasetTree(ctx, "", min, nil)
	must(e)
	if r.Generation != 1 || r.Bytes != int64(len(changed)) {
		t.Fatal("default source identity")
	}
	rd, e := s.FileTreeOpenReader(r.Tree, 1)
	must(e)
	for _, name := range []string{"empty", "zero"} {
		f, e := rd.Open(name)
		must(e)
		if f.Info.Size != 0 {
			t.Fatal("empty file", name)
		}
	}
	f, e := rd.Open("whole")
	must(e)
	b := make([]byte, len(changed))
	_, e = f.ReadAt(b, 0)
	must(e)
	if !bytes.Equal(b, changed) {
		t.Fatal("default current version")
	}
	rd.Close()
	must(s.Close())
	s, e = OpenStore(storeDir)
	must(e)
	defer s.Close()
	for _, x := range results {
		r, e := s.FileTreeRootAt(x.Tree, 1)
		must(e)
		if fmt.Sprintf("%x", r.commit) != x.Commitment {
			t.Fatal("reopen generation")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
