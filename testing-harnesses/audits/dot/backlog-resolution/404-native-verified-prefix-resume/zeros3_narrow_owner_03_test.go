package main

// Exact owner test helper declarations extracted from zeros3_fixture_test.go.
import (
	"path/filepath"
	"fmt"
	"io/fs"
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"crypto/sha256"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
)

var fixtureChecked sync.Map

func fixtureRoot() string { return os.Getenv("ZEROS3_FIXTURE_CACHE") }

func fixtureTreeID(dir string) (string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			names = append(names, rel)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		f, err := os.Open(filepath.Join(dir, n))
		if err != nil {
			return "", err
		}
		fh := sha256.New()
		sz, err := io.Copy(fh, f)
		f.Close()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %d %x\n", n, sz, fh.Sum(nil))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func fixtureClone(src, dst string) error {
	const ficlone = 0x40049409
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_EXCL, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, out.Fd(), ficlone, in.Fd()); errno != 0 {
			if _, err := io.Copy(out, in); err != nil {
				out.Close()
				return err
			}
		}
		return out.Close()
	})
}

func fixtureImage(t testing.TB, dir, key string, build func(dir string)) {
	t.Helper()
	root := fixtureRoot()
	// The retire-everything hook keeps per-store state in this process, which a cloned image would not carry.
	if ents, err := os.ReadDir(dir); root == "" || authCommitHook != nil || err != nil || len(ents) > 0 {
		build(dir) // no cache, the hook is installed, or the directory already holds something: build in place
		return
	}
	sum := sha256.Sum256([]byte(key + "|" + runtime.GOARCH))
	img := filepath.Join(root, hex.EncodeToString(sum[:16]))
	if err := os.MkdirAll(root, 0o755); err != nil {
		build(dir)
		return
	}
	lk, err := os.OpenFile(img+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		build(dir)
		return
	}
	defer lk.Close()
	if err := syscall.Flock(int(lk.Fd()), syscall.LOCK_EX); err != nil {
		build(dir)
		return
	}
	defer syscall.Flock(int(lk.Fd()), syscall.LOCK_UN)
	idFile := img + ".id"
	valid := func() bool {
		want, err := os.ReadFile(idFile)
		if err != nil {
			return false
		}
		if _, ok := fixtureChecked.Load(img); ok {
			return true
		}
		got, err := fixtureTreeID(img)
		if err != nil || got != strings.TrimSpace(string(want)) {
			return false
		}
		fixtureChecked.Store(img, true)
		return true
	}
	if !valid() {
		os.RemoveAll(img)
		os.Remove(idFile)
		tmp := fmt.Sprintf("%s.tmp.%d", img, os.Getpid())
		os.RemoveAll(tmp)
		if err := os.MkdirAll(tmp, 0o755); err != nil {
			build(dir)
			return
		}
		build(tmp)
		id, err := fixtureTreeID(tmp)
		if err != nil || os.Rename(tmp, img) != nil || os.WriteFile(idFile, []byte(id+"\n"), 0o644) != nil {
			os.RemoveAll(tmp)
			build(dir)
			return
		}
		fixtureChecked.Store(img, true)
	}
	if err := fixtureClone(img, dir); err != nil {
		t.Fatalf("fixture image %s: %v", key, err)
	}
}

func packFixtureKey(data map[string][]byte, keys []string) string {
	h := sha256.New()
	for _, k := range keys {
		fmt.Fprintf(h, "%s %d ", k, len(data[k]))
		h.Write(data[k])
	}
	env := os.Environ()
	sort.Strings(env)
	var z []string
	for _, e := range env {
		if strings.HasPrefix(e, "ZEROS3_") && !strings.HasPrefix(e, "ZEROS3_FIXTURE_CACHE=") && !strings.HasPrefix(e, "ZEROS3_TEST_BIN=") && !strings.HasPrefix(e, "ZEROS3_BINCACHE=") {
			z = append(z, e)
		}
	}
	return fmt.Sprintf("pack-objects %x layout direct=%d segments=%v env=%s", h.Sum(nil), directPackMinBytes, smallObjectSegments, strings.Join(z, ","))
}
