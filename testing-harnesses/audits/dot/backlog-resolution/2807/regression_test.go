package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogAlignedVDSCatalogNative2807(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("exact catalog pin")
	}
	refs, e := datasetCatalog(catalog)
	must(e)
	if len(refs) != 20077 {
		t.Fatal("catalog count", len(refs))
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3dd8c4c19c560d9565dd930d4507593e4d91289b31c9732e663", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	// Source labels resolve only to these explicitly created and pinned local versions.
	hashes[1] = "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb"
	data := map[string][]byte{}
	bindings := map[string]ComposeSource{}
	for i, h := range hashes {
		name := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source pin", name)
		}
		ent, e := s.PutObject("fixture", name, b, "application/x-hdf5", nil)
		must(e)
		bindings[name] = ComposeSource{Bucket: "fixture", Key: name, Version: ent.manifestUUID, ETag: ent.etag}
		data[name] = b
	}
	// Mutate only our own local current object after retaining exact source identity.
	// The catalog binds the old explicit version, not a mutable filename/current head.
	_, e = s.PutObject("fixture", "aligned-1.h5", []byte("new unrelated current source"), "", nil)
	must(e)
	before, e := s.computeStats(statsScope{})
	must(e)
	allocated := func() int64 {
		var n int64
		e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		})
		must(e)
		return n
	}
	diskBefore := allocated()
	var ops []FileTreeOp
	var expected [][]byte
	for _, r := range refs {
		op := FileTreeOp{Op: "put", Path: "/" + r.key}
		want := r.data
		if r.url != "" {
			src, ok := bindings[r.url]
			if !ok {
				t.Fatal("unbound catalog label", r.url)
			}
			b := data[r.url]
			if r.off < 0 || r.n < 0 || r.off > int64(len(b)) || r.n > int64(len(b))-r.off {
				t.Fatal("source range")
			}
			want = b[r.off : r.off+r.n]
			n := r.n
			op.Op = "compose"
			op.Ranges = []RootRange{{From: &src, Offset: r.off, Length: &n}}
			op.SHA256 = fmt.Sprintf("%x", sha256.Sum256(want))
		} else {
			op.Data = want
		}
		ops = append(ops, op)
		expected = append(expected, want)
	}
	id := newUUIDv7()
	at := time.Now()
	result, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	elapsed := time.Since(at)
	if result.Root == nil || result.Root.Gen != 1 || result.Operations != len(refs) || result.Status != "committed" {
		t.Fatal("atomic native single generation", result.Status, result.Operations)
	}
	diskAfter := allocated()
	after, e := s.computeStats(statsScope{})
	must(e)
	r, e := s.FileTreeOpenReader(id, 1)
	must(e)
	var total int64
	seq := sha256.New()
	for i, op := range ops {
		f, e := r.Open(op.Path)
		must(e)
		b := make([]byte, len(expected[i]))
		n, e := f.ReadAt(b, 0)
		must(e)
		if n != len(b) || !bytes.Equal(b, expected[i]) {
			t.Fatal("native exact virtual catalog byte", op.Path)
		}
		total += int64(n)
		seq.Write(b)
	}
	must(r.Close())
	gens, e := s.FileTreeGenerations(id)
	must(e)
	if len(gens) != 1 {
		t.Fatal("native generation count")
	}
	_, current, e := s.GetObject("fixture", "aligned-1.h5")
	must(e)
	if string(current) != "new unrelated current source" {
		t.Fatal("source mutation not preserved")
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual native aligned VDS catalog materialized %d exact files in generation%d, %d content bytes, ordered-byte SHA=%x; store-global unique reachable delta=%d, actual file allocated delta=%d, batch elapsed=%s; pinned old source version and untouched new current/deep", len(refs), result.Root.Gen, total, seq.Sum(nil), after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, diskAfter-diskBefore, elapsed)
}
