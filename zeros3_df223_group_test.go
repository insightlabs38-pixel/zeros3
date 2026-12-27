package main

import (
	"bytes"
	"context"
	"crypto/sha256"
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

// TestDF223GroupActions: an action cache of section 16zf2 (DF221) as a part: each result by its outputs without execution
// metadata, every blob of its closure there through its trees. Another worker's run of the same action is the same meaning;
// a result whose blob is gone refuses the part; exported, ac/ and cas/ are verified from the directory.
func TestDF223GroupActions(t *testing.T) {
	s := df163Open(t, t.TempDir())
	w := df150New(t, s)
	put := func(dir string, key, b []byte) {
		h := sha256.Sum256(key)
		df219Put(t, w, actPath(dir, h), b)
	}
	blob := func(b []byte) { put(actCASDir, b, b) }
	obj, lib, out := []byte("object file"), []byte("library"), []byte("stdout of the compile")
	leaf := df221Directory(map[string][]byte{"lib.a": lib}, nil)
	tree := df221Tree(leaf)
	for _, b := range [][]byte{obj, lib, out, tree} {
		blob(b)
	}
	blob([]byte("a blob that no result names"))
	put(actACDir, []byte("compile main"), df221Result(map[string][]byte{"main.o": obj}, nil, out, 0, "worker-1"))
	put(actACDir, []byte("compile main again"), df221Result(map[string][]byte{"main.o": obj}, nil, nil, 0, ""))
	put(actACDir, []byte("archive"), df221Result(nil, map[string][]byte{"out": tree}, nil, 0, "worker-2"))
	df150Commit(t, w)
	roles := []ExperimentRole{{Member: "cache", Role: "actions"}}
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "build", Experiment: &ExperimentRequest{Roles: roles},
		Members: []CaptureMember{{Name: "cache", Kind: "tree", ID: w.id}}}
	must2(s.CaptureTake(req, nil))
	x := must2(s.ExperimentAt(req.Series, 0))
	if a := df219Part(t, x, "cache").Actions; a == nil || a.Actions != 3 || a.Blobs != 4 || a.Unnamed != 1 {
		t.Fatalf("actions: %+v", a)
	}
	// Another worker ran "compile main" and wrote its result again: other files, the same meaning.
	put(actACDir, []byte("compile main"), df221Result(map[string][]byte{"main.o": obj}, nil, out, 0, "worker-9"))
	df150Commit(t, w)
	must2(s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, nil))
	y := must2(s.ExperimentAt(req.Series, 0))
	d := must2(s.ExperimentCompare(&x.ExperimentRecord, &y.ExperimentRecord))
	if m := d.Members[0]; m.Status != "layout" || m.Kept != 3 {
		t.Fatalf("diff: %+v", m)
	}
	out2 := filepath.Join(t.TempDir(), "x")
	df223Ready(t, "export", must2(s.ExperimentExportLayout(req.Series, 2, out2)).Parts)
	// The library inside the tree's directory goes: the archive's result loses its closure.
	mustOK(t, w.Remove(actPath(actCASDir, sha256.Sum256(lib))))
	df150Commit(t, w)
	if _, err := s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, nil); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a result without its blob: %v", err)
	}
	mustOK(t, os.Remove(filepath.Join(out2, "cache", filepath.FromSlash(actPath(actCASDir, sha256.Sum256(obj))))))
	rec := must2(s.ExperimentAt(req.Series, 2))
	if parts, all := ExperimentCheckDir(&rec.ExperimentRecord, out2); all || parts[0].Ready {
		t.Fatalf("an exported cache without a blob: %+v", parts)
	}
}

