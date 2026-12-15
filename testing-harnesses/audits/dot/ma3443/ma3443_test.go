package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type ma3443FailRead struct{}

func (ma3443FailRead) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestMA3443ReadFailure(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "visibility.tail")
	e := txnWriteTailStream(d, p, io.MultiReader(bytes.NewReader([]byte("verified prefix chunk")), ma3443FailRead{}))
	if !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatalf("original read cause lost: %v", e)
	}
	a, e := os.ReadDir(d)
	mustOK(t, e)
	if len(a) != 0 {
		t.Fatal("partial final or temp remains")
	}
	t.Log("MA3443 exact: partial stream is not published")
}
func TestMA3443Child(t *testing.T) {
	d := os.Getenv("MA3443_CUT_ROOT")
	if d == "" {
		t.Skip("child only")
	}
	testHook = func(point string) {
		if point == hookTxnRedoBeforeWrite {
			if e := syscall.Kill(os.Getpid(), syscall.SIGKILL); e != nil {
				panic(e)
			}
			select {}
		}
	}
	s, e := OpenStore(d)
	if e == nil {
		s.Close()
	}
	t.Fatalf("child did not reach quarantine boundary: %v", e)
}
func TestMA3443QuarantineBeforeWrite(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	root, off, want, s := df56Populate(t, 3443)
	d := df56Image(t, root, -1)
	mustOK(t, s.Close())
	p := filepath.Join(d, "journal", "visibility.log")
	canonical := df56Read(t, p)
	b := append(bytes.Clone(canonical[:off]), make([]byte, 1<<20)...)
	copy(b[len(b)-4096:], genRandomBytes(3443, 4096))
	mustOK(t, os.WriteFile(p, b, 0600))
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestMA3443Child$", "-test.v")
	cmd.Env = append(os.Environ(), "MA3443_CUT_ROOT="+d)
	output, e := cmd.CombinedOutput()
	var ee *exec.ExitError
	if ctx.Err() != nil || !errors.As(e, &ee) {
		t.Fatalf("missing controlled process exit: %v %s", e, output)
	}
	if st, ok := ee.Sys().(syscall.WaitStatus); !ok || !st.Signaled() || st.Signal() != syscall.SIGKILL {
		t.Fatalf("wrong exit: %v %s", ee, output)
	}
	if got := df56Read(t, p); !bytes.Equal(got, b) {
		t.Fatal("live journal changed before redo boundary")
	}
	pattern := filepath.Join(d, "journal", "quarantine", "txn-redo-*", "visibility.tail")
	paths, e := filepath.Glob(pattern)
	mustOK(t, e)
	if len(paths) != 1 || sha256.Sum256(df56Read(t, paths[0])) != sha256.Sum256(b[off:]) {
		t.Fatal("no exact quarantine before redo")
	}
	r := df56Check(t, d, want)
	defer r.Close()
	if got := df56Read(t, p); !bytes.Equal(got, canonical) {
		t.Fatal("restored journal differs")
	}
	paths, e = filepath.Glob(pattern)
	mustOK(t, e)
	if len(paths) != 2 {
		t.Fatalf("expected separate stage for each recovery, got %d", len(paths))
	}
	for _, p := range paths {
		if sha256.Sum256(df56Read(t, p)) != sha256.Sum256(b[off:]) {
			t.Fatal("quarantine bytes differ across restart")
		}
	}
	if v, e := r.Verify(true); e != nil || !v.OK() {
		t.Fatalf("deep verify: %v %v", e, v.Issues)
	}
	t.Log("MA3443 exact: live journal untouched at actual process cut, same diagnostic bytes and restored journal")
}
