package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func TestBacklogNativeCheckoutRecoveryReceipt1835(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_DISK_RECEIPT1835") == "child" {
		s, e := OpenStore(os.Getenv("STORE1834"))
		ok(e)
		gen, e := strconv.ParseUint(os.Getenv("GEN1834"), 10, 64)
		ok(e)
		src := &volStoreSource{treeStore: treeStore{s: s}}
		diskTestHook = func(pt string) error {
			if pt == os.Getenv("CUT1834") {
				os.Exit(73)
			}
			return nil
		}
		_, e = checkoutDisk(t.Context(), DiskCheckout{Volume: os.Getenv("VOL1834"), Gen: gen, Out: os.Getenv("OUT1834"), Source: src})
		ok(e)
		os.Exit(88)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close(); diskTestHook = nil }()
	source, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	aBody := make([]byte, 2<<20)
	copy(aBody[:4096], source[:4096])
	copy(aBody[1<<20:1<<20+4096], source[65536:65536+4096])
	v, e := s.VolumeCreate(int64(len(aBody)), VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	_, e = w.WriteAt(aBody, 0)
	ok(e)
	a, e := w.Commit()
	ok(e)
	ok(w.Close())
	out := filepath.Join(t.TempDir(), "disk.raw")
	run := func(gen uint64) (DiskCheckoutResult, error) {
		src := &volStoreSource{treeStore: treeStore{s: s}}
		defer src.close()
		return checkoutDisk(t.Context(), DiskCheckout{Volume: v.Volume, Gen: gen, Out: out, Source: src})
	}
	_, e = run(a.Gen)
	ok(e)
	got, e := os.ReadFile(out)
	ok(e)
	if !bytes.Equal(got, aBody) {
		t.Fatal("base checkout")
	}
	bBody := bytes.Clone(aBody)
	bBody[17] ^= 1
	w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
	ok(e)
	_, e = w.WriteAt(bBody[:4096], 0)
	ok(e)
	b, e := w.Commit()
	ok(e)
	ok(w.Close())
	ok(s.Close())
	cut := func(pt string) {
		exe, e := os.Executable()
		ok(e)
		cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeCheckoutRecoveryReceipt1835$")
		cmd.Env = append(os.Environ(), "ZS_DISK_RECEIPT1835=child", "STORE1834="+dir, "VOL1834="+v.Volume, fmt.Sprintf("GEN1834=%d", b.Gen), "OUT1834="+out, "CUT1834="+pt)
		raw, e := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 73 {
			t.Fatal("actual cut", pt, e, string(raw))
		}
	}
	cut("announced")
	rpath := filepath.Join(filepath.Dir(out), "."+filepath.Base(out)+".zeros3")
	rc, e := readDiskReceipt(rpath)
	ok(e)
	if rc == nil || rc.File != nil {
		t.Fatal("pending receipt expected")
	}
	// An ordinary local file edit while checkout is not running. The
	// recovery path already promises to compare the entire resumed disk.
	f, e := os.OpenFile(out, os.O_RDWR, 0)
	ok(e)
	_, e = f.WriteAt([]byte("local-change"), 1<<20)
	ok(e)
	ok(f.Sync())
	ok(f.Close())
	cut("recorded")
	rc, e = readDiskReceipt(rpath)
	ok(e)
	if rc.File == nil || rc.File.Ctime != diskNeedsCompare {
		t.Fatal("interim receipt falsely trusted", rc)
	}
	s, e = OpenStore(dir)
	ok(e)
	res, e := run(b.Gen)
	ok(e)
	got, e = os.ReadFile(out)
	ok(e)
	t.Logf("corrected after two actual exits: resume how=%s exact=%v", res.How, bytes.Equal(got, bBody))
	if res.How != "compared" || !bytes.Equal(got, bBody) {
		t.Fatal("full comparison not restored", res.How)
	}
	rc, e = readDiskReceipt(rpath)
	ok(e)
	if rc.File == nil || rc.File.Ctime == diskNeedsCompare {
		t.Fatal("final proof not recorded")
	}
	res, e = run(b.Gen)
	ok(e)
	if res.How != "current" {
		t.Fatal("normal trusted repeat changed")
	}
	f, e = os.OpenFile(out, os.O_RDWR, 0)
	ok(e)
	_, e = f.WriteAt([]byte("ordinary-later-edit"), 1<<20)
	ok(e)
	ok(f.Sync())
	ok(f.Close())
	if _, e = run(b.Gen); !errors.Is(e, errDiskChanged) {
		t.Fatal("normal external modification not refused", e)
	}
	q, e := s.Verify(true)
	ok(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
}
