package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

func TestBacklogNativeNpmLockedSet2187(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies"
	d := root + "/2187"
	npm := "/opt/codex/runtimes/codex-primary-runtime/dependencies/node/bin/npm"
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	lockRaw := map[string][]byte{}
	var locks []PackageLockIn
	for _, n := range []string{"colors", "combined"} {
		b, e := os.ReadFile(root + "/2182/" + n + "/package-lock.json")
		must(e)
		eco, needs, _, e := psParseLock(b, "")
		must(e)
		want := 8
		if n == "combined" {
			want = 9
		}
		if eco != "npm" || len(needs) != want {
			t.Fatal(eco, len(needs), want)
		}
		lockRaw[n] = b
		locks = append(locks, PackageLockIn{Name: n, Data: b})
	}
	// Distinct existing ecosystems in the same real package generation.
	raw, e := os.ReadFile(root + "/2169/manifest.json")
	must(e)
	var py []struct{ Name, Version, SHA string }
	must(json.Unmarshal(raw, &py))
	locks = append(locks, PackageLockIn{Name: "python", Data: []byte(fmt.Sprintf("%s==%s --hash=sha256:%s\n", py[0].Name, py[0].Version, py[0].SHA))})
	raw, e = os.ReadFile(root + "/2173/results.json")
	must(e)
	var gr []struct {
		Prefix, Sequential bool
		Result             struct{ Path, Version, Sum, GoModSum string }
	}
	must(json.Unmarshal(raw, &gr))
	g := gr[0].Result
	locks = append(locks, PackageLockIn{Name: "go", Data: []byte(fmt.Sprintf("%s %s %s\n%s %s/go.mod %s\n", g.Path, g.Version, g.Sum, g.Path, g.Version, g.GoModSum))})
	res, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Only: true, Locks: locks, Sources: []PackageSource{{Dir: d + "/actual"}, {Dir: root + "/1937/wheels"}, {Dir: "/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download"}}})
	must(e)
	check, e := s.PackagesVerify(ctx, res.Tree, res.Generation)
	must(e)
	if !check.OK || res.Locks != 4 {
		t.Fatal(check, res)
	}
	gen, e := s.psOpen(res.Tree, res.Generation)
	must(e)
	defer gen.close()
	for _, name := range []string{"colors", "combined"} {
		h, e := psSelect(res.Tree, res.Generation, gen.head, name)
		must(e)
		want := 8
		if name == "combined" {
			want = 9
		}
		if len(h.Content) != want {
			t.Fatal(h.Content)
		}
		var tar bytes.Buffer
		must(s.PackagesExport(ctx, res.Tree, res.Generation, name, &tar, nil))
		out := filepath.Join(t.TempDir(), "export")
		head, e := psExtract(&tar, out)
		must(e)
		if head.Root != h.Root {
			t.Fatal("selected root differs")
		}
		c, e := PackagesCheck(ctx, out)
		must(e)
		if !c.OK {
			t.Fatal(c)
		}
		rebuilt, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Only: true, Sources: []PackageSource{{Dir: out}}, Locks: []PackageLockIn{{Name: name, Data: lockRaw[name]}}})
		must(e)
		if rebuilt.Root != h.Root {
			t.Fatal("fresh selected export root", rebuilt.Root, h.Root)
		}
		srv := httptest.NewServer(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
			f, e := gen.rd.Open(p)
			if e != nil {
				return nil, e
			}
			return io.NopCloser(io.NewSectionReader(f, 0, f.Info.Size)), nil
		}))
		scratch := t.TempDir()
		b, e := os.ReadFile(root + "/2182/" + name + "/package.json")
		must(e)
		must(os.WriteFile(filepath.Join(scratch, "package.json"), b, 0644))
		must(os.WriteFile(filepath.Join(scratch, "package-lock.json"), lockRaw[name], 0644))
		env := map[string]string{}
		for _, x := range os.Environ() {
			k, v, ok := strings.Cut(x, "=")
			if ok {
				env[k] = v
			}
		}
		for k, v := range map[string]string{"npm_config_registry": srv.URL + "/npm/", "npm_config_cache": scratch + "/cache", "npm_config_userconfig": scratch + "/empty.npmrc", "npm_config_globalconfig": scratch + "/empty-global.npmrc", "npm_config_audit": "false", "npm_config_fund": "false", "npm_config_ignore_scripts": "true", "npm_config_update_notifier": "false", "npm_config_fetch_retries": "0", "npm_config_fetch_timeout": "15000", "npm_config_loglevel": "error", "NO_PROXY": "127.0.0.1,localhost", "HTTP_PROXY": "http://127.0.0.1:9", "HTTPS_PROXY": "http://127.0.0.1:9", "ALL_PROXY": "http://127.0.0.1:9", "npm_config_proxy": "http://127.0.0.1:9", "npm_config_https_proxy": "http://127.0.0.1:9"} {
			env[k] = v
		}
		var en []string
		for k, v := range env {
			en = append(en, k+"="+v)
		}
		for _, args := range [][]string{{"ci", "--ignore-scripts", "--no-audit", "--no-fund"}, {"ci", "--offline", "--ignore-scripts", "--no-audit", "--no-fund"}} {
			cmd := exec.CommandContext(ctx, npm, args...)
			cmd.Dir = scratch
			cmd.Env = en
			b, e := cmd.CombinedOutput()
			if e != nil {
				srv.Close()
				t.Fatalf("actual npm %s %v %v %s", name, args, e, b)
			}
		}
		srv.Close()
		after, e := os.ReadFile(filepath.Join(scratch, "package-lock.json"))
		must(e)
		if !bytes.Equal(after, lockRaw[name]) {
			t.Fatal("lock changed")
		}
		var l struct {
			Packages map[string]struct{ Version string }
		}
		must(json.Unmarshal(after, &l))
		for p, x := range l.Packages {
			if p == "" {
				continue
			}
			b, e := os.ReadFile(filepath.Join(scratch, filepath.FromSlash(p), "package.json"))
			must(e)
			var m struct{ Name, Version string }
			must(json.Unmarshal(b, &m))
			if m.Version != x.Version {
				t.Fatal("installed exact version", p, m)
			}
		}
		for _, m := range h.Content {
			f := m.file("tgz")
			b, e := os.ReadFile(filepath.Join(out, filepath.FromSlash(f.Path)))
			must(e)
			sha := sha256.Sum256(b)
			if hex.EncodeToString(sha[:]) != f.SHA256 {
				t.Fatal("selected actual artifact mismatch")
			}
		}
		t.Logf("actual native npm locked and offline %s packages=%d exact root=%s bytes=%d", name, want, h.Root, h.Bytes)
	}
	bad := bytes.Clone(lockRaw["colors"])
	i := bytes.Index(bad, []byte("sha512-"))
	if i < 0 {
		t.Fatal("missing SRI fixture")
	}
	i += len("sha512-")
	if bad[i] == 'A' {
		bad[i] = 'B'
	} else {
		bad[i] = 'A'
	}
	if _, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: res.Tree, Expect: res.Generation, Locks: []PackageLockIn{{Name: "bad", Data: bad}}}); e == nil {
		t.Fatal("wrong integrity accepted")
	}
	show, e := s.PackagesShow(res.Tree, 0, false)
	must(e)
	if show.Generation != res.Generation {
		t.Fatal("failed lock advanced generation")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
