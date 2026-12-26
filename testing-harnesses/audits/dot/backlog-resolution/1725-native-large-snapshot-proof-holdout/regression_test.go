package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeLargeSnapshotProof1725(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeManifestPages = true
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(s.CreateBucket("fixture"))
	var sources []ComposeSource
	for i := range 512 {
		k := fmt.Sprintf("source-%04d", i)
		_, e = s.PutObject("fixture", k, src[i*4096:(i+1)*4096], "", nil)
		ok(e)
		sources = append(sources, ComposeSource{Bucket: "fixture", Key: k})
	}
	req := ComposeRequest{Version: 2, Bucket: "fixture", Key: "large", Sources: sources, CutAtRanges: true}
	state := uint64(1715)
	const count = 32768
	for range count {
		state = state*6364136223846793005 + 1442695040888963407
		j := int(state>>32) % len(sources)
		req.Ranges = append(req.Ranges, ComposeRange{Source: &j})
	}
	_, e = s.Compose(t.Context(), req)
	ok(e)
	ob, e := s.lookupObject("fixture", "large")
	ok(e)
	raw, e := s.loadManifestBytes(ob.manifestUUID, ob.manifestSHA256)
	ok(e)
	m, _, e := decodePagedManifest(raw, false, true, nil)
	ok(e)
	if m.pages.list.level < 2 {
		t.Fatal("actual geometry")
	}
	v, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, nil)
	ok(e)
	member := v.Members[0]
	f, e := s.SnapshotOpenFile(member.ID, "large")
	ok(e)
	for _, kind := range []string{"cluster", "distributed", "tail", "wide"} {
		var q []SnapshotProofRange
		var expected int64
		for i := range 24 {
			x := SnapshotProofRange{"large", int64(i*4096 + 13), 4096}
			switch kind {
			case "cluster":
				x.Offset += int64(count/2) * 4096
			case "distributed":
				x.Offset = int64(i)*m.TotalLength/24 + 13
			case "tail":
				x.Offset = max(0, m.pages.list.bytes-48*1024) + int64(i*4096+13)
			case "wide":
				x.Offset = int64(i) * m.TotalLength / 24
				x.Length = m.TotalLength / 24
			}
			if x.Offset < m.TotalLength {
				q = append(q, x)
				expected += min(x.Length, m.TotalLength-x.Offset)
			}
		}
		budget := SnapshotProofBudget{ProofBytes: 8 << 20, ResultBytes: expected}
		runtime.GC()
		var a, b, c runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		wire, e := s.BuildSnapshotRangeProof(t.Context(), member, q, budget)
		ok(e)
		build := time.Since(start)
		runtime.ReadMemStats(&b)
		budget.ProofBytes = int64(len(wire))
		start = time.Now()
		got, e := VerifySnapshotRangeProof(t.Context(), member, q, budget, wire)
		ok(e)
		verify := time.Since(start)
		runtime.ReadMemStats(&c)
		var n int64
		for i, x := range got {
			want := make([]byte, min(q[i].Length, m.TotalLength-q[i].Offset))
			gotN, e := f.ReadAt(want, q[i].Offset)
			if gotN != len(want) || e != nil && e != io.EOF || !x.Present || !bytes.Equal(x.Data, want) {
				t.Fatal("native range", kind, i)
			}
			n += int64(len(want))
		}
		if n != expected {
			t.Fatal("requested bytes")
		}
		t.Logf("native1725 mode=%s requested=%d proof=%d build_ns=%d verify_ns=%d build_alloc=%d verify_alloc=%d", kind, n, len(wire), build.Nanoseconds(), verify.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, c.TotalAlloc-b.TotalAlloc)
	}
	ok(s.ViewEnd(v.View, nil))
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
