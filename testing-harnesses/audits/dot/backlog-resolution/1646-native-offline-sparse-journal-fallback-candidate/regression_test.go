package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogOfflineSparseSeal1646(t *testing.T) {
	if os.Getenv("ZEROS3_1646_CHILD") == "" {
		c := exec.Command(os.Args[0], "-test.run=^TestBacklogOfflineSparseSeal1646$", "-test.v")
		c.Env = append(os.Environ(), "ZEROS3_1646_CHILD=1")
		b, e := c.CombinedOutput()
		t.Logf("%s", b)
		if e != nil {
			t.Fatal(e)
		}
		return
	}
	hostCalls.fallocate = 0 // existing no-punch platform capability simulation, local only
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	for _, held := range []bool{false, true} {
		root := t.TempDir()
		s, e := OpenStore(root)
		ok(e)
		ok(s.CreateBucket("seal"))
		for i := 0; i < 1024; i++ {
			_, e = s.PutObject("seal", fmt.Sprintf("key/%04d", i), src[i*37:i*37+128], "", nil)
			ok(e)
		}
		end, seq := s.journalEnd()
		logical := make([]byte, end)
		n, e := s.journal.log.ReadAt(logical, 0)
		ok(e)
		if int64(n) != end {
			t.Fatal("logical read")
		}
		ok(s.Close())
		path := filepath.Join(root, "journal", "visibility.log")
		before := allocatedBytes(path)
		if held {
			lease, e := flockStore(root, readerLeaseDir, syscall.LOCK_SH, false)
			ok(e)
			no, e := sealJournalStore(root, false, 1)
			ok(e)
			if no.Seal.SparseCopy || no.Seal.PunchDeferred == "" || allocatedBytes(path) != before {
				t.Fatal("reader lease did not defer", no.Seal)
			}
			lease.release()
		}
		rep, e := sealJournalStore(root, false, 1)
		ok(e)
		if !rep.Seal.SparseCopy || rep.Seal.Punched || rep.Seal.PunchDeferred != "" || rep.Seal.LogAllocAfter >= before/2 {
			t.Fatalf("native offline fallback not applied: %+v before=%d", rep.Seal, before)
		}
		s, e = OpenStore(root)
		ok(e)
		gotEnd, gotSeq := s.journalEnd()
		if gotEnd != end || gotSeq != seq {
			t.Fatal("logical cursor changed")
		}
		got := make([]byte, end)
		n, e = s.journal.log.ReadAt(got, 0)
		ok(e)
		if int64(n) != end || !bytes.Equal(got, logical) {
			t.Fatal("logical identity")
		}
		for _, i := range []int{0, 511, 1023} {
			_, b, e := s.GetObject("seal", fmt.Sprintf("key/%04d", i))
			ok(e)
			if !bytes.Equal(b, src[i*37:i*37+128]) {
				t.Fatal("native body")
			}
		}
		_, e = s.PutObject("seal", "after", []byte("after"), "", nil)
		ok(e)
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		ok(s.Close())
		t.Logf("sparse1646 held=%v before=%d after=%d logical=%d seq=%d native exact postwrite", held, before, rep.Seal.LogAllocAfter, end, seq)
	}
}
