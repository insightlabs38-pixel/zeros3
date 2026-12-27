package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// ---- fixtures, and a model of the hashes that shares nothing with the engine ---------------------

// df222H1 is golang.org/x/mod/sumdb/dirhash.Hash1, written again.
func df222H1(files map[string][]byte) string {
	names := slices.Sorted(maps.Keys(files))
	var lines bytes.Buffer
	for _, n := range names {
		fmt.Fprintf(&lines, "%x  %s\n", sha256.Sum256(files[n]), n)
	}
	sum := sha256.Sum256(lines.Bytes())
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:])
}

func df222Zip(t testing.TB, files map[string][]byte) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range slices.Sorted(maps.Keys(files)) {
		w, err := z.Create(n)
		mustOKTB(t, err)
		w.Write(files[n])
	}
	mustOKTB(t, z.Close())
	return b.Bytes()
}

// df222Module is a module version in the proxy's layout: its files, and its two lines of go.sum.
type df222Module struct {
	path, version string
	mod, zip      []byte
	info          []byte
	zipFiles      map[string][]byte
}

func df222Mod(t testing.TB, mod, version string, requires []string, src map[string]string) *df222Module {
	gomod := "module " + mod + "\n\ngo 1.21\n"
	if len(requires) > 0 {
		gomod += "\nrequire (\n"
		for _, r := range requires {
			gomod += "\t" + r + "\n"
		}
		gomod += ")\n"
	}
	files := map[string][]byte{mod + "@" + version + "/go.mod": []byte(gomod)}
	for p, c := range src {
		files[mod+"@"+version+"/"+p] = []byte(c)
	}
	m := &df222Module{path: mod, version: version, mod: []byte(gomod), zip: df222Zip(t, files), zipFiles: files,
		info: fmt.Appendf(nil, `{"Version":%q,"Time":"2026-01-02T03:04:05Z"}`, version)}
	return m
}

func (m *df222Module) sum() string {
	return fmt.Sprintf("%s %s %s\n%s %s/go.mod %s\n", m.path, m.version, df222H1(m.zipFiles), m.path, m.version, df222H1(map[string][]byte{"go.mod": m.mod}))
}

func (m *df222Module) dir() string { return psGoEscape(m.path) + "/@v/" + psGoEscape(m.version) }

// df222Write puts modules into a directory as GOMODCACHE's cache/download has them, with the files go keeps beside them.
func df222Write(t testing.TB, root string, mods ...*df222Module) {
	for _, m := range mods {
		d := filepath.Join(root, filepath.FromSlash(path.Dir(m.dir())))
		mustOKTB(t, os.MkdirAll(d, 0o755))
		base := filepath.Join(root, filepath.FromSlash(m.dir()))
		for ext, b := range map[string][]byte{".mod": m.mod, ".zip": m.zip, ".info": m.info, ".ziphash": []byte(df222H1(m.zipFiles)), ".lock": nil} {
			mustOKTB(t, os.WriteFile(base+ext, b, 0o644))
		}
		mustOKTB(t, os.WriteFile(filepath.Join(d, "list"), []byte(m.version+"\n"), 0o644))
	}
}

func df222Build(t testing.TB, s *Store, q PackagesBuild) *PackagesBuilt {
	t.Helper()
	q.Version, q.hostDirs = packagesAPI, true
	res, err := s.PackagesBuild(context.Background(), q)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return res
}

func df222Head(t testing.TB, s *Store, tree string, gen uint64) *PackageSetHead {
	t.Helper()
	g, err := s.psOpen(tree, gen)
	mustOKTB(t, err)
	defer g.close()
	return g.head
}

func df222Gens(t testing.TB, s *Store, tree string) int {
	g, err := s.FileTreeGenerations(tree)
	if errors.Is(err, errNoSuchFileTree) {
		return 0
	}
	mustOKTB(t, err)
	return len(g)
}

