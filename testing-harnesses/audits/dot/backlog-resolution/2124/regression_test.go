package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogDatasetTreeCLI2124Child(t *testing.T) {
	if os.Getenv("ZEROS3_DATASET_TREE_CLI_CHILD") != "1" {
		t.Skip("native CLI subprocess only")
	}
	runDataset([]string{"zarr-tree", "-store", os.Getenv("ZEROS3_DATASET_TREE_CLI_STORE"), "-tree", os.Getenv("ZEROS3_DATASET_TREE_CLI_TREE"), os.Getenv("ZEROS3_DATASET_TREE_CLI_CATALOG")})
	os.Exit(0)
}
func TestBacklogDatasetTreeCLI2124(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	body, e := os.ReadFile("/tmp/zs-resume/studies/2117/actual.h5")
	must(e)
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("scientific"))
	en, e := s.PutObject("scientific", "source.h5", body, "application/x-hdf5", nil)
	must(e)
	must(s.Close())
	id := newUUIDv7()
	run := func(tree string) ([]byte, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogDatasetTreeCLI2124Child$")
		cmd.Env = append(os.Environ(), "ZEROS3_DATASET_TREE_CLI_CHILD=1", "ZEROS3_DATASET_TREE_CLI_STORE="+root, "ZEROS3_DATASET_TREE_CLI_TREE="+tree, "ZEROS3_DATASET_TREE_CLI_CATALOG=/tmp/zs-resume/studies/2117/native-catalog.json")
		return cmd.CombinedOutput()
	}
	b, e := run(id)
	if e != nil {
		t.Fatalf("actual native command handler %v %s", e, b)
	}
	var r DatasetTreeResult
	must(json.Unmarshal(b, &r))
	if r.Tree != id || r.Generation != 1 || r.References != 290 || len(r.Sources) != 1 || r.Sources[0].Resolved.Version != en.manifestUUID {
		t.Fatal("actual native CLI result", r)
	}
	b, e = run(id)
	if e == nil {
		t.Fatal("actual CLI overwrote existing root")
	}
	t.Logf("actual CLI existing-tree refusal %q", b)
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	cat, e := os.ReadFile("/tmp/zs-resume/studies/2117/native-catalog.json")
	must(e)
	refs, e := datasetCatalog(cat)
	must(e)
	rd, e := s.FileTreeOpenReader(id, 1)
	must(e)
	defer rd.Close()
	for _, q := range refs {
		f, e := rd.Open(q.key)
		must(e)
		want := q.data
		if q.url != "" {
			want = body[q.off : q.off+q.n]
		}
		got := make([]byte, len(want))
		n, e := f.ReadAt(got, 0)
		must(e)
		if n != len(want) || !bytes.Equal(got, want) {
			t.Fatal("actual CLI output exact", q.key)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native CLI handler subprocess flags/store lock/publication and JSON exact refs=%d named=%d copied=%d tree=%s", r.References, r.Named, r.Copied, id)
}
