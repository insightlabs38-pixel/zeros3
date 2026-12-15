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

type ma3451FailRead struct{}

func (ma3451FailRead) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestMA3451ReadFailure(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "visibility.tail")
	e := txnWriteTailStream(d, p, io.MultiReader(bytes.NewReader([]byte("verified prefix chunk")), ma3451FailRead{}))
	if !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatalf("original read cause lost: %v", e)
	}
	a, e := os.ReadDir(d)
	mustOK(t, e)
	if len(a) != 0 {
		t.Fatal("partial final or temp remains")
	}
	t.Log("MA3451 exact: partial stream is not published")
}
func TestMA3451Child(t *testing.T) {
	d := os.Getenv("MA3451_CUT_ROOT")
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
func TestMA3451QuarantineBeforeWrite(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	root, off, want, s := df56Populate(t, 3451)
	d := df56Image(t, root, -1)
	mustOK(t, s.Close())
	p := filepath.Join(d, "journal", "visibility.log")
	canonical := df56Read(t, p)
	b := append(bytes.Clone(canonical[:off]), make([]byte, 8<<20)...)
	copy(b[len(b)-4096:], genRandomBytes(3451, 4096))
	f, e := os.OpenFile(p, os.O_RDWR, 0)
	mustOK(t, e)
	mustOK(t, f.Truncate(off))
	mustOK(t, f.Truncate(int64(len(b))))
	_, e = f.WriteAt(b[len(b)-4096:], int64(len(b)-4096))
	mustOK(t, e)
	mustOK(t, f.Sync())
	mustOK(t, f.Close())
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestMA3451Child$", "-test.v")
	cmd.Env = append(os.Environ(), "MA3451_CUT_ROOT="+d)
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
	st, e := os.Stat(paths[0])
	mustOK(t, e)
	if st.Sys().(*syscall.Stat_t).Blocks*512 > 64<<10 {
		t.Fatal("large sparse process-cut quarantine is dense")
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
	t.Log("MA3451 exact: live journal untouched at actual process cut, same diagnostic bytes and restored journal")
}

func TestMA3451DenseAndSmallFallback(t *testing.T) {
	for _, cfg := range []struct {
		n     int64
		dense bool
	}{{1 << 20, false}, {8 << 20, true}} {
		dir := t.TempDir()
		src, e := os.Create(filepath.Join(dir, "source"))
		mustOK(t, e)
		defer src.Close()
		if cfg.dense {
			p := bytes.Repeat([]byte{7}, 64<<10)
			for o := int64(0); o < cfg.n; o += int64(len(p)) {
				_, e = src.Write(p)
				mustOK(t, e)
			}
		} else {
			mustOK(t, src.Truncate(cfg.n))
		}
		mustOK(t, src.Sync())
		_, e = src.Seek(113, io.SeekStart)
		mustOK(t, e)
		f := filepath.Join(dir, "quarantine")
		if used, e := txnWriteSparseTail(src, dir, f, 0, cfg.n); e != nil || used {
			t.Fatalf("dense/small should be original streaming fallback: used=%t err=%v", used, e)
		}
		if _, e := os.Stat(f); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("fallback published an unexpected file")
		}
		pos, e := src.Seek(0, io.SeekCurrent)
		mustOK(t, e)
		if pos != 113 {
			t.Fatal("fallback moved source position")
		}
	}
	t.Log("MA3451 exact: dense and short sparse guards leave scope untouched")
}
