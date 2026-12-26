package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativePortableSnapshotDigest1740(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, cfg := range []struct {
		count int
		long  bool
	}{{512, false}, {8192, false}, {32768, false}, {512, true}} {
		bucket := fmt.Sprintf("fixture-%d-%t", cfg.count, cfg.long)
		ok(s.CreateBucket(bucket))
		for i := range cfg.count {
			k := fmt.Sprintf("dir/key-%05d", i)
			if i%31 == 0 {
				k += "<unicode-λ-&-\""
			}
			if cfg.long {
				k += strings.Repeat("long/", 160)
			}
			off := (i % 512) * 4096
			_, e = s.PutObject(bucket, k, src[off:off+4096], "application/octet-stream", nil)
			ok(e)
		}
		id := newUUIDv7()
		ok(s.publishSnapshotOf(id, bucket))
		c, e := s.snapCatalogAt(id)
		ok(e)
		if c == nil {
			t.Fatal("native catalog")
		}
		_, frame, e := s.readSnapshotFrame(id)
		ok(e)
		want := sha256.Sum256(frame)
		n := len(frame)
		frame = nil
		for _, budget := range []int{64 << 10, 200 << 10, snapshotDigestFrameBudget} {
			got, e := s.catalogPortableDigest(c, budget)
			ok(e)
			if got != want {
				t.Fatal("bounded digest", cfg, budget)
			}
		}
		if cfg.long {
			head, e := catalogDigestHead(c)
			ok(e)
			if _, e = s.catalogDigestBuffer(c, head, 200<<10); e != errSnapshotDigestBuffer {
				t.Fatal("long row cap did not fall through", e)
			}
		}
		m := CaptureMember{Kind: "snapshot", ID: id, Commitment: hex.EncodeToString(want[:])}
		ok(s.captureHas(&m))
		p := PoolPart{Kind: "snapshot", ID: id, Commitment: m.Commitment}
		state, e := s.poolLook(&p)
		ok(e)
		if state != "held" {
			t.Fatal(state)
		}
		p.Commitment = strings.Repeat("0", 64)
		state, e = s.poolLook(&p)
		ok(e)
		if state != "other" {
			t.Fatal(state)
		}
		for _, mode := range []string{"stock", "native"} {
			for i := range 3 {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var got [32]byte
				if mode == "stock" {
					_, raw, e := s.readSnapshotFrame(id)
					ok(e)
					got = sha256.Sum256(raw)
				} else {
					got, e = s.snapshotPortableDigest(id)
					ok(e)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if got != want {
					t.Fatal("portable digest")
				}
				t.Logf("digest1740 count=%d long=%t mode=%s sample=%d bytes=%d elapsed_ns=%d alloc=%d", cfg.count, cfg.long, mode, i, n, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	// A real application capture uses catalog identity and later native check.
	series := newUUIDv7()
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "capture", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture-512-false"}}}, func() {})
	ok(e)
	c, e := s.CaptureAt(series, cap.Generation, true)
	ok(e)
	if len(c.Missing) != 0 || c.Commitment != cap.Commitment {
		t.Fatal("capture")
	}
	ok(s.CreateBucket("legacy"))
	_, e = s.PutObject("legacy", "key", []byte("legacy exact"), "", nil)
	ok(e)
	id := newUUIDv7()
	ok(s.publishSnapshotOf(id, "legacy"))
	cat, e := s.snapCatalogAt(id)
	ok(e)
	if cat != nil {
		t.Fatal("not legacy")
	}
	_, frame, e := s.readSnapshotFrame(id)
	ok(e)
	got, e := s.snapshotPortableDigest(id)
	ok(e)
	if got != sha256.Sum256(frame) {
		t.Fatal("legacy exact")
	}
	p := PoolPart{Kind: "snapshot", ID: newUUIDv7(), Commitment: strings.Repeat("0", 64)}
	state, e := s.poolLook(&p)
	ok(e)
	if state != "absent" {
		t.Fatal(state)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
