package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fileMA4990(t *testing.T, dir, name, data string) {
	t.Helper()
	if e := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestMA4990Exact(t *testing.T) {
	now := time.Unix(1785203320, 420)
	dir := t.TempDir()
	cases := 0
	assert := func(st Store, want bool) {
		t.Helper()
		a, b := st.remoteCollectDue(now), st.dueStream(now)
		if a != want || b != want {
			t.Fatalf("stock=%v names=%v want=%v", a, b, want)
		}
		cases++
	}
	assert(Store{root: dir}, true)
	old := Store{root: dir, remoteCollected: now.Add(-remoteGrace)}
	assert(Store{root: filepath.Join(dir, "missing"), remoteCollected: old.remoteCollected}, false)
	assert(old, false)
	for i := range 319 {
		fileMA4990(t, dir, fmt.Sprintf("n%03d%s", i, packFileSuffix), "not a stub")
	}
	assert(old, false)
	// Stock uses only the magic in this advisory gate.
	fileMA4990(t, dir, "ab"+remoteSidecarSuffix, "")
	fileMA4990(t, dir, "ab"+packFileSuffix, remoteStubMagic)
	assert(old, false)
	fileMA4990(t, dir, "ac"+remoteSidecarSuffix, "")
	assert(old, true)
	young := old
	young.remoteCollected = now.Add(-remoteGrace + time.Nanosecond)
	assert(young, false)
	if e := os.Remove(filepath.Join(dir, "ac"+remoteSidecarSuffix)); e != nil {
		t.Fatal(e)
	}
	fileMA4990(t, dir, "ab"+packFileSuffix, "nonstub")
	assert(old, true)
	fileMA4990(t, dir, "ab"+packFileSuffix, remoteStubMagic)
	if e := os.Mkdir(filepath.Join(dir, "ac"+remoteRetiredSuffix), 0700); e != nil {
		t.Fatal(e)
	}
	assert(old, true)
	assert(young, false)
	if e := os.Remove(filepath.Join(dir, "ac"+remoteRetiredSuffix)); e != nil {
		t.Fatal(e)
	}
	assert(old, false)
	old.remoteRecheck = true
	assert(old, true)
	young.remoteRecheck = true
	assert(young, false)
	t.Logf("MA4990 exact filesystem/time cases=%d", cases)
}

var lastMA4990 bool

func TestMA4990Paired(t *testing.T) {
	for _, case_ := range []struct {
		n, stubs int
		retired  bool
	}{{32, 0, false}, {4096, 0, false}, {16384, 0, false}, {4096, 192, false}, {4096, 192, true}} {
		dir := t.TempDir()
		if case_.retired {
			fileMA4990(t, dir, "ret"+remoteRetiredSuffix, "")
		}
		for i := range case_.n {
			fileMA4990(t, dir, fmt.Sprintf("p%05d%s", i, packFileSuffix), remoteStubMagic)
		}
		for i := range case_.stubs {
			fileMA4990(t, dir, fmt.Sprintf("p%05d%s", i, remoteSidecarSuffix), "")
		}
		now := time.Unix(1785203320, 420)
		st := Store{root: dir, remoteCollected: now.Add(-remoteGrace)}
		for round := range 4 {
			for j := range 2 {
				arm := (round + j) % 2
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					if arm == 0 {
						for range b.N {
							lastMA4990 = st.remoteCollectDue(now)
						}
					} else {
						for range b.N {
							lastMA4990 = st.dueStream(now)
						}
					}
				})
				if lastMA4990 != case_.retired {
					t.Fatal("unexpected result")
				}
				t.Logf("MA4990 files=%d stubs=%d retired=%v round=%d arm=%d ns=%d bytes=%d allocs=%d", case_.n, case_.stubs, case_.retired, round, arm, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
		if e := os.RemoveAll(dir); e != nil {
			t.Fatal(e)
		}
	}
}