// TestDF223GroupOwners: below an owner's prefix, an action cache and a package set are the owner's as a registry is (DF220):
// made there, they are its own; another owner cannot read them; a commit does not learn what the store holds for others; a
// set is built only from the owner's trees; and the owner's release names both.
func TestDF223GroupOwners(t *testing.T) {
	c := df221New(t)
	s := c.s
	for _, n := range []string{"team", "rival"} {
		must2(s.ownCreate(OwnerRequest{Op: "create", Name: n}))
	}
	at := func(o string) syncClientConfig {
		x := c.peer
		x.Endpoint += zeros3OwnerPrefix + o
		x.found = nil
		return x
	}
	call := func(cfg syncClientConfig, method, q string, body []byte) (int, []byte) {
		resp, data, err := cfg.signAndDo(t.Context(), method, q, body, nil)
		mustOK(t, err)
		return resp.StatusCode, data
	}
	code, data := call(at("team"), http.MethodPost, zeros3ActionsPath+"?create=1", nil)
	var made ActionsCommit
	if code != 200 || json.Unmarshal(data, &made) != nil {
		t.Fatalf("create: %d %s", code, data)
	}
	if o := s.ownerOf("tree", made.Tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the cache made below the prefix is not the owner's")
	}
	f, url := (&df221Cache{t: t, s: s, peer: c.peer, tree: made.Tree}).front(func(cfg *actionsConfig) { cfg.Owner = "team" })
	obj, out := bytes.Repeat([]byte("object of the team "), 4000), []byte("stdout")
	df221Put(t, url, obj, out)
	key := df221Key("compile")
	if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, df221Result(map[string][]byte{"a.o": obj}, nil, out, 0, "w")); code != 200 {
		t.Fatalf("put of a result: %d %s", code, msg)
	}
	f.close()
	f2, url2 := (&df221Cache{t: t, s: s, peer: c.peer, tree: made.Tree}).front(func(cfg *actionsConfig) { cfg.Owner = "team" })
	defer f2.close()
	if code, got := df221Do(t, http.MethodGet, url2+"/cas/"+df221Hex(obj), nil); code != 200 || !bytes.Equal(got, obj) {
		t.Fatalf("the owner reads its blob: %d", code)
	}
	if code, _ := call(at("rival"), http.MethodGet, zeros3ActionsPath+"?tree="+made.Tree+"&verify=1", nil); code == 200 {
		t.Fatal("another owner reads the cache")
	}
	// The store holds a chunk of the store's own cache; a commit of the owner that names it is answered "missing".
	other := df221New(t)
	secret := bytes.Repeat([]byte("the store's own content "), 4000)
	_, ourl := other.front(nil)
	df221Put(t, ourl, secret)
	f3, _ := (&df221Cache{t: t, s: other.s, peer: other.peer, tree: other.tree}).front(nil)
	f3.close()
	file, _, err := actCut(df223Temp(t, secret), int64(len(secret)), sha256.Sum256(secret))
	mustOK(t, err)
	set := &actSet{blobs: ociSet{files: []ociFile{file}}}
	if res, err := other.s.actCommitAs(other.tree, set, 0, 0, 0, false); err != nil || res.Status == "missing" {
		t.Fatalf("for the store the chunks are there: %+v %v", res, err)
	}
	must2(other.s.ownCreate(OwnerRequest{Op: "create", Name: "team"}))
	tree2, err := other.s.FileTreeCreate()
	mustOK(t, err)
	o, err := other.s.ownFind("team")
	mustOK(t, err)
	mustOK(t, other.s.ownClaims([]ownClaim{{o, ownKey{"tree", tree2.Tree}}}))
	if res, err := other.s.actCommitAs(tree2.Tree, set, 0, 0, 0, true); err != nil || res.Status != "missing" || len(res.Missing) == 0 {
		t.Fatalf("an owner's commit learns what the store holds: %+v %v", res, err)
	}

	// A package set below the prefix: built from the owner's tree only, then the owner's.
	m1 := df222Mod(t, "example.com/lib", "v1.0.0", nil, map[string]string{"lib.go": "package lib\n"})
	src := t.TempDir()
	df222Write(t, filepath.Join(src, "cache", "download"), m1)
	srcTree := df222SyncNew(t, s, src)
	set1 := newUUIDv7()
	build := func(cfg syncClientConfig, srcTree string) (int, []byte) {
		b, _ := json.Marshal(PackagesBuild{Version: packagesAPI, Tree: set1, Sources: []PackageSource{{Tree: srcTree}}, Locks: []PackageLockIn{{Name: "app.sum", Data: []byte(m1.sum())}}})
		return call(cfg, http.MethodPost, zeros3PackagesPath, b)
	}
	if code, msg := build(at("team"), srcTree); code == 200 {
		t.Fatalf("a set built below the prefix from a tree that is not the owner's: %s", msg)
	}
	ot, err := s.ownFind("team")
	mustOK(t, err)
	mustOK(t, s.ownClaims([]ownClaim{{ot, ownKey{"tree", srcTree}}}))
	if code, msg := build(at("team"), srcTree); code != 200 {
		t.Fatalf("build: %d %s", code, msg)
	}
	if x := s.ownerOf("tree", set1); x == nil || x.rec.Name != "team" {
		t.Fatal("the set built below the prefix is not the owner's")
	}
	if code, _ := call(at("team"), http.MethodGet, zeros3PackagesPath+"/verify?tree="+set1, nil); code != 200 {
		t.Fatal("the owner verifies its set")
	}
	if code, _ := call(at("rival"), http.MethodGet, zeros3PackagesPath+"/show?tree="+set1, nil); code == 200 {
		t.Fatal("another owner reads the set")
	}
	// The owner's release of both.
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "release",
		Members:    []CaptureMember{{Name: "cache", Kind: "tree", ID: made.Tree}, {Name: "mods", Kind: "tree", ID: set1}},
		Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "cache", Role: "actions"}, {Member: "mods", Role: "packages"}}}}
	mustOK(t, captureCall(at("team"), http.MethodPost, nil, req, &CaptureResult{}))
	df223Ready(t, "the owner's release", must2(s.ExperimentShow(req.Series, 1, true)).Available)
}

func df223Temp(t *testing.T, b []byte) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "blob")
	mustOK(t, err)
	must2(f.Write(b))
	t.Cleanup(func() { f.Close() })
	return f
}

// df222SyncNew imports a host directory as a new tree of the store.
func df222SyncNew(t *testing.T, s *Store, dir string) string {
	t.Helper()
	root, err := s.FileTreeCreate()
	mustOK(t, err)
	df222Sync(t, s, root.Tree, dir)
	return root.Tree
}