// df222Wheel is a wheel of a project with its METADATA (and a RECORD that nobody reads here).
func df222Wheel(t testing.TB, name, version string, requires ...string) (string, []byte, []byte) {
	dist := strings.ReplaceAll(name, "-", "_")
	meta := fmt.Sprintf("Metadata-Version: 2.1\nName: %s\nVersion: %s\nRequires-Python: >=3.8\n", name, version)
	for _, r := range requires {
		meta += "Requires-Dist: " + r + "\n"
	}
	meta += "\nA project.\n"
	files := map[string][]byte{dist + "/__init__.py": fmt.Appendf(nil, "VERSION = %q\n", version), dist + "-" + version + ".dist-info/METADATA": []byte(meta),
		dist + "-" + version + ".dist-info/WHEEL": []byte("Wheel-Version: 1.0\nRoot-Is-Purelib: true\nTag: py3-none-any\n")}
	return dist + "-" + version + "-py3-none-any.whl", df222Zip(t, files), []byte(meta)
}

func df222Sdist(t testing.TB, name, version string) (string, []byte) {
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	stem := strings.ReplaceAll(name, "-", "_") + "-" + version
	for p, c := range map[string]string{stem + "/PKG-INFO": fmt.Sprintf("Metadata-Version: 2.2\nName: %s\nVersion: %s\n", name, version), stem + "/setup.py": "pass\n"} {
		tw.WriteHeader(&tar.Header{Name: p, Size: int64(len(c)), Mode: 0o644, Typeflag: tar.TypeReg})
		tw.Write([]byte(c))
	}
	tw.Close()
	var g bytes.Buffer
	zw := gzip.NewWriter(&g)
	zw.Write(b.Bytes())
	zw.Close()
	return stem + ".tar.gz", g.Bytes()
}

// df222Sync makes a tree's head equal to a host directory, as `tree sync` does.
func df222Sync(t testing.TB, s *Store, tree, dir string) {
	t.Helper()
	w, err := s.FileTreeOpen(tree, 0)
	mustOKTB(t, err)
	defer w.Close()
	_, err = w.SyncDir(dir, "", FileTreeSyncOptions{})
	mustOKTB(t, err)
	_, err = w.Commit()
	mustOKTB(t, err)
}

func df222Sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// ---- tests --------------------------------------------------------------------------------------------

