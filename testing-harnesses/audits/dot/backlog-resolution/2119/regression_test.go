package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestBacklogHDF5NativeDatasetTree2119(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	dir := "/tmp/zs-resume/studies/2119"
	data, e := os.ReadFile("/tmp/zs-resume/studies/2117/actual.h5")
	must(e)
	h := sha256.Sum256(data)
	if hex.EncodeToString(h[:]) != "6473f086c61050950dfcc50c3e3133c24d16f571faa285dfdbd1b70db04728e3" {
		t.Fatal("actual producer SHA")
	}
	cat, e := os.ReadFile("/tmp/zs-resume/studies/2117/native-catalog.json")
	must(e)
	refs, e := datasetCatalog(cat)
	must(e)
	if len(refs) != 290 {
		t.Fatal("actual reference count")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("scientific"))
	en, e := s.PutObject("scientific", "source.h5", data, "application/x-hdf5", nil)
	must(e)
	source := ComposeSource{Bucket: "scientific", Key: "source.h5", Version: en.manifestUUID, ETag: en.etag}
	ranges, e := datasetCuts(refs, "s3://scientific/source.h5", int64(len(data)))
	must(e)
	n := int64(len(data))
	a, e := s.Compose(ctx, ComposeRequest{Version: 2, Bucket: "scientific", Key: "aligned.h5", Sources: []ComposeSource{source}, Ranges: ranges, CutAtRanges: true, Size: &n, SHA256: hex.EncodeToString(h[:])})
	must(e)
	for _, arm := range []struct {
		name string
		src  ComposeSource
	}{{"ordinary", source}, {"aligned", ComposeSource{Bucket: "scientific", Key: "aligned.h5", Version: a.VersionID, ETag: a.ETag}}} {
		r, e := s.DatasetTree(ctx, "", cat, map[string]ComposeSource{"s3://scientific/source.h5": arm.src})
		must(e)
		if r.Generation != 1 || r.References != 290 || r.Named+r.Copied != 907635 {
			t.Fatal("native exact range accounting", r)
		}
		rd, e := s.FileTreeOpenReader(r.Tree, 1)
		must(e)
		for _, q := range refs {
			f, e := rd.Open(q.key)
			must(e)
			want := q.data
			if q.url != "" {
				want = data[q.off : q.off+q.n]
			}
			got := make([]byte, len(want))
			n, e := f.ReadAt(got, 0)
			must(e)
			if n != len(want) || !bytes.Equal(got, want) {
				t.Fatal("actual native exact HDF5 catalog", q.key)
			}
		}
		out, e := os.MkdirTemp(dir, "native-"+arm.name+"-")
		must(e)
		must(os.Remove(out))
		_, e = rd.Export("", out, false)
		must(e)
		rd.Close()
		t.Logf("actual HDF5 catalog %s refs=%d bytes=%d named=%d copied=%d aligned-source-reused=%d source=%s out=%s", arm.name, r.References, r.Bytes, r.Named, r.Copied, a.Reused, r.Sources[0].Resolved.Version, out)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
