package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// df151Host describes a host directory by what stat and the bytes say, independently of the engine.
func df151Host(t *testing.T, dir string, linkTimes bool) string {
	t.Helper()
	var b strings.Builder
	first := map[uint64]int{}
	n := 0
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		st := fi.Sys().(*syscall.Stat_t)
		rel, _ := filepath.Rel(dir, p)
		mod := fi.ModTime().UnixNano()
		if _, ok := first[st.Ino]; !ok {
			first[st.Ino] = n
		}
		n++
		size, body := fi.Size(), ""
		switch {
		case fi.IsDir():
			size = 0
		case fi.Mode()&fs.ModeSymlink != 0:
			body, _ = os.Readlink(p)
			if !linkTimes {
				mod = 0
			}
		default:
			d, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			body = fmt.Sprintf("%x", sha256.Sum256(d))
		}
		fmt.Fprintf(&b, "%q %v %d:%d %d %d %q #%d\n", rel, fi.Mode(), st.Uid, st.Gid, size, mod, body, first[st.Ino])
		return nil
	}))
	return b.String()
}

// df151HostTree makes a directory with what trees can hold.
func df151HostTree(t *testing.T, dir string, rng *rand.Rand) {
	t.Helper()
	noise := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	at := func(p string) string { return filepath.Join(dir, p) }
	long := strings.Repeat("n", 200)
	for _, d := range []string{"d", "d/deep", "d/empty", "raw\xff", long} {
		mustOK(t, os.MkdirAll(at(d), 0o755))
	}
	for p, b := range map[string][]byte{"small": []byte("x"), "empty": nil, "d/big": noise(900_000), "raw\xff/caf\xe9 \n": []byte("raw name"),
		long + "/" + strings.Repeat("m", 200): []byte("long"), "d/deep/x": noise(5000), "secret": []byte("no access")} {
		mustOK(t, os.WriteFile(at(p), b, 0o644))
	}
	f, err := os.Create(at("d/sparse"))
	mustOK(t, err)
	for _, x := range []struct {
		off int64
		n   int
	}{{1000, 7001}, {3<<20 + 5, 70_000}, {9 << 20, 1}} {
		_, err := f.WriteAt(noise(x.n), x.off)
		mustOK(t, err)
	}
	mustOK(t, f.Truncate(12<<20+7))
	mustOK(t, f.Close())
	mustOK(t, os.Link(at("d/big"), at("another name")))
	mustOK(t, os.Link(at("d/sparse"), at("d/deep/sparse too")))
	mustOK(t, os.Symlink("d/big", at("to-big")))
	mustOK(t, os.Symlink("../nowhere\xfe", at("d/dangling")))
	if os.Getuid() == 0 {
		mustOK(t, os.Lchown(at("small"), 12345, 54321))
		mustOK(t, os.Lchown(at("d/sparse"), 3_000_000, 7)) // more than the header's field holds
		mustOK(t, os.Lchown(at("to-big"), 77, 78))
	}
	mustOK(t, os.Chmod(at("small"), 0o751))
	mustOK(t, syscall.Chmod(at("d/deep/x"), 0o4640))
	mustOK(t, os.Chmod(at("secret"), 0))
	mustOK(t, os.Chmod(at("d/empty"), 0o500))
	for i, p := range []string{"small", "d/big", "d/sparse", "d/deep", "d", "."} {
		mustOK(t, os.Chtimes(at(p), time.Time{}, time.Unix(int64(1_000_000_000+i), int64(i)*111_111_111)))
	}
}

// TestDF151Trees: a file tree restored from its bundles without a store, as a directory and by tar through the
// system's tar, equals the host directory it was made from in names, bytes, holes, links, modes, owners and times.
func TestDF151Trees(t *testing.T) {
	rng := rand.New(rand.NewPCG(151, 9))
	dir := t.TempDir()
	host := filepath.Join(dir, "host")
	mustOK(t, os.Mkdir(host, 0o755))
	df151HostTree(t, host, rng)
	src := filepath.Join(dir, "src")
	s, err := OpenStore(src)
	mustOK(t, err)
	w, err := s.fileTreeNew()
	mustOK(t, err)
	_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
	mustOK(t, err)
	r1, err := w.Commit()
	mustOK(t, err)
	want1 := df151Host(t, host, true)
	mustOK(t, os.WriteFile(filepath.Join(host, "d/new"), []byte("second"), 0o600))
	mustOK(t, os.Remove(filepath.Join(host, "another name")))
	_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
	mustOK(t, err)
	r2, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	want2, noLinks2 := df151Host(t, host, true), df151Host(t, host, false)
	bundle := func(name string, gen, base uint64) string {
		var b bytes.Buffer
		_, err := s.FileTreeBundleExport(r1.Tree, gen, base, &b)
		mustOK(t, err)
		p := filepath.Join(dir, name)
		mustOK(t, os.WriteFile(p, b.Bytes(), 0o644))
		return p
	}
	full, delta := bundle("full", r1.Gen, 0), bundle("delta", r2.Gen, r1.Gen)
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(src))

	if _, err := openBundles([]string{delta}, true); !errors.Is(err, errBundleBase) {
		t.Fatalf("a delta alone: %v", err)
	}
	v, err := openBundles([]string{delta, full}, true)
	mustOK(t, err)
	for _, c := range []struct {
		gen  uint64
		want string
	}{{r1.Gen, want1}, {r2.Gen, want2}} {
		r, err := v.FileTreeOpenReader(r1.Tree, c.gen)
		mustOK(t, err)
		mustOK(t, r.Check())
		var b bytes.Buffer
		res, err := r.Tar("", &b)
		mustOK(t, err)
		if b.Len() > 3<<20 {
			t.Fatalf("the tar holds the holes: %d bytes, %+v", b.Len(), res)
		}
		tr := tar.NewReader(bytes.NewReader(b.Bytes())) // archive/tar reads all of it
		for {
			if _, err := tr.Next(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatal(err)
			}
			_, err = io.Copy(io.Discard, tr)
			mustOK(t, err)
		}
		out := filepath.Join(dir, fmt.Sprintf("tar%d", c.gen))
		mustOK(t, os.Mkdir(out, 0o755))
		cmd := exec.Command("tar", "--numeric-owner", "-xpf", "-", "-C", out)
		cmd.Stdin = bytes.NewReader(b.Bytes())
		if msg, err := cmd.CombinedOutput(); err != nil || len(msg) > 0 {
			t.Fatalf("tar: %v: %s", err, msg)
		}
		if got := df151Host(t, out, true); got != c.want {
			t.Fatalf("generation %d by tar:\n%s\nwant\n%s", c.gen, got, c.want)
		}
		if n := df151Blocks(t, filepath.Join(out, "d/sparse")); n > 200<<10 {
			t.Fatalf("the sparse file takes %d bytes", n)
		}
		mustOK(t, r.Close())
	}
	r, err := v.FileTreeOpenReader(r1.Tree, 0)
	mustOK(t, err)
	out := filepath.Join(dir, "dir")
	_, err = r.Export("", out, os.Getuid() == 0)
	mustOK(t, err)
	if got := df151Host(t, out, false); got != noLinks2 {
		t.Fatalf("directory:\n%s\nwant\n%s", got, noLinks2)
	}
	mustOK(t, r.Close())
	mustOK(t, closeBundles(v))
}