// TestDF222Closure: a lock is held only with every file it names, by its hash; a version's bytes never change; nothing is committed
// otherwise. go.sum's hashes are the model's dirhash, so the engine's h1 is checked against an implementation of its own.
func TestDF222Closure(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a1 := df222Mod(t, "example.com/a", "v1.0.0", nil, map[string]string{"a.go": "package a\n"})
	b1 := df222Mod(t, "example.com/B", "v1.2.0", []string{"example.com/a v1.0.0"}, map[string]string{"b.go": "package b\n", "sub/c.go": "package sub\n"})
	src := t.TempDir()
	df222Write(t, filepath.Join(src, "cache", "download"), a1, b1)
	lock := []byte(a1.sum() + b1.sum())
	tree := newUUIDv7()
	res := df222Build(t, s, PackagesBuild{Tree: tree, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: lock}}})
	if res.Status != "committed" || res.Members != 2 || res.Files != 6 || res.Ignored != 6 || res.Locks != 1 {
		t.Fatalf("first build: %+v", res)
	}
	h := df222Head(t, s, tree, 0)
	if got := h.Content[0]; got.Name != "example.com/B" || got.file("zip").Path != "go/example.com/!b/@v/v1.2.0.zip" || !slices.Equal(got.Requires, []string{"example.com/a v1.0.0"}) {
		t.Fatalf("member %+v", got)
	}
	if len(h.Locks[0].Needs) != 4 {
		t.Fatalf("lock needs %v", h.Locks[0].Needs)
	}
	if v, err := s.PackagesVerify(context.Background(), tree, 0); err != nil || !v.OK {
		t.Fatalf("verify: %+v %v", v, err)
	}
	if again := df222Build(t, s, PackagesBuild{Tree: tree, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: lock}}}); again.Status != "unchanged" ||
		again.Generation != 1 || again.Same != 6 || df222Gens(t, s, tree) != 1 {
		t.Fatalf("the same build again: %+v", again)
	}
	refused := func(q PackagesBuild, want string) {
		t.Helper()
		q.Version, q.hostDirs, q.Tree = packagesAPI, true, cmpOr(q.Tree, tree)
		before := df222Gens(t, s, q.Tree)
		r, err := s.PackagesBuild(context.Background(), q)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %+v %v", want, r, err)
		}
		if df222Gens(t, s, q.Tree) != before {
			t.Fatalf("%s: a refused build committed", want)
		}
	}
	// A lock that names a member the set lacks; one that names other bytes.
	c1 := df222Mod(t, "example.com/c", "v0.1.0", nil, nil)
	refused(PackagesBuild{Locks: []PackageLockIn{{Name: "more.sum", Data: []byte(c1.sum())}}}, "closure is not complete, 2 missing")
	plan, err := s.PackagesBuild(context.Background(), PackagesBuild{Version: packagesAPI, Tree: tree, DryRun: true, Locks: []PackageLockIn{{Name: "more.sum", Data: []byte(c1.sum())}}})
	if err != nil || plan.Status != "incomplete" || !slices.Equal(plan.Missing, []string{"more.sum: go example.com/c v0.1.0 zip", "more.sum: go example.com/c v0.1.0 mod"}) {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	bad := strings.Replace(a1.sum(), "h1:", "h1:X", 1)
	refused(PackagesBuild{Locks: []PackageLockIn{{Name: "bad.sum", Data: []byte(bad)}}}, "the lock (line 1) says")
	// Other bytes for a version the set has; also in a second source of the same build.
	a1x := df222Mod(t, "example.com/a", "v1.0.0", nil, map[string]string{"a.go": "package a // changed\n"})
	other := t.TempDir()
	df222Write(t, other, a1x)
	refused(PackagesBuild{Sources: []PackageSource{{Dir: other}}}, "the set has other bytes for this version")
	refused(PackagesBuild{Tree: newUUIDv7(), Sources: []PackageSource{{Dir: src}, {Dir: other}}}, "have other bytes for it")
	// A zip of another module, a go.mod of another path, an .info of another version.
	wrong := t.TempDir()
	z := df222Mod(t, "example.com/z", "v1.0.0", nil, nil)
	df222Write(t, wrong, z)
	mustOK(t, os.WriteFile(filepath.Join(wrong, "example.com/z/@v/v1.0.0.zip"), a1.zip, 0o644))
	refused(PackagesBuild{Tree: newUUIDv7(), Sources: []PackageSource{{Dir: wrong}}}, `the zip holds "example.com/a@v1.0.0/`)
	mustOK(t, os.WriteFile(filepath.Join(wrong, "example.com/z/@v/v1.0.0.zip"), z.zip, 0o644))
	mustOK(t, os.WriteFile(filepath.Join(wrong, "example.com/z/@v/v1.0.0.mod"), a1.mod, 0o644))
	refused(PackagesBuild{Tree: newUUIDv7(), Sources: []PackageSource{{Dir: wrong}}}, `its go.mod says module "example.com/a"`)
	mustOK(t, os.WriteFile(filepath.Join(wrong, "example.com/z/@v/v1.0.0.mod"), z.mod, 0o644))
	mustOK(t, os.WriteFile(filepath.Join(wrong, "example.com/z/@v/v1.0.0.info"), []byte(`{"Version":"v1.0.1"}`), 0o644))
	refused(PackagesBuild{Tree: newUUIDv7(), Sources: []PackageSource{{Dir: wrong}}}, ".info is not of this version")
	// Removing a member a lock needs is refused; with the lock dropped it goes, and prune takes what no lock names.
	refused(PackagesBuild{Remove: []string{"go:example.com/a@v1.0.0"}}, "closure is not complete")
	res = df222Build(t, s, PackagesBuild{Tree: tree, Remove: []string{"go:example.com/a@v1.0.0"}, Unlock: []string{"app.sum"}})
	if res.Members != 1 || res.Removed != 1 || res.Locks != 0 {
		t.Fatalf("remove: %+v", res)
	}
	// A server reads no directories of its host.
	if _, err := s.PackagesBuild(context.Background(), PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Sources: []PackageSource{{Dir: src}}}); err == nil || !strings.Contains(err.Error(), "reads no directories") {
		t.Fatalf("a directory without hostDirs: %v", err)
	}
	for _, x := range []string{"x y z", "example.com/a v1 h1:", "example.com/a v1.0.0 h1:x extra"} {
		if _, _, _, err := psParseLock([]byte(x), "go"); err == nil {
			t.Fatalf("lock %q was read", x)
		}
	}
}

