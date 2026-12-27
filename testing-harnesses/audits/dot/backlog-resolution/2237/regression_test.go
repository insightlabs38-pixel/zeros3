package main

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"testing"
)

func TestBacklogHistoricalOCIZstdProvenance2237(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2237/legacy-store"
	if _, e := os.Stat(dir); !os.IsNotExist(e) {
		t.Fatal("legacy fixture already exists; do not overwrite")
	}
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	root := "/tmp/zs-resume/oci-fixtures/"
	mname := "e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6"
	cname := "49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009"
	zname := "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	mb, e := os.ReadFile(root + mname + ".json")
	must(e)
	cb, e := os.ReadFile(root + cname + ".json")
	must(e)
	zb, e := os.ReadFile(root + zname + ".zst")
	must(e)
	for _, q := range []struct {
		h string
		b []byte
	}{{mname, mb}, {cname, cb}, {zname, zb}} {
		if fmt.Sprintf("%x", sha256.Sum256(q.b)) != q.h {
			t.Fatal("exact external source", q.h)
		}
	}
	manifest := ociDesc{Digest: "sha256:" + mname, Size: int64(len(mb)), MediaType: ociImageType, Annotations: map[string]string{"org.opencontainers.image.ref.name": "alpine"}}
	idx, e := json.Marshal(map[string]any{"schemaVersion": 2, "manifests": []ociDesc{manifest}})
	must(e)
	put := func(files map[string][]byte) string {
		rt, e := s.FileTreeCreate()
		must(e)
		dirs := map[string]bool{}
		var ops []FileTreeOp
		for n, b := range files {
			d := path.Dir(n)
			if d != "." && !dirs[d] {
				dirs[d] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
			}
			ops = append(ops, FileTreeOp{Op: "put", Path: n, Data: b})
		}
		_, e = s.FileTreeApply(rt.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		must(e)
		return rt.Tree
	}
	im := put(map[string][]byte{"index.json": idx, "oci-layout": []byte(`{"imageLayoutVersion":"1.0.0"}`), ociBlobDir + mname: mb, ociBlobDir + cname: cb, ociBlobDir + zname: zb})
	f, e := os.Open(root + zname + ".tar")
	must(e)
	defer f.Close()
	tr := tar.NewReader(f)
	material := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		if h.Name == "bin/busybox" || h.Name == "etc/alpine-release" {
			b, e := io.ReadAll(tr)
			must(e)
			material[path.Base(h.Name)] = b
		}
	}
	if len(material) != 2 {
		t.Fatal("actual material")
	}
	mt := put(material)
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "historical-zstd-provenance", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "material", Role: "data"}, {Member: "image", Role: "image", From: []string{"material"}, Builder: "actual historical fixture"}}}, Members: []CaptureMember{{Name: "material", Kind: "tree", ID: mt}, {Name: "image", Kind: "tree", ID: im}}}
	c, e := s.CaptureTake(req, nil)
	must(e)
	v, e := s.ExperimentShow(req.Series, c.Generation, true)
	must(e)
	for _, a := range v.Available {
		if !a.Ready || a.Data != "verified" {
			t.Fatal("historical fixture verify", a)
		}
	}
	found := false
	for _, p := range v.Parts {
		if p.Member == "image" && p.Provenance != nil && len(p.Provenance.Materials) == 1 {
			q := p.Provenance.Materials[0]
			found = q.Check == "unchecked" && q.Files == 2 && q.Found == 0
		}
	}
	if !found {
		t.Fatal("historical zstd promise not unchecked")
	}
	b, e := json.MarshalIndent(&v.ExperimentRecord, "", " ")
	must(e)
	must(os.WriteFile(filepath.Join(filepath.Dir(dir), "legacy-record.json"), b, 0600))
	rec, e := json.MarshalIndent(map[string]any{"Store": dir, "Series": req.Series, "Generation": c.Generation, "Image": im, "Material": mt}, "", " ")
	must(e)
	must(os.WriteFile(filepath.Join(filepath.Dir(dir), "legacy-receipt.json"), rec, 0600))
	ex, e := s.ExperimentExportLayout(req.Series, c.Generation, filepath.Join(t.TempDir(), "export"))
	must(e)
	if !ex.Recovered {
		t.Fatal("legacy export")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual native historical capsule %s@%d image %s material %s records two unchecked files", req.Series, c.Generation, im, mt)
}
