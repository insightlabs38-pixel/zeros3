package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"testing"
	"time"
)

// The verified native composition supplies an authentic future chunk sequence.
// Grouping is only a test reference over existing protected pack readers.
func TestBacklogProtectedDecodedReuse1692(t *testing.T) {
	for _, path := range []string{"/tmp/zs-base203/zeros3.go", filepath.Join(runtime.GOROOT(), "bin", "go")} {
		t.Run(filepath.Base(path), func(t *testing.T) { runDecodedReuse1692(t, path) })
	}
}
func runDecodedReuse1692(t *testing.T, path string) {
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	corpus, e := os.ReadFile(path)
	ok(e)
	const sources = 24
	const sourceSize = 128 << 10
	var srcs []ComposeSource
	for i := 0; i < sources; i++ {
		key := fmt.Sprintf("source/%02d", i)
		_, e = s.PutObject("reference", key, corpus[i*sourceSize:(i+1)*sourceSize], "application/octet-stream", nil)
		ok(e)
		srcs = append(srcs, ComposeSource{Bucket: "reference", Key: key})
		s.sealSegments()
	}
	type body struct {
		key  string
		m    manifestV1
		want [32]byte
	}
	var bodies []body
	for _, pattern := range []string{"fragmented", "concentrated", "unique"} {
		req := ComposeRequest{Version: 2, Bucket: "reference", Key: pattern, Sources: srcs, CutAtRanges: true}
		h := sha256.New()
		// Same source multiset in each arm; the distinction is locality.
		rounds := 4
		if pattern == "unique" {
			rounds = 1
		}
		for j := 0; j < rounds; j++ {
			for i := 0; i < sources; i++ {
				id := i
				if pattern == "concentrated" {
					id = (j*sources + i) / 4
				}
				idx := id
				req.Ranges = append(req.Ranges, ComposeRange{Source: &idx})
				h.Write(corpus[id*sourceSize : (id+1)*sourceSize])
			}
		}
		var want [32]byte
		copy(want[:], h.Sum(nil))
		req.SHA256 = hex.EncodeToString(want[:])
		res, e := s.Compose(context.Background(), req)
		ok(e)
		_, m, e := s.HeadObject("reference", pattern)
		ok(e)
		if m.ObjectSHA256 != req.SHA256 || m.TotalLength != int64(sources*rounds*sourceSize) {
			t.Fatal("native composed identity")
		}
		t.Logf("reuse1692 actual %s size=%d reused=%d rows=%d", pattern, res.Size, res.Reused, len(m.Chunks))
		bodies = append(bodies, body{pattern, m, want})
		s.sealSegments()
	}
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 512 << 10
	opt.MinBytes = 32 << 10
	opt.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), opt)
	ok(e)
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	report, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if report.Meta == nil || !report.Meta.Published || report.Uncovered != 0 {
		t.Fatalf("actual native protection %+v", report)
	}
	type recipe struct {
		body
		rc protBodyReceipt
	}
	var recipes []recipe
	for _, b := range bodies {
		rc, e := protectIssueBodyReceipt(context.Background(), s, "reference", b.key)
		ok(e)
		recipes = append(recipes, recipe{b, rc})
	}
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	for _, nd := range []int{3, 2} {
		for _, rec := range recipes {
			for _, repeat := range []bool{false, true, true, false} {
				p, _, e := protRestorePlaces(domains[:nd], rec.rc.Set)
				ok(e)
				src, e := openMendSource(p)
				ok(e)
				br, e := newProtBodyReader(context.Background(), p, src, rec.rc.Hints, rec.rc.SegmentHints, false)
				ok(e)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				h := sha256.New()
				ok(br.writeRepeat(rec.rc, h, repeat))
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				if !bytes.Equal(h.Sum(nil), rec.want[:]) {
					t.Fatal("exact output")
				}
				t.Logf("repeat1692 domains=%d pattern=%s admitted=%v enabled=%v output=%d wall_ns=%d alloc=%d", nd, rec.key, protBodyRepeatSample(rec.m.Chunks), repeat, rec.m.TotalLength, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
				br.close()
				src.r.close()
				p.close()
			}
		}
	}
	// Public native output path still has atomic destination and cancellation semantics.
	out := filepath.Join(dir, "recovered")
	ok(protectExtractBody(context.Background(), domains, recipes[1].rc, out))
	got, e := os.ReadFile(out)
	ok(e)
	if sha256.Sum256(got) != recipes[1].want {
		t.Fatal("CLI native path proof")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	bad := out + "-canceled"
	if e := protectExtractBody(ctx, domains, recipes[1].rc, bad); e == nil {
		t.Fatal("canceled")
	}
	if _, e := os.Lstat(bad); !os.IsNotExist(e) {
		t.Fatal("canceled publication")
	}
}
func TestBacklogProtectedRepeatPolicy1692(t *testing.T) {
	a := chunkRef{SHA256: "A", Length: 65536}
	b := chunkRef{SHA256: "B", Length: 65536}
	if !protBodyRepeatSample([]chunkRef{a, b, a}) {
		t.Fatal("repeat")
	}
	if protBodyRepeatSample([]chunkRef{a, {SHA256: "A", Length: 65537}}) {
		t.Fatal("length identity")
	}
	x := make([]chunkRef, 10)
	x[0] = a
	x[9] = a
	if protBodyNextRepeat(x, 0) != -1 {
		t.Fatal("distance")
	}
	a.Length = 129 << 10
	if protBodyRepeatSample([]chunkRef{a, a}) {
		t.Fatal("size")
	}

}
