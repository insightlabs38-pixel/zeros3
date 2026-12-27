package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeGoProofReplacement2216(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	root := "/tmp/zs-resume/studies"
	raw, e := os.ReadFile(root + "/2173/results.json")
	must(e)
	var modRows []struct {
		Prefix, Sequential bool
		Exit               int
		Result             struct{ Path, Version, Sum, GoModSum string }
	}
	must(json.Unmarshal(raw, &modRows))
	var lock strings.Builder
	var modules []struct{ arg, sum, h1 string }
	for _, q := range modRows {
		if q.Prefix || q.Sequential {
			continue
		}
		if q.Exit != 0 {
			t.Fatal(q)
		}
		v := q.Result
		fmt.Fprintf(&lock, "%s %s %s\n%s %s/go.mod %s\n", v.Path, v.Version, v.Sum, v.Path, v.Version, v.GoModSum)
		modules = append(modules, struct{ arg, sum, h1 string }{v.Path + "@" + v.Version, v.Sum, v.GoModSum})
	}
	var union struct {
		Paths []struct {
			Path, SHA256 string
			Bytes        int64
		}
	}
	raw, e = os.ReadFile(root + "/2174/results.json")
	must(e)
	must(json.Unmarshal(raw, &union))
	selected := map[string]bool{}
	for _, p := range union.Paths {
		if strings.HasPrefix(p.Path, "sumdb/") {
			selected[p.Path] = true
		}
	}
	var records []struct {
		Path, SHA256, Base64 string
		Bytes                int64
	}
	raw, e = os.ReadFile(root + "/2174/public-proof-records.json")
	must(e)
	must(json.Unmarshal(raw, &records))
	if len(records) != 31 || len(selected) != 20 {
		t.Fatal("actual proof inventory")
	}
	full, small := t.TempDir(), t.TempDir()
	var total int64
	for _, q := range records {
		data, e := base64.StdEncoding.DecodeString(q.Base64)
		must(e)
		if int64(len(data)) != q.Bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != q.SHA256 {
			t.Fatal("actual signed bytes")
		}
		total += q.Bytes
		for _, dir := range []string{full, small} {
			if dir == small && !selected[q.Path] {
				continue
			}
			dst := filepath.Join(dir, "go", filepath.FromSlash(q.Path))
			must(os.MkdirAll(filepath.Dir(dst), 0755))
			must(os.WriteFile(dst, data, 0644))
		}
	}
	if total != 201950 {
		t.Fatal(total)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	old, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, Only: true, hostDirs: true, Sources: []PackageSource{{Dir: "/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download"}, {Dir: small}}, Locks: []PackageLockIn{{Name: "go.sum", Ecosystem: "go", Data: []byte(lock.String())}}})
	must(e)
	if old.Root != "5c2a7b250fc9b7a48d9a83c2669c2f3d42673c4bc8ebc9472374c21d64170ac3" {
		t.Fatal("original proof-bound root drift", old.Root)
	}
	replace := func(base *PackagesBuilt, dir string) *PackagesBuilt {
		r, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: base.Tree, Expect: base.Generation, hostDirs: true, Only: true, Prune: true, Remove: []string{"go-proof:sum.golang.org@v1"}, Sources: []PackageSource{{Dir: dir}}})
		must(e)
		if r.Generation != base.Generation+1 {
			t.Fatal("atomic proof replacement", r)
		}
		return r
	}
	next := replace(old, full)
	if next.Root == old.Root {
		t.Fatal("new proof closure root")
	}
	back := replace(next, small)
	if back.Root != old.Root {
		t.Fatal("exact original proof root restoration", back.Root)
	}
	for _, q := range []*PackagesBuilt{old, next, back} {
		v, e := s.PackagesVerify(ctx, q.Tree, q.Generation)
		must(e)
		if !v.OK || v.Root != q.Root {
			t.Fatal(v)
		}
		g, e := s.psOpen(q.Tree, q.Generation)
		must(e)
		count := 20
		if q == next {
			count = 31
		}
		found := 0
		for _, m := range g.head.Content {
			if m.Ecosystem == "go-proof" {
				found = len(m.Files)
			}
		}
		if found != count || len(g.head.Locks) != 1 || len(g.head.Locks[0].Needs) != 6+count {
			t.Fatal("exact bound record count", found, g.head.Locks)
		}
		var archive bytes.Buffer
		must(s.PackagesExport(ctx, q.Tree, q.Generation, "go.sum", &archive, nil))
		out := filepath.Join(t.TempDir(), "export")
		h, e := psExtract(&archive, out)
		must(e)
		pv, e := PackagesCheck(ctx, out)
		must(e)
		if !pv.OK || h.Root != q.Root {
			t.Fatal("historical exact selected export", pv)
		}
		if q == next {
			srv := httptest.NewServer(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
				return os.Open(filepath.Join(out, filepath.FromSlash(p)))
			}))
			scratch := t.TempDir()
			env := map[string]string{}
			for _, v := range os.Environ() {
				k, n, ok := strings.Cut(v, "=")
				if ok {
					env[k] = n
				}
			}
			for k, n := range map[string]string{"GOENV": "off", "GOTOOLCHAIN": "local", "GOPATH": scratch + "/gopath", "GOMODCACHE": scratch + "/modcache", "GOCACHE": scratch + "/gocache", "GOPROXY": srv.URL + "/go", "GOSUMDB": "sum.golang.org", "GONOSUMDB": "none", "GONOPROXY": "none", "GOPRIVATE": "", "GOWORK": "off", "GOFLAGS": "-modcacherw", "NO_PROXY": "localhost,127.0.0.1", "HTTP_PROXY": "http://127.0.0.1:1", "HTTPS_PROXY": "http://127.0.0.1:1"} {
				env[k] = n
			}
			var en []string
			for k, n := range env {
				en = append(en, k+"="+n)
			}
			for _, m := range modules {
				cmd := exec.CommandContext(ctx, "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "mod", "download", "-json", m.arg)
				cmd.Dir = scratch
				cmd.Env = en
				b, e := cmd.Output()
				must(e)
				var v struct{ Sum, GoModSum string }
				must(json.Unmarshal(b, &v))
				if v.Sum != m.sum || v.GoModSum != m.h1 {
					t.Fatal("actual offline verified identity")
				}
			}
			srv.Close()
		}
		g.close()
		t.Logf("actual proof replacement generation=%d root=%s records=%d native historical selected checked", q.Generation, q.Root, count)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
