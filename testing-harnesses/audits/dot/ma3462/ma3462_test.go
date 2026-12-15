package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma3462ErrReads struct {
	*bytes.Reader
	wide, exact int
	bad         int64
}

func (r *ma3462ErrReads) ReadAt(p []byte, o int64) (int, error) {
	if len(p) > 4 {
		r.wide++
		return 0, io.ErrUnexpectedEOF
	}
	r.exact++
	if o == r.bad {
		return 0, io.ErrUnexpectedEOF
	}
	return r.Reader.ReadAt(p, o)
}
func TestMA3462RedoPreflightBoundary(t *testing.T) {
	units := []txnUnit{{off: 0, frames: []byte("aaaa")}, {off: 4, frames: []byte("bbbb")}, {off: 8, frames: []byte("cccc")}, {off: 12, frames: []byte("dddd")}}
	for _, tc := range []struct {
		label, body        string
		bad, size, sealed  int64
		first, exact, wide int
		wantErr            string
	}{
		{"intact", "aaaabbbbccccdddd", -1, 16, 0, -1, 4, 1, ""},
		{"mismatch-precedes-read-error", "aaaaxxxxccccdddd", 8, 16, 0, 1, 2, 1, ""},
		{"read-error-after-intact-start", "aaaabbbbccccdddd", 8, 16, 0, -1, 3, 1, "EOF"},
		{"short-final-unit", "aaaabbbbccccddd", -1, 15, 0, 3, 3, 1, ""},
		{"sealed-first", "aaaabbbbccccdddd", -1, 16, 4, -1, 3, 1, ""},
		{"crossed-seal", "aaaabbbbccccdddd", -1, 16, 5, -1, 0, 0, "crosses the sealed"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			r := &ma3462ErrReads{Reader: bytes.NewReader([]byte(tc.body)), bad: tc.bad}
			first, err := txnFirstMissingFrame(r, units, tc.size, tc.sealed)
			if first != tc.first || r.exact != tc.exact || r.wide != tc.wide {
				t.Fatalf("first=%d exact=%d wide=%d err=%v", first, r.exact, r.wide, err)
			}
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("err %v want %q", err, tc.wantErr)
			}
			if tc.wantErr == "EOF" && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal("underlying read cause lost")
			}
		})
	}
	// One skipped byte: comparisons on both intervals, no gap/padding read.
	r := &ma3462ErrReads{Reader: bytes.NewReader([]byte("aaaaXbbbb")), bad: -1}
	if i, e := txnFirstMissingFrame(r, []txnUnit{{off: 0, frames: []byte("aaaa")}, {off: 5, frames: []byte("bbbb")}}, 9, 0); i != -1 || e != nil || r.exact != 2 || r.wide != 0 {
		t.Fatal(fmt.Errorf("gap verification differs: %d %v %+v", i, e, r))
	}
	t.Log("MA3462 exact: first mismatch, no overread and one failed prefetch before original exact errors")
}

type ma3462FailRead struct{}

func (ma3462FailRead) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestMA3462ReadFailure(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "visibility.tail")
	e := txnWriteTailStream(d, p, io.MultiReader(bytes.NewReader([]byte("verified prefix chunk")), ma3462FailRead{}))
	if !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatalf("original read cause lost: %v", e)
	}
	a, e := os.ReadDir(d)
	mustOK(t, e)
	if len(a) != 0 {
		t.Fatal("partial final or temp remains")
	}
	t.Log("MA3462 exact: partial stream is not published")
}
func TestMA3462Child(t *testing.T) {
	d := os.Getenv("MA3462_CUT_ROOT")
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
func TestMA3462QuarantineBeforeWrite(t *testing.T) {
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
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestMA3462Child$", "-test.v")
	cmd.Env = append(os.Environ(), "MA3462_CUT_ROOT="+d)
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
	t.Log("MA3462 exact: live journal untouched at actual process cut, same diagnostic bytes and restored journal")
}

func TestMA3462NativeSignedLostSuffix(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	old := segTargetBytes
	segTargetBytes = 64 << 20
	defer func() { segTargetBytes = old }()
	for _, n := range []int{128, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			val := func(i int) []byte { return []byte(fmt.Sprintf("byte-exact lost suffix source row %05d", i)) }
			for i := 0; i < n; i++ {
				_, e := s.PutObject("b", fmt.Sprintf("k/%05d", i), val(i), "text/plain", nil)
				mustOK(t, e)
			}
			format := s.formatSnapshot()
			want := nsDump(t, s)
			mustOK(t, s.Close())
			units, e := txnUnitsOf(root, format, false, nil)
			mustOK(t, e)
			if len(units) != n {
				t.Fatal("must have an actual complete native redo roster")
			}
			off := units[0].off
			exp := df56Read(t, filepath.Join(root, "journal", "visibility.log"))
			if got := units[len(units)-1].end() - off; (n == 128) != (got < 64<<10) {
				t.Fatal("guard fixture is on the wrong side of threshold")
			}
			d := df56Image(t, root, off)
			o, e := OpenStore(d)
			mustOK(t, e)
			defer o.Close()
			if o.txnRedone != n || nsDump(t, o) != want || !bytes.Equal(df56Read(t, filepath.Join(d, "journal", "visibility.log")), exp) {
				t.Fatal("same redo count, namespace and journal required")
			}
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			ts := httptest.NewServer(NewServer(o, creds, region))
			defer ts.Close()
			for i := 0; i < n; i += n / 16 {
				got := getSyncObjectBytes(t, ts, creds, region, "b", fmt.Sprintf("k/%05d", i))
				if !bytes.Equal(got, val(i)) {
					t.Fatal("wrong signed recovered bytes")
				}
			}
		})
	}
	t.Log("MA3462 exact: native small and large missing suffixes retain original journal and signed bytes")
}