// TestDF222Histories: generations that add, bump and drop versions from host directories and trees. Each has the root of a fresh
// build of its own export, files a tree source shares with the base are not read, and only new files are taken.
func TestDF222Histories(t *testing.T) {
	ctx := context.Background()
	for seed := range uint64(4) {
		r := rand.New(rand.NewPCG(seed, 222))
		s := df163Open(t, t.TempDir())
		tree, stage := newUUIDv7(), ""
		var all []*df222Module
		for i := range 6 {
			for v := range 3 {
				all = append(all, df222Mod(t, fmt.Sprintf("example.com/m%d", i), fmt.Sprintf("v1.%d.%d", v, r.IntN(3)),
					nil, map[string]string{"x.go": strings.Repeat(fmt.Sprintf("// %d %d %d\n", seed, i, v), 1+r.IntN(4000))}))
			}
		}
		for step := range 6 {
			pick := map[string]*df222Module{}
			for _, m := range all {
				if r.IntN(3) == 0 {
					pick[m.path] = m // one version of each module that is picked
				}
			}
			mods := slices.Collect(maps.Values(pick))
			sort.Slice(mods, func(i, j int) bool { return mods[i].path < mods[j].path })
			var lock string
			for _, m := range mods {
				lock += m.sum()
			}
			dir := t.TempDir()
			df222Write(t, dir, mods...)
			q := PackagesBuild{Tree: tree, Locks: []PackageLockIn{{Name: "job", Data: []byte(lock)}}, Prune: true}
			useTree := step%2 == 1
			if useTree { // the directory as a tree, synced as the server would get it
				if stage == "" {
					rt, err := s.FileTreeCreate()
					mustOK(t, err)
					stage = rt.Tree
				}
				df222Sync(t, s, stage, dir)
				q.Sources = []PackageSource{{Tree: stage}}
			} else {
				q.Sources = []PackageSource{{Dir: dir}}
			}
			res := df222Build(t, s, q)
			prev := (*PackageSetHead)(nil)
			if res.Base > 0 {
				prev = df222Head(t, s, tree, res.Base)
			}
			h := df222Head(t, s, tree, 0)
			if h.Members != len(mods) {
				t.Fatalf("seed %d step %d: %d members, %d picked", seed, step, h.Members, len(mods))
			}
			newFiles := 0
			for _, m := range mods {
				if prev == nil || !slices.ContainsFunc(prev.Content, func(x PackageMember) bool { return x.Name == m.path && x.Version == m.version }) {
					newFiles += 3
				}
			}
			if res.Taken != newFiles || res.Same != 3*len(mods)-newFiles || res.Extended != 0 {
				t.Fatalf("seed %d step %d: %+v, %d files are new", seed, step, res, newFiles)
			}
			if useTree && prev != nil && step > 1 && res.Read != newFiles {
				t.Fatalf("seed %d step %d: %d files read, %d new: what the base shares by extents is read again", seed, step, res.Read, newFiles)
			}
			if v, err := s.PackagesVerify(ctx, tree, 0); err != nil || !v.OK {
				t.Fatalf("seed %d step %d: %+v %v", seed, step, v, err)
			}
			// The export, built afresh elsewhere, has the same root; checked by itself.
			out := filepath.Join(t.TempDir(), "x")
			pr, pw := io.Pipe()
			go func() { pw.CloseWithError(s.PackagesExport(ctx, tree, 0, "", pw, nil)) }()
			_, err := psExtract(pr, out)
			mustOK(t, err)
			if v, err := PackagesCheck(ctx, out); err != nil || !v.OK {
				t.Fatalf("check: %+v %v", v, err)
			}
			fresh := df222Build(t, df163Open(t, t.TempDir()), PackagesBuild{Tree: newUUIDv7(), Sources: []PackageSource{{Dir: out}}, Locks: q.Locks})
			if fresh.Root != h.Root {
				t.Fatalf("seed %d step %d: a fresh build of the export has root %s, the set %s", seed, step, fresh.Root, h.Root)
			}
		}
	}
}

