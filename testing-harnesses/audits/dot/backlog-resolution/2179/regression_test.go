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

func TestBacklogNativeCargoPackageSet2179(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies"
	d := root + "/2179"
	tool := "/workspace/scratch/59970b1bf780/.ravel-toolchain/rustup/toolchains/1.85.1-x86_64-unknown-linux-gnu/bin"
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	locks := []PackageLockIn{}
	lockRaw := map[string][]byte{}
	for _, name := range []string{"serde", "combined"} {
		b, e := os.ReadFile(root + "/2178/" + name + ".Cargo.lock")
		must(e)
		eco, need, _, e := psParseLock(b, "")
		must(e)
		want := 10
		if name == "combined" {
			want = 20
		}
		if eco != "cargo" || len(need) != want {
			t.Fatal(eco, len(need), want)
		}
		lockRaw[name] = b
		locks = append(locks, PackageLockIn{Name: name, Data: b})
	}
	// Exercise mixed ecosystem closure in the same native generation.
	goJSON, e := os.ReadFile(root + "/2173/results.json")
	must(e)
	var gRows []struct {
		Prefix, Sequential bool
		Exit               int
		Result             struct{ Path, Version, Sum, GoModSum string }
	}
	must(json.Unmarshal(goJSON, &gRows))
	var goLock strings.Builder
	for _, q := range gRows {
		if q.Prefix || q.Sequential {
			continue
		}
		if q.Exit != 0 {
			t.Fatal(q)
		}
		fmt.Fprintf(&goLock, "%s %s %s\n%s %s/go.mod %s\n", q.Result.Path, q.Result.Version, q.Result.Sum, q.Result.Path, q.Result.Version, q.Result.GoModSum)
	}
	pyRaw, e := os.ReadFile(root + "/2169/manifest.json")
	must(e)
	var py []struct{ Name, Version, SHA string }
	must(json.Unmarshal(pyRaw, &py))
	pyLock := fmt.Sprintf("%s==%s --hash=sha256:%s\n", py[0].Name, py[0].Version, py[0].SHA)
	locks = append(locks, PackageLockIn{Name: "go", Data: []byte(goLock.String())}, PackageLockIn{Name: "python", Data: []byte(pyLock)})
	res, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Only: true, Locks: locks, Sources: []PackageSource{{Dir: d + "/actual"}, {Dir: "/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download"}, {Dir: root + "/1937/wheels"}}})
	must(e)
	verify, e := s.PackagesVerify(ctx, res.Tree, res.Generation)
	must(e)
	if !verify.OK || res.Locks != 4 {
		t.Fatal(res, verify)
	}
	gen, e := s.psOpen(res.Tree, res.Generation)
	must(e)
	defer gen.close()
	for _, l := range gen.head.Locks {
		if l.Ecosystem == "cargo" && len(l.Needs) != l.Entries*2 {
			t.Fatal("manifest does not bind both crate and row", l)
		}
	}
	for _, name := range []string{"serde", "combined"} {
		h, e := psSelect(res.Tree, res.Generation, gen.head, name)
		must(e)
		want := 10
		if name == "combined" {
			want = 20
		}
		if len(h.Content) != want {
			t.Fatal("exact selected package set", name, len(h.Content))
		}
		// Native selected export and offline package verification.
		var archive bytes.Buffer
		must(s.PackagesExport(ctx, res.Tree, res.Generation, name, &archive, nil))
		outDir := filepath.Join(t.TempDir(), "export")
		hdr, e := psExtract(&archive, outDir)
		must(e)
		if hdr.Root != h.Root {
			t.Fatal("selected archive root")
		}
		pv, e := PackagesCheck(ctx, outDir)
		must(e)
		if !pv.OK {
			t.Fatal(pv)
		}
		rebuilt, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Only: true, Sources: []PackageSource{{Dir: outDir}}, Locks: []PackageLockIn{{Name: name, Data: lockRaw[name]}}})
		must(e)
		if rebuilt.Root != h.Root {
			t.Fatal("fresh exact selected export", rebuilt.Root, h.Root)
		}
		srv := httptest.NewServer(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
			f, e := gen.rd.Open(p)
			if e != nil {
				return nil, e
			}
			return io.NopCloser(io.NewSectionReader(f, 0, f.Info.Size)), nil
		}))
		scratch := t.TempDir()
		must(os.MkdirAll(filepath.Join(scratch, "src"), 0755))
		must(os.WriteFile(filepath.Join(scratch, "src/lib.rs"), []byte("pub fn placeholder() {}\n"), 0644))
		b, e := os.ReadFile(root + "/2178/" + name + ".Cargo.toml")
		must(e)
		must(os.WriteFile(filepath.Join(scratch, "Cargo.toml"), b, 0644))
		must(os.WriteFile(filepath.Join(scratch, "Cargo.lock"), lockRaw[name], 0644))
		must(os.Mkdir(filepath.Join(scratch, ".cargo"), 0755))
		cfg := fmt.Sprintf("[source.crates-io]\nreplace-with=\"zeros3\"\n[source.zeros3]\nregistry=\"sparse+%s/cargo/index/\"\n", srv.URL)
		must(os.WriteFile(filepath.Join(scratch, ".cargo/config.toml"), []byte(cfg), 0644))
		env := map[string]string{}
		for _, x := range os.Environ() {
			k, v, ok := strings.Cut(x, "=")
			if ok {
				env[k] = v
			}
		}
		for k, v := range map[string]string{"CARGO_HOME": scratch + "/home", "RUSTC": tool + "/rustc", "PATH": tool + ":" + os.Getenv("PATH"), "CARGO_NET_RETRY": "0", "CARGO_HTTP_TIMEOUT": "15", "NO_PROXY": "127.0.0.1,localhost", "CARGO_TERM_COLOR": "never"} {
			env[k] = v
		}
		var en []string
		for k, v := range env {
			en = append(en, k+"="+v)
		}
		for _, args := range [][]string{{"fetch", "--locked"}, {"fetch", "--locked", "--offline"}} {
			c := exec.CommandContext(ctx, tool+"/cargo", args...)
			c.Dir = scratch
			c.Env = en
			output, e := c.CombinedOutput()
			if e != nil {
				srv.Close()
				t.Fatalf("actual Cargo %s %v %v %s", name, args, e, output)
			}
		}
		after, e := os.ReadFile(filepath.Join(scratch, "Cargo.lock"))
		must(e)
		if !bytes.Equal(after, lockRaw[name]) {
			t.Fatal("lock changed")
		}
		expected := map[string]string{}
		for _, m := range h.Content {
			expected[m.Name+"-"+m.Version+".crate"] = m.file("crate").SHA256
		}
		count := 0
		must(filepath.WalkDir(filepath.Join(scratch, "home/registry/cache"), func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || filepath.Ext(p) != ".crate" {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			sum := sha256.Sum256(b)
			if expected[d.Name()] != hex.EncodeToString(sum[:]) {
				t.Fatal("actual native downloaded archive differs", d.Name())
			}
			count++
			return nil
		}))
		srv.Close()
		if count != want {
			t.Fatal(count, want)
		}
		t.Logf("actual selected Cargo %s locked/offline crates=%d native root=%s bytes=%d", name, count, h.Root, h.Bytes)
	}
	// A valid Cargo.lock shape with one wrong digest must not advance the immutable generation.
	b := lockRaw["serde"]
	i := bytes.Index(b, []byte("checksum = \""))
	if i < 0 {
		t.Fatal("missing fixture checksum")
	}
	i += len("checksum = \"")
	bad := bytes.Clone(b)
	copy(bad[i:i+64], strings.Repeat("0", 64))
	if _, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: res.Tree, Expect: res.Generation, Locks: []PackageLockIn{{Name: "bad", Data: bad}}}); e == nil {
		t.Fatal("wrong lock checksum accepted")
	}
	show, e := s.PackagesShow(res.Tree, 0, false)
	must(e)
	if show.Generation != res.Generation {
		t.Fatal("wrong closure published")
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
