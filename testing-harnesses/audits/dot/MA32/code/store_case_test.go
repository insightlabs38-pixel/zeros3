package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestMA32CreateDormantStore(t *testing.T) {
	dir := os.Getenv("MA32_DORMANT")
	if dir == "" {
		t.Fatal("MA32_DORMANT is required")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("fixture path must not exist")
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	r := ma32RawUnsupported()[:130]
	for i := 0; i < 4096; i++ {
		if _, e = s.PutObject("b", fmt.Sprintf("path/%04d", i), r, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	q, e := s.computeReachability(false)
	if e != nil || !q.OK() || q.CurrentRootCount != 4096 || q.RepRootFiles != 0 {
		t.Fatalf("dormant fixture verification: %v %+v", e, q.Issues)
	}
	t.Logf("MA32FIXTURE roots=%d repRoots=%d oneObjectSha=%x", q.CurrentRootCount, q.RepRootFiles, sha256.Sum256(r))
}

func BenchmarkMA32DormantStore(b *testing.B) {
	dir := os.Getenv("MA32_DORMANT")
	s, e := OpenStore(dir)
	if e != nil {
		b.Fatal(e)
	}
	b.Cleanup(func() { s.Close() })
	b.Run("Reachability", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			q, e := s.computeReachability(false)
			if e != nil || !q.OK() || q.CurrentRootCount != 4096 || q.RepRootFiles != 0 {
				b.Fatalf("bad reachability: %v %+v", e, q.Issues)
			}
		}
	})
	b.Run("DeepVerify", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			q, e := s.Verify(true)
			if e != nil || !q.OK() || q.CurrentRootCount != 4096 || q.RepresentationRoots != 0 {
				b.Fatalf("bad verification: %v %+v", e, q.Issues)
			}
		}
	})
}

func TestMA32SupportedProbeParity(t *testing.T) {
	l := newRepLab(t, repModeOff)
	data := ma32Tar(t)
	m := ma32Man(data)
	seen := &ma32Reads{ReaderAt: bytes.NewReader(data)}
	mem := map[[32]byte][]byte{}
	rt, _, e := l.s.repConstructMem(m, seen, nil, 0, false, mem)
	if e != nil {
		t.Fatal(e)
	}
	src := l.s.newRepSource(rt.Descs, nil)
	src.mem = mem
	defer src.close()
	env := &repEnv{Src: src, Limits: repProdLimits}
	n, h, e := env.reconstruct(rt.Rep, io.Discard)
	if e != nil || n != int64(len(data)) || h != sha256.Sum256(data) {
		t.Fatalf("recognized input exact check failed: %d %x %v", n, h, e)
	}
	t.Logf("MA32EXACT recognized sha=%x recipe=%x length=%d", h, rt.Rep, n)
	t.Logf("MA32PROBE recognized calls=%d readbytes=%d", seen.calls, seen.bytes)
}