// TestDF222Python: wheels and source distributions by name and hash, conditional requirements, only what a lock names, the simple pages.
func TestDF222Python(t *testing.T) {
	ctx := context.Background()
	s := df163Open(t, t.TempDir())
	src := t.TempDir()
	put := func(name string, b []byte) string {
		mustOK(t, os.WriteFile(filepath.Join(src, name), b, 0o644))
		return df222Sha(b)
	}
	w1, b1, meta1 := df222Wheel(t, "Zero_Lib", "1.0", "tiny-dep>=2")
	h1 := put(w1, b1)
	w2, b2, _ := df222Wheel(t, "tiny-dep", "2.1")
	h2 := put(w2, b2)
	sd, sb := df222Sdist(t, "tiny-dep", "2.1")
	h3 := put(sd, sb)
	w4, b4, _ := df222Wheel(t, "unused", "0.1")
	put(w4, b4)
	lock := fmt.Sprintf("# by hand\nzero-lib==1.0 \\\n    --hash=sha256:%s\ntiny_dep==2.1 --hash=sha256:%s \\\n --hash=sha256:%s\nwindows-only==9 ; sys_platform == \"win32\" --hash=sha256:%s\n",
		h1, h2, h3, strings.Repeat("0", 64))
	tree := newUUIDv7()
	res := df222Build(t, s, PackagesBuild{Tree: tree, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "req.txt", Data: []byte(lock)}}, Only: true})
	if res.Members != 2 || res.Files != 5 || res.Skipped != 1 || len(res.Conditional) != 1 {
		t.Fatalf("build: %+v", res)
	}
	h := df222Head(t, s, tree, 0)
	zero := h.Content[1]
	if zero.Name != "zero-lib" || zero.file("metadata") == nil || zero.file("metadata").SHA256 != df222Sha(meta1) || !slices.Equal(zero.Requires, []string{"tiny-dep>=2"}) {
		t.Fatalf("zero-lib: %+v", zero)
	}
	g, err := s.psOpen(tree, 0)
	mustOK(t, err)
	page, err := treeReadAll(g.rd, "pypi/simple/tiny-dep/index.html", 1<<20)
	g.close()
	mustOK(t, err)
	for _, want := range []string{"../../files/" + sd + "#sha256=" + h3 + `" data-requires-python`, "../../files/" + w2 + "#sha256=" + h2 + `" data-requires-python="&gt;=3.8" data-dist-info-metadata="sha256=`} {
		if sd != "" && !strings.Contains(string(page), want) && !strings.Contains(want, sd) {
			t.Fatalf("page lacks %q:\n%s", want, page)
		}
	}
	if !strings.Contains(string(page), w2+"#sha256="+h2) || !strings.Contains(string(page), sd+"#sha256="+h3) {
		t.Fatalf("page:\n%s", page)
	}
	if v, err := s.PackagesVerify(ctx, tree, 0); err != nil || !v.OK {
		t.Fatalf("verify: %+v %v", v, err)
	}
	// A wheel whose METADATA names another project is refused; a hash the lock does not have is missing.
	bad := t.TempDir()
	_, bb, _ := df222Wheel(t, "other", "1.0")
	mustOK(t, os.WriteFile(filepath.Join(bad, "zero_lib-1.0-py3-none-any.whl"), bb, 0o644))
	if _, err := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, hostDirs: true, Tree: newUUIDv7(), Sources: []PackageSource{{Dir: bad}}}); err == nil || !strings.Contains(err.Error(), "its metadata names") {
		t.Fatalf("other METADATA: %v", err)
	}
	if _, err := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, hostDirs: true, Tree: newUUIDv7(), Sources: []PackageSource{{Dir: src}},
		Locks: []PackageLockIn{{Name: "x", Data: fmt.Appendf(nil, "unused==0.1 --hash=sha256:%s\n", h1)}}}); err == nil || !strings.Contains(err.Error(), "no file with a hash of the lock") {
		t.Fatalf("other hash: %v", err)
	}
	for _, x := range []string{"zero-lib>=1.0 --hash=sha256:" + h1, "zero-lib==1.0", "-r other.txt", "zero-lib==1.0 --hash=md5:abc"} {
		if _, _, _, err := psParseLock([]byte(x), "pypi"); err == nil {
			t.Fatalf("lock %q was read", x)
		}
	}
	// Served: PEP 503 and PEP 691, a redirect to the normalized name, and the metadata file.
	x := newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
		g, err := s.psOpen(tree, 0)
		if err != nil {
			return nil, err
		}
		b, err := treeReadAll(g.rd, p, 1<<30)
		g.close()
		return io.NopCloser(bytes.NewReader(b)), err
	})
	ts := httptest.NewServer(x)
	defer ts.Close()
	get := func(p, accept string) (int, string) {
		req, _ := http.NewRequest("GET", ts.URL+p, nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := http.DefaultClient.Do(req)
		mustOK(t, err)
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if c, b := get("/simple/Zero.Lib/", ""); c != 200 || !strings.Contains(b, w1) {
		t.Fatalf("redirected page: %d %s", c, b)
	}
	c, b := get("/simple/tiny-dep/", "application/vnd.pypi.simple.v1+json")
	var page691 struct {
		Files []struct {
			Filename string            `json:"filename"`
			Hashes   map[string]string `json:"hashes"`
		} `json:"files"`
	}
	if mustOK(t, json.Unmarshal([]byte(b), &page691)); c != 200 || len(page691.Files) != 2 || page691.Files[0].Filename != w2 || page691.Files[0].Hashes["sha256"] != h2 {
		t.Fatalf("json page: %d %s", c, b)
	}
	if c, b := get("/files/"+w1+".metadata", ""); c != 200 || b != string(meta1) {
		t.Fatalf("metadata: %d %q", c, b)
	}
	if c, _ := get("/files/"+w4, ""); c != 404 {
		t.Fatalf("a file of no member: %d", c)
	}
}

// TestDF222Tampered: a damaged file is found by check, refused by an export while it is written, and served to nobody.
func TestDF222Tampered(t *testing.T) {
	ctx := context.Background()
	s := df163Open(t, t.TempDir())
	a := df222Mod(t, "example.com/a", "v1.0.0", nil, map[string]string{"a.go": strings.Repeat("package a\n", 500)})
	src := t.TempDir()
	df222Write(t, src, a)
	tree := newUUIDv7()
	df222Build(t, s, PackagesBuild{Tree: tree, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "l", Data: []byte(a.sum())}}})
	var tarb bytes.Buffer
	mustOK(t, s.PackagesExport(ctx, tree, 0, "", &tarb, nil))
	out := filepath.Join(t.TempDir(), "x")
	_, err := psExtract(bytes.NewReader(tarb.Bytes()), out)
	mustOK(t, err)
	zip := filepath.Join(out, "go/example.com/a/@v/v1.0.0.zip")
	b, _ := os.ReadFile(zip)
	b[len(b)/2] ^= 1
	mustOK(t, os.WriteFile(zip, b, 0o644))
	if v, err := PackagesCheck(ctx, out); err != nil || v.OK || len(v.Bad) == 0 {
		t.Fatalf("check of a damaged zip: %+v %v", v, err)
	}
	// The same byte changed in the tar: the extraction leaves nothing.
	raw := tarb.Bytes()
	i := bytes.Index(raw, a.zip)
	raw[i+len(a.zip)/2] ^= 1
	out2 := filepath.Join(t.TempDir(), "y")
	if _, err := psExtract(bytes.NewReader(raw), out2); err == nil {
		t.Fatal("a damaged tar was extracted")
	}
	if _, err := os.Stat(out2); err == nil {
		t.Fatal("a refused extraction left its directory")
	}
	// Served from the damaged directory: the client never receives the whole body.
	h, _ := parsePackageHead(mustReadFile(t, filepath.Join(out, psHeadFile)))
	ts := httptest.NewServer(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(out, filepath.FromSlash(p)))
	}))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/go/example.com/a/@v/v1.0.0.zip")
	if err == nil {
		got, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr == nil && int64(len(got)) == int64(len(a.zip)) {
			t.Fatalf("a damaged zip was served whole")
		}
	}
	if resp, err := http.Get(ts.URL + "/go/example.com/a/@v/v1.0.0.mod"); err != nil || resp.StatusCode != 200 {
		t.Fatalf("an intact file: %v", err)
	}
}

