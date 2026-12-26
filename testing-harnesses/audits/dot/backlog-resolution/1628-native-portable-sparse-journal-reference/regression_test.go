package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogPortableSparseJournal1628(t *testing.T) {
	if os.Getenv("ZEROS3_1628_CHILD") == "" {
		c := exec.Command(os.Args[0], "-test.run=^TestBacklogPortableSparseJournal1628$", "-test.v")
		c.Env = append(os.Environ(), "ZEROS3_1628_CHILD=1")
		b, e := c.CombinedOutput()
		t.Logf("%s", b)
		if e != nil {
			t.Fatal(e)
		}
		return
	}
	// Simulate absence of hole-punch operation, not a Darwin runtime test.
	hostCalls.fallocate = 0
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("portable"))
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	const count = 2560
	for i := 0; i < count; i++ {
		_, e = s.PutObject("portable", fmt.Sprintf("obj/%05d", i), src[i*37:i*37+128], "", nil)
		ok(e)
	}
	end, seq := s.journalEnd()
	rep, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
	ok(e)
	if rep.Punched || rep.PunchDeferred == "" || rep.SealedEnd < 64<<10 {
		t.Fatalf("dense sealed actual prefix %+v", rep)
	}
	for i := count; i < count+17; i++ {
		_, e = s.PutObject("portable", fmt.Sprintf("obj/%05d", i), src[i*37:i*37+128], "", nil)
		ok(e)
	}
	last, seq2 := s.journalEnd()
	logical := make([]byte, last)
	n, e := s.journal.log.ReadAt(logical, 0)
	ok(e)
	if int64(n) != last {
		t.Fatal("logical read")
	}
	ok(s.Close())
	jdir := filepath.Join(root, "journal")
	path := filepath.Join(jdir, "visibility.log")
	raw, e := os.ReadFile(path)
	ok(e)
	if int64(len(raw)) != last || !bytes.Equal(raw, logical) {
		t.Fatal("dense original and logical identity")
	}
	before := allocatedBytes(path)
	decode := func() {
		ss, e := OpenStore(root)
		ok(e)
		defer ss.Close()
		gotLast, gotSeq := ss.journalEnd()
		if gotLast != last || gotSeq != seq2 {
			t.Fatal("cursor changed", gotLast, gotSeq)
		}
		got := make([]byte, last)
		n, e := ss.journal.log.ReadAt(got, 0)
		ok(e)
		if int64(n) != last || !bytes.Equal(got, logical) {
			t.Fatal("entire logical journal changed")
		}
		for _, i := range []int{0, 1, 511, count - 1, count, count + 16} {
			_, b, e := ss.GetObject("portable", fmt.Sprintf("obj/%05d", i))
			ok(e)
			if !bytes.Equal(b, src[i*37:i*37+128]) {
				t.Fatal("object body", i)
			}
		}
		v, e := ss.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	stage := func() string {
		// Offline exclusive owner, descriptor stable and canonical prefix already verified.
		lock, e := acquireStoreLock(root, true)
		ok(e)
		defer lock.release()
		desc, e := os.ReadFile(filepath.Join(jdir, journalSealDesc))
		ok(e)
		d, e := decodeSealDesc(desc)
		ok(e)
		if d.End != rep.SealedEnd || d.LastSeq != seq {
			t.Fatal("descriptor drift")
		}
		in, e := os.Open(path)
		ok(e)
		defer in.Close()
		st, e := in.Stat()
		ok(e)
		if st.Size() != last {
			t.Fatal("tail size drift")
		}
		out, e := os.CreateTemp(jdir, ".sparse-reference-*")
		ok(e)
		defer out.Close()
		ok(out.Chmod(st.Mode().Perm()))
		ok(out.Truncate(last))
		// Align down to preserve any nonsealed bytes in the boundary block.
		cut := d.End &^ 4095
		_, e = out.Seek(cut, io.SeekStart)
		ok(e)
		n, e := io.CopyN(out, io.NewSectionReader(in, cut, last-cut), last-cut)
		ok(e)
		if n != last-cut {
			t.Fatal("tail copy")
		}
		ok(out.Sync())
		ok(out.Close())
		b, e := os.ReadFile(out.Name())
		ok(e)
		if int64(len(b)) != last || !allZero(b[:cut]) || !bytes.Equal(b[cut:], raw[cut:]) {
			t.Fatal("sparse raw geometry")
		}
		return out.Name()
	}
	start := time.Now()
	tmp := stage()
	// Prepublication cut: stage exists, old native store opens identically.
	decode()
	ok(os.Remove(tmp))
	tmp = stage()
	// Atomic offline installation; no source identity, descriptor, checkpoint
	// or logical journal offset changes.
	lock, e := acquireStoreLock(root, true)
	ok(e)
	ok(os.Rename(tmp, path))
	ok(syncDir(jdir))
	lock.release()
	after := allocatedBytes(path)
	if after >= before/2 {
		t.Fatal("reference failed physical savings", before, after)
	}
	decode()
	t.Logf("journal1628 seq=%d sealed_prefix=%d raw_tail=%d logical=%d dense_alloc=%d sparse_alloc=%d logical_sha=%x elapsed_ns=%d", seq2, rep.SealedEnd, last-rep.SealedEnd, last, before, after, sha256.Sum256(logical), time.Since(start).Nanoseconds())
}
