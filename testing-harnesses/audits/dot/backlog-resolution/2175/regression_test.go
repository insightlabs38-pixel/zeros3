package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeOfflineSumDB2175(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies"
	cache := "/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download"
	goBin := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go"
	raw, e := os.ReadFile(dir + "/2173/results.json")
	must(e)
	var r []struct {
		Prefix, Sequential bool
		Module             string
		Exit               int
		Result             struct{ Path, Version, Sum, GoModSum string }
	}
	must(json.Unmarshal(raw, &r))
	type module struct{ arg, sum, modsum string }
	var mods []module
	var lock strings.Builder
	for _, x := range r {
		if x.Prefix || x.Sequential {
			continue
		}
		if x.Exit != 0 {
			t.Fatal("reference receipt failed")
		}
		mods = append(mods, module{x.Module, x.Result.Sum, x.Result.GoModSum})
		fmt.Fprintf(&lock, "%s %s %s\n%s %s/go.mod %s\n", x.Result.Path, x.Result.Version, x.Result.Sum, x.Result.Path, x.Result.Version, x.Result.GoModSum)
	}
	if len(mods) != 3 {
		t.Fatal(mods)
	}
	raw, e = os.ReadFile(dir + "/2174/results.json")
	must(e)
	var closure struct {
		Paths []struct {
			Path, SHA256 string
			Bytes        int64
		}
	}
	must(json.Unmarshal(raw, &closure))
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	set, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Create: true, Tree: newUUIDv7(), hostDirs: true, Only: true, Sources: []PackageSource{{Dir: cache}}, Locks: []PackageLockIn{{Name: "go.sum", Ecosystem: "go", Data: []byte(lock.String())}}})
	must(e)
	v, e := s.PackagesVerify(ctx, set.Tree, set.Generation)
	must(e)
	if !v.OK {
		t.Fatal(v)
	}
	gen, e := s.psOpen(set.Tree, set.Generation)
	must(e)
	defer gen.close()
	// Separate test-only file tree preserves public signed proof bytes. Do not
	// imply they are committed by the package head (future native architecture).
	proofID := newUUIDv7()
	want := map[string]string{}
	var ops []FileTreeOp
	dirs := map[string]bool{}
	var total int64
	for _, q := range closure.Paths {
		if !strings.HasPrefix(q.Path, "sumdb/sum.golang.org/") {
			continue
		}
		p := q.Path
		raw, e := os.ReadFile(filepath.Join(cache, filepath.FromSlash(p)))
		must(e)
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != q.SHA256 || int64(len(raw)) != q.Bytes {
			t.Fatal("actual checksum record source", p)
		}
		want[p] = q.SHA256
		total += q.Bytes
		for parent := path.Dir(p); parent != "."; parent = path.Dir(parent) {
			dirs[parent] = true
		}
		ops = append(ops, FileTreeOp{Op: "put", Path: p, Data: raw})
	}
	var mk []FileTreeOp
	for p := range dirs {
		mk = append(mk, FileTreeOp{Op: "mkdir", Path: p, All: true})
	}
	slices.SortFunc(mk, func(a, b FileTreeOp) int { return strings.Compare(a.Path, b.Path) })
	ops = append(mk, ops...)
	root, e := s.FileTreeApply(proofID, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			q := ops[i]
			if e := fn(i+1, &q); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	rd, e := s.FileTreeOpenReader(proofID, root.Root.Gen)
	must(e)
	defer rd.Close()
	native := newPSServer(gen.head, func(_ context.Context, p string) (io.ReadCloser, error) {
		f, e := gen.rd.Open(p)
		if e != nil {
			return nil, e
		}
		return io.NopCloser(io.NewSectionReader(f, 0, f.Info.Size)), nil
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "sumdb/sum.golang.org/supported" {
			w.WriteHeader(200)
			return
		}
		if strings.HasPrefix(p, "sumdb/") {
			sha, ok := want[p]
			if !ok {
				http.NotFound(w, r)
				return
			}
			f, e := rd.Open(p)
			if e != nil {
				http.Error(w, "missing", 500)
				return
			}
			b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
			h := sha256.Sum256(b)
			if e != nil || hex.EncodeToString(h[:]) != sha {
				http.Error(w, "mismatch", 500)
				return
			}
			w.Write(b)
			return
		}
		native.ServeHTTP(w, r)
	}))
	defer srv.Close()
	for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		scratch := t.TempDir()
		env := map[string]string{}
		for _, x := range os.Environ() {
			k, v, ok := strings.Cut(x, "=")
			if ok {
				env[k] = v
			}
		}
		for k, v := range map[string]string{"GOENV": "off", "GOTOOLCHAIN": "local", "GOPATH": scratch + "/gopath", "GOMODCACHE": scratch + "/modcache", "GOCACHE": scratch + "/gocache", "GOPROXY": srv.URL, "GOSUMDB": "sum.golang.org", "GONOSUMDB": "none", "GONOPROXY": "none", "GOPRIVATE": "", "GOWORK": "off", "GOFLAGS": "", "NO_PROXY": "localhost,127.0.0.1"} {
			env[k] = v
		}
		var en []string
		for k, v := range env {
			en = append(en, k+"="+v)
		}
		for _, i := range order {
			m := mods[i]
			cmd := exec.CommandContext(ctx, goBin, "mod", "download", "-json", m.arg)
			cmd.Dir = scratch
			cmd.Env = en
			var errOut bytes.Buffer
			cmd.Stderr = &errOut
			out, e := cmd.Output()
			if e != nil {
				t.Fatalf("actual official Go client %s %v: %s %s", m.arg, e, out, errOut.String())
			}
			var v struct{ Sum, GoModSum string }
			must(json.Unmarshal(out, &v))
			if v.Sum != m.sum || v.GoModSum != m.modsum {
				t.Fatal("official client digest mismatch", m, v)
			}
		}
		// Each order uses clean caches. Remove only its generated, reproducible working directory.
		must(os.RemoveAll(scratch))
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual native package root=%s proof-tree=%s records=%d bytes=%d 18 official Go downloads verified all six orders using built-in sumdb trust", set.Root, proofID, len(want), total)
}