func mustReadFile(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	mustOK(t, err)
	return b
}

// TestDF222Server: the route, the S3 names serve reads through, a lock's closure, and the go command offline: go.sum is the go
// command's, written from a file proxy of the fixtures; then a build with an empty module cache from serve and from an export.
func TestDF222Server(t *testing.T) {
	ctx := context.Background()
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	a1 := df222Mod(t, "example.com/Alpha", "v1.0.0", nil, map[string]string{"alpha.go": "package alpha\n\nfunc F() int { return 1 }\n"})
	a2 := df222Mod(t, "example.com/Alpha", "v1.1.0", nil, map[string]string{"alpha.go": "package alpha\n\nfunc F() int { return 2 }\n"})
	b1 := df222Mod(t, "example.com/beta", "v0.3.0", []string{"example.com/Alpha v1.0.0"},
		map[string]string{"beta.go": "package beta\n\nimport \"example.com/Alpha\"\n\nfunc G() int { return alpha.F() + 10 }\n"})
	old := df222Mod(t, "example.com/old", "v2.0.0+incompatible", nil, map[string]string{"old.go": "package old\n"})
	mirror := t.TempDir()
	df222Write(t, mirror, a1, a2, b1, old)
	// The mirror as a tree on the server, then a set built from it over HTTP.
	stage, err := s.FileTreeCreate()
	mustOK(t, err)
	df222Sync(t, s, stage.Tree, mirror)
	set := newUUIDv7()
	build := func(q PackagesBuild) (*PackagesBuilt, error) {
		q.Version = packagesAPI
		body, _ := json.Marshal(q)
		r := &PackagesBuilt{}
		return r, viewSend(peer, http.MethodPost, zeros3PackagesPath, body, r)
	}
	if _, err := build(PackagesBuild{Tree: set, Sources: []PackageSource{{Dir: mirror}}}); err == nil || !strings.Contains(err.Error(), "reads no directories") {
		t.Fatalf("a directory over HTTP: %v", err)
	}
	res, err := build(PackagesBuild{Tree: set, Sources: []PackageSource{{Tree: stage.Tree}}})
	if err != nil || res.Members != 4 {
		t.Fatalf("build: %+v %v", res, err)
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	app := t.TempDir()
	mustOK(t, os.WriteFile(filepath.Join(app, "go.mod"), []byte("module app\n\ngo 1.21\n\nrequire example.com/beta v0.3.0\n"), 0o644))
	mustOK(t, os.WriteFile(filepath.Join(app, "app.go"), []byte("package app\n\nimport \"example.com/beta\"\n\nvar X = beta.G()\n"), 0o644))
	gocmd := func(proxy string, args ...string) string {
		t.Helper()
		cmd := exec.Command(gobin, args...)
		cmd.Dir = app
		cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool {
			return strings.HasPrefix(e, "GOFLAGS=") || strings.HasPrefix(e, "GOPROXY=") || strings.HasPrefix(e, "GOMODCACHE=")
		}), "GOPROXY="+proxy, "GOMODCACHE="+t.TempDir(), "GOFLAGS=-modcacherw", "GOSUMDB=off", "GOTOOLCHAIN=local", "GOWORK=off", "CGO_ENABLED=0",
			"HTTPS_PROXY=http://127.0.0.1:9", "HTTP_PROXY=http://127.0.0.1:9", "NO_PROXY=127.0.0.1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %v with %s: %v\n%s", args, proxy, err, out)
		}
		return string(out)
	}
	gocmd("file://"+filepath.ToSlash(mirror), "mod", "tidy")
	gosum := mustReadFile(t, filepath.Join(app, "go.sum"))
	if !bytes.Contains(gosum, []byte(df222H1(b1.zipFiles))) {
		t.Fatalf("go.sum of the go command:\n%s", gosum)
	}
	res, err = build(PackagesBuild{Tree: set, Locks: []PackageLockIn{{Name: "app.sum", Data: gosum}}})
	if err != nil || res.Unread != 0 || res.Read != 0 || res.Locks != 1 {
		t.Fatalf("the go command's lock: %+v %v", res, err)
	}
	x, err := psServerFor(peer, set, 0, "app.sum")
	mustOK(t, err)
	ts := httptest.NewServer(x)
	defer ts.Close()
	gocmd(ts.URL+"/go", "build", "./...")
	if x.stats.Files < 4 || x.stats.Failed != 0 || x.stats.Missing != 0 {
		t.Fatalf("served: %+v", x.stats)
	}
	if c, _ := http.Get(ts.URL + "/go/example.com/!alpha/@v/v1.1.0.zip"); c.StatusCode != 404 {
		t.Fatalf("a version outside the lock's closure was served: %d", c.StatusCode)
	}
	// All of the head through the S3 names: a version with "+", a module path with upper case.
	all, err := psServerFor(peer, set, 0, "")
	mustOK(t, err)
	ta := httptest.NewServer(all)
	defer ta.Close()
	for p, want := range map[string][]byte{"/go/example.com/old/@v/v2.0.0+incompatible.zip": old.zip, "/go/example.com/!alpha/@v/v1.1.0.mod": a2.mod,
		"/go/example.com/!alpha/@v/list": []byte("v1.0.0\nv1.1.0\n"), "/go/example.com/!alpha/@latest": a2.info} {
		resp, err := http.Get(ta.URL + p)
		mustOK(t, err)
		got, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !bytes.Equal(got, want) {
			t.Fatalf("%s: %d %q", p, resp.StatusCode, got)
		}
	}
	// An export of the closure, read by file://.
	resp, err := peer.signAndDoStream(ctx, http.MethodGet, zeros3PackagesPath+"/export?tree="+set+"&lock=app.sum", nil, nil)
	mustOK(t, err)
	out := filepath.Join(t.TempDir(), "x")
	h, err := psExtract(resp.Body, out)
	resp.Body.Close()
	mustOK(t, err)
	if h.Members != 2 || h.Parents[0].Relation != "selected" {
		t.Fatalf("selection: %+v", h)
	}
	gocmd("file://"+filepath.ToSlash(filepath.Join(out, "go")), "build", "./...")
	var d PackagesDiff
	mustOK(t, viewSend(peer, http.MethodGet, zeros3PackagesPath+"/diff?tree="+set+"&generation=1&with_generation=2", nil, &d))
	if len(d.Added) != 0 || !slices.Equal(d.LocksAdded, []string{"app.sum"}) {
		t.Fatalf("diff: %+v", d)
	}
}

