package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestDF223GroupPackages: a package set of section 16zj7 (DF222) as a part of a release: named by its root, verified as
// packages verify does it, kept while its set moves on, and exported as the GOPROXY directory go reads, which packages check
// accepts by itself.
func TestDF223GroupPackages(t *testing.T) {
	a := df223New(t)
	s := a.r.s
	a.release(t, 1)
	m1 := df222Mod(t, "example.com/lib", "v1.0.0", nil, map[string]string{"lib.go": "package lib\n"})
	m2 := df222Mod(t, "example.com/lib", "v1.1.0", nil, map[string]string{"lib.go": "package lib\n\nconst V = 2\n"})
	src := t.TempDir()
	df222Write(t, filepath.Join(src, "cache", "download"), m1, m2)
	set := newUUIDv7()
	df222Build(t, s, PackagesBuild{Tree: set, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: []byte(m1.sum())}}})
	roles := []ExperimentRole{{Member: "src", Role: "data"}, {Member: "mods", Role: "packages"}, {Member: "bin", Role: "data", From: []string{"src", "mods"}}}
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "r", Experiment: &ExperimentRequest{Roles: roles},
		Members: []CaptureMember{{Name: "src", Kind: "tree", ID: a.src.id}, {Name: "mods", Kind: "tree", ID: set}, {Name: "bin", Kind: "tree", ID: a.bin.id}}}
	must2(s.CaptureTake(req, nil))
	x := must2(s.ExperimentAt(req.Series, 0))
	p := df219Part(t, x, "mods").Packages
	if h := df222Head(t, s, set, 0); p == nil || p.Root != h.Root || p.Members != 2 || len(p.Locks) != 1 {
		t.Fatalf("packages: %+v", p)
	}
	df223Ready(t, "show -verify", must2(s.ExperimentShow(x.Series, 0, true)).Available)

	// The set moves on and is retained to one generation; the capsule keeps its generation, and refuses to be made of a damaged set.
	df222Build(t, s, PackagesBuild{Tree: set, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: []byte(m2.sum())}}, Unlock: []string{"app.sum"}})
	must2(s.FileTreeRetain(set, 1))
	if err := s.FileTreeDeleteGeneration(set, df219Part(t, x, "mods").Generation); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting the held set: %v", err)
	}
	w, err := s.FileTreeOpen(set, 0)
	mustOK(t, err)
	df150Put(t, w, "go/example.com/lib/@v/v1.1.0.zip", []byte("not the module"))
	df150Commit(t, w)
	w.Close()
	if _, err := s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, nil); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a set whose files are not its head's: %v", err)
	}
	df223Ready(t, "kept", must2(s.ExperimentShow(x.Series, 1, true)).Available)

	out := filepath.Join(t.TempDir(), "x")
	res := must2(s.ExperimentExportLayout(x.Series, 1, out))
	df223Ready(t, "export", res.Parts)
	if v, err := PackagesCheck(context.Background(), filepath.Join(out, "mods")); err != nil || !v.OK || v.Root != p.Root {
		t.Fatalf("packages check of the export: %+v %v", v, err)
	}
	if _, err := os.Stat(filepath.Join(out, "mods", "go", "example.com", "lib", "@v", "v1.0.0.zip")); err != nil {
		t.Fatal(err)
	}
}

// TestDF223GroupOwnerRegistry: one owner's registry (DF220) as a part of that owner's release. The image's references include a
// signature that refers to it, with its subject and artifact type; another owner cannot name the registry; the owner's registry
// moves on and the capsule keeps its generation; the export carries the referrer as an untagged entry with its blobs.
func TestDF223GroupOwnerRegistry(t *testing.T) {
	r := df198New(t, func(c *ociConfig) { c.RawReleases = 0 })
	s := r.s
	for _, n := range []string{"team", "rival"} {
		must2(s.ownCreate(OwnerRequest{Op: "create", Name: n}))
	}
	at := func(o string) syncClientConfig {
		x := r.cfg.Peer
		x.Endpoint += zeros3OwnerPrefix + o
		x.found = nil
		return x
	}
	resp, data, err := at("team").signAndDo(t.Context(), "POST", zeros3ImagesPath+"?create=1", nil, nil)
	mustOK(t, err)
	var made BuildCommit
	if resp.StatusCode != 200 || json.Unmarshal(data, &made) != nil {
		t.Fatalf("create: %d %s", resp.StatusCode, data)
	}
	team := &df198Reg{t: t, s: s, cfg: r.cfg}
	team.cfg.Tree, team.cfg.Owner, team.cfg.Dir = made.Tree, "team", t.TempDir()
	team.open()
	names, files := df198Files(2231, 30)
	im := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	team.push("app", "v1", im)
	team.settle()
	sig := df220Artifact(t, team, "app", im.manifest, "application/vnd.example.sig", []byte("a signature"), "")

	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "release",
		Members:    []CaptureMember{{Name: "image", Kind: "tree", ID: made.Tree}},
		Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "image", Role: "image"}}}}
	if err := captureCall(at("rival"), http.MethodPost, url.Values{}, req, &CaptureResult{}); err == nil {
		t.Fatal("another owner names the registry")
	}
	req.Operation = newUUIDv7()
	mustOK(t, captureCall(at("team"), http.MethodPost, url.Values{}, req, &CaptureResult{}))
	x, err := expRemoteAt(at("team"), req.Series, 1)
	mustOK(t, err)
	img := df219Part(t, x, "image").Image
	i := slices.IndexFunc(img.Refs, func(r ExpImageRef) bool { return r.Digest == df198Sum(sig) })
	if i < 0 || img.Refs[i].Subject != df198Sum(im.manifest) || img.Refs[i].ArtifactType != "application/vnd.example.sig" || img.Refs[i].Tag != "" {
		t.Fatalf("refs: %+v", img.Refs)
	}
	if o := s.ownerOf("tree", req.Series); o == nil || o.rec.Name != "team" {
		t.Fatal("the release's series is not the owner's")
	}
	// The owner's registry drops the image (and with it the signature); the capsule keeps what it named.
	team.want(202, "DELETE", "/v2/app/manifests/v1", nil)
	must2(s.FileTreeRetain(made.Tree, 1))
	df223Ready(t, "after the registry moved", must2(s.ExperimentShow(req.Series, 1, true)).Available)
	out := filepath.Join(t.TempDir(), "x")
	df223Ready(t, "export", must2(s.ExperimentExportLayout(req.Series, 1, out)).Parts)
	ix := must2(os.ReadFile(filepath.Join(out, "image", "index.json")))
	if !bytes.Contains(ix, []byte(df198Sum(sig))) {
		t.Fatalf("the export's index.json lacks the referrer: %s", ix)
	}
	for _, b := range [][]byte{sig, []byte("a signature"), im.manifest, im.config, im.layers[0]} {
		if got, err := os.ReadFile(filepath.Join(out, "image", ociPathOf(ociBlobDir, df198Sum(b)))); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("blob %s: %v", df198Sum(b), err)
		}
	}
}
