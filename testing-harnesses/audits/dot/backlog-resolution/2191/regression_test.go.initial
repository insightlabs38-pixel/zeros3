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
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativePackageChecksumProof2191(t *testing.T) {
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
	// Old source (incidental cache files) remains byte-compatible and does not
	// advertise checksum availability. Explicit canonical source is separate.
	old, e := s.psOpen(set.Tree, set.Generation)
	must(e)
	defer old.close()
	oldServer := newPSServer(old.head, func(_ context.Context, p string) (io.ReadCloser, error) {
		f, e := old.rd.Open(p)
		if e != nil {
			return nil, e
		}
		return io.NopCloser(io.NewSectionReader(f, 0, f.Info.Size)), nil
	})
	w := httptest.NewRecorder()
	oldServer.ServeHTTP(w, httptest.NewRequest("GET", "/go/sumdb/sum.golang.org/supported", nil))
	if w.Code != 404 {
		t.Fatal("old set advertises proof support")
	}
	source := t.TempDir()
	want := map[string]string{}
	var total int64
	for _, q := range closure.Paths {
		if !strings.HasPrefix(q.Path, "sumdb/sum.golang.org/") {
			continue
		}
		b, e := os.ReadFile(filepath.Join(cache, filepath.FromSlash(q.Path)))
		must(e)
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != q.SHA256 || int64(len(b)) != q.Bytes {
			t.Fatal("actual public proof source differs")
		}
		p := "go/" + q.Path
		want[p] = q.SHA256
		total += q.Bytes
		dst := filepath.Join(source, filepath.FromSlash(p))
		must(os.MkdirAll(filepath.Dir(dst), 0755))
		must(os.WriteFile(dst, b, 0644))
	}
	if len(want) != 20 || total != 127711 {
		t.Fatal("expected actual all-order union", len(want), total)
	}
	next, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: set.Tree, Expect: set.Generation, hostDirs: true, Only: true, Prune: true, Sources: []PackageSource{{Dir: source}}})
	must(e)
	if next.Root == set.Root {
		t.Fatal("proof bytes not committed in root")
	}
	g, e := s.psOpen(next.Tree, next.Generation)
	must(e)
	defer g.close()
	for _, m := range g.head.Content {
		if m.Ecosystem == "go-proof" {
			if len(m.Files) != len(want) {
				t.Fatal("proof membership")
			}
			for _, f := range m.Files {
				if want[f.Path] != f.SHA256 {
					t.Fatal("proof digest")
				}
			}
		}
	}
	pv, e := s.PackagesVerify(ctx, next.Tree, next.Generation)
	must(e)
	if !pv.OK {
		t.Fatal(pv)
	}
	oldV, e := s.PackagesVerify(ctx, set.Tree, set.Generation)
	must(e)
	if !oldV.OK || oldV.Root != set.Root {
		t.Fatal("old set changed")
	}
	again, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: next.Tree, Expect: next.Generation, hostDirs: true, Only: true, Sources: []PackageSource{{Dir: source}}})
	must(e)
	if again.Generation != next.Generation {
		t.Fatal("duplicate proof changes generation")
	}
	h, e := psSelect(next.Tree, next.Generation, g.head, "go.sum")
	must(e)
	if len(h.Locks) != 1 || len(h.Locks[0].Needs) != 6+len(want) {
		t.Fatal("selected proof closure", h.Locks)
	}
	var archive bytes.Buffer
	must(s.PackagesExport(ctx, next.Tree, next.Generation, "go.sum", &archive, nil))
	outDir := filepath.Join(t.TempDir(), "export")
	parsed, e := psExtract(&archive, outDir)
	must(e)
	if parsed.Root != h.Root {
		t.Fatal("export root")
	}
	pv, e = PackagesCheck(ctx, outDir)
	must(e)
	if !pv.OK {
		t.Fatal(pv)
	}
	rebuilt, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Only: true, Prune: true, Sources: []PackageSource{{Dir: outDir}}, Locks: []PackageLockIn{{Name: "go.sum", Ecosystem: "go", Data: []byte(lock.String())}}})
	must(e)
	if rebuilt.Root != h.Root {
		t.Fatal("selected fresh rebuild", rebuilt.Root, h.Root)
	}
	native := newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
		f, e := g.rd.Open(p)
		if e != nil {
			return nil, e
		}
		return io.NopCloser(io.NewSectionReader(f, 0, f.Info.Size)), nil
	})
	exported := newPSServer(parsed, func(_ context.Context, p string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(outDir, filepath.FromSlash(p)))
	})
	for _, server := range []*psServer{native, exported} {
		srv := httptest.NewServer(server)
		for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			scratch := t.TempDir()
			env := map[string]string{}
			for _, x := range os.Environ() {
				k, v, ok := strings.Cut(x, "=")
				if ok {
					env[k] = v
				}
			}
			for k, v := range map[string]string{"GOENV": "off", "GOTOOLCHAIN": "local", "GOPATH": scratch + "/gopath", "GOMODCACHE": scratch + "/modcache", "GOCACHE": scratch + "/gocache", "GOPROXY": srv.URL + "/go", "GOSUMDB": "sum.golang.org", "GONOSUMDB": "none", "GONOPROXY": "none", "GOPRIVATE": "", "GOWORK": "off", "GOFLAGS": "-modcacherw", "NO_PROXY": "localhost,127.0.0.1", "HTTP_PROXY": "http://127.0.0.1:1", "HTTPS_PROXY": "http://127.0.0.1:1"} {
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
		srv.Close()
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual old native package root=%s proof-bound root=%s selected root=%s records=%d bytes=%d 36 official Go downloads in six orders across native and export servers, built-in trust", set.Root, next.Root, h.Root, len(want), total)
}