// FuzzDF222Lock: no lock, name or path crashes the readers, and what they accept is what the names say.
func FuzzDF222Lock(f *testing.F) {
	for _, s := range []string{"example.com/a v1.0.0 h1:abc=\nexample.com/a v1.0.0/go.mod h1:def=\n", "x==1 --hash=sha256:" + strings.Repeat("a", 64), "go/example.com/!a/@v/v1.0.0.zip",
		"cache/download/example.com/a/@v/v1.0.0+incompatible.info", "pypi/files/a_b-1.0-py3-none-any.whl", "z-0.1.tar.gz"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, eco := range []string{"", "go", "pypi"} {
			if e, needs, _, err := psParseLock([]byte(s), eco); err == nil {
				for _, n := range needs {
					if psCheckName(e, n.name, n.version) != nil {
						t.Fatalf("lock %q gave %+v", s, n)
					}
				}
			}
		}
		if eco, name, version, kind, ok := psClassify(s); ok {
			m := &PackageMember{Ecosystem: eco, Name: name, Version: version}
			if p := psFilePath(m, PackageFile{Kind: kind, Path: psPyFiles + path.Base(s)}); p == "" || psCheckName(eco, name, version) != nil {
				t.Fatalf("%q classified as %s %s %s %s", s, eco, name, version, kind)
			}
		}
		if u, ok := psGoUnescape(s); ok && psGoEscape(u) != s {
			t.Fatalf("escape(unescape(%q)) = %q", s, psGoEscape(u))
		}
	})
}
