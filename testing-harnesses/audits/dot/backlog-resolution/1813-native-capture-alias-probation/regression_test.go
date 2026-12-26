package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func (s *Store) oldCatalogDigestBuffer1743(c *snapCatalog, head []byte, budget int) ([32]byte, error) {
	hint := int(c.objects*320 + 1024)
	if hint > budget || snapshotHeaderSize+len(head)+6 > budget {
		return [32]byte{}, errSnapshotDigestBuffer
	}
	frame := make([]byte, snapshotHeaderSize, max(hint, snapshotHeaderSize+len(head)+6))
	frame = append(frame, head...)
	scratch := make([]byte, 0, 512)
	first := true
	e := s.snapRows(c, func(k string, r *snapRow) error {
		scratch = scratch[:0]
		if !first {
			scratch = append(scratch, ',')
		}
		first = false
		scratch = appendCatalogDigestRow(scratch, k, r)
		need := len(frame) + len(scratch) + 6
		if need > budget {
			return errSnapshotDigestBuffer
		}
		if need > cap(frame) {
			grow := make([]byte, len(frame), min(budget, max(need, cap(frame)*2)))
			copy(grow, frame)
			frame = grow
		}
		frame = append(frame, scratch...)
		return nil
	})
	if e != nil {
		return [32]byte{}, e
	}
	frame = append(frame, ']', '}')
	n := len(frame) - snapshotHeaderSize
	if n > maxSnapshotPayload {
		return [32]byte{}, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", n, maxSnapshotPayload)
	}
	catalogDigestHeader(frame, int64(n))
	frame = binary.BigEndian.AppendUint32(frame, crc32.Checksum(frame, castagnoliTable))
	return sha256.Sum256(frame), nil
}
func TestBacklogNativePortableDigestSlabs1743(t *testing.T) {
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
	}{{512, false}, {8192, false}, {32768, false}, {512, true}, {4096, true}} {
		bucket := fmt.Sprintf("fixture-%d-%t", cfg.count, cfg.long)
		ok(s.CreateBucket(bucket))
		for i := range cfg.count {
			k := fmt.Sprintf("dir/key-%05d", i)
			if i%31 == 0 {
				k += "<λ-&-\""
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
			t.Fatal("catalog")
		}
		_, frame, e := s.readSnapshotFrame(id)
		ok(e)
		want := sha256.Sum256(frame)
		n := len(frame)
		frame = nil
		head, e := catalogDigestHead(c)
		ok(e)
		for _, budget := range []int{64 << 10, 200 << 10, snapshotDigestFrameBudget} {
			got, e := s.catalogPortableDigest(c, budget)
			ok(e)
			if got != want {
				t.Fatal("fallback digest", cfg, budget)
			}
		}
		for trial := range 3 {
			for _, mode := range []int{trial % 2, 1 - trial%2} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var got [32]byte
				if mode == 0 {
					got, e = s.oldCatalogDigestBuffer1743(c, head, snapshotDigestFrameBudget)
				} else {
					got, e = s.catalogDigestBuffer(c, head, snapshotDigestFrameBudget)
				}
				ok(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if got != want {
					t.Fatal("direct digest", cfg, mode)
				}
				t.Logf("slabs1743 count=%d long=%t trial=%d slab=%t bytes=%d elapsed_ns=%d alloc=%d", cfg.count, cfg.long, trial, mode == 1, n, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestBacklogNativeStreamCaptureDiff1798(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			s.writeSnapCatalogs = true
			ok(s.CreateBucket("fixture"))
			for i := range n {
				off := (i % 256) * 4096
				_, e = s.PutObject("fixture", fmt.Sprintf("key/%06d", i), source[off:off+4096], "text/plain", nil)
				ok(e)
			}
			series := newUUIDv7()
			a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "stream", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
			ok(e)
			ca, e := s.snapCatalogAt(a.Members[0].ID)
			ok(e)
			if ca == nil {
				t.Fatal("expected catalog")
			}
			edit := func(n int) {
				for i := range n {
					key := fmt.Sprintf("key/%06d", i*3)
					off := (i % 256) * 4096
					switch i % 4 {
					case 0:
						_, e = s.PutObject("fixture", key, source[off:off+4096], "text/plain", map[string]string{"meta": "changed"})
					case 1:
						_, e = s.PutObject("fixture", key, source[off+4096:off+8192], "", nil)
					case 2:
						_, e = s.PutObject("fixture", fmt.Sprintf("new/%06d", i), source[off:off+4096], "", nil)
					case 3:
						e = s.DeleteObject("fixture", key)
					}
					ok(e)
				}
			}
			edit(16)
			b, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
			ok(e)
			cb, e := s.snapCatalogAt(b.Members[0].ID)
			ok(e)
			if cb == nil {
				t.Fatal("expected catalog")
			}
			s.writeSnapCatalogs = false
			edit(512)
			c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
			ok(e)
			cc, e := s.snapCatalogAt(c.Members[0].ID)
			ok(e)
			if cc != nil {
				t.Fatal("expected legacy")
			}
			stock := func(from uint64, to string, lim int) (*CaptureDiff, error) {
				defer s.beginRead()()
				x, e := s.captureSideAt(series, from)
				if e != nil {
					return nil, e
				}
				defer x.hold.close()
				var y *captureSide
				if to == captureNow {
					y, e = s.captureSideNow(x.members)
				} else {
					_, g, e2 := captureArg(series + "@" + to)
					if e2 != nil {
						return nil, e2
					}
					y, e = s.captureSideAt(series, g)
				}
				if e != nil {
					return nil, e
				}
				defer y.hold.close()
				return s.captureCompare(x, y, lim)
			}
			for _, pair := range []struct {
				label string
				from  uint64
				to    string
			}{
				{"equal", a.Generation, fmt.Sprint(a.Generation)},
				{"catalog", a.Generation, fmt.Sprint(b.Generation)},
				{"mixed", a.Generation, fmt.Sprint(c.Generation)},
				{"reverse", c.Generation, fmt.Sprint(b.Generation)},
				{"now", a.Generation, captureNow},
			} {
				for _, lim := range []int{0, 17, 10000} {
					var want *CaptureDiff
					for trial := range 2 {
						for _, stream := range []bool{trial%2 == 0, trial%2 != 0} {
							runtime.GC()
							var aa, bb runtime.MemStats
							runtime.ReadMemStats(&aa)
							ts := time.Now()
							var got *CaptureDiff
							if stream {
								got, e = s.CaptureDiff(series, pair.from, pair.to, lim)
							} else {
								got, e = stock(pair.from, pair.to, lim)
							}
							ok(e)
							elapsed := time.Since(ts)
							runtime.ReadMemStats(&bb)
							if want == nil {
								want = got
							} else if !reflect.DeepEqual(want, got) {
								t.Fatal("complete capture result mismatch", pair, lim, want, got)
							}
							t.Logf("captureStream1798 n=%d %s limit=%d stream=%t trial=%d ns=%d alloc=%d needs=%d", n, pair.label, lim, stream, trial, elapsed.Nanoseconds(), bb.TotalAlloc-aa.TotalAlloc, got.Needs)
						}
					}
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}

func TestBacklogNativeFullAliasCaptureDiff1813(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{1024, 4096} {
		for _, mode := range []string{"alias", "distinct", "late"} {
			t.Run(fmt.Sprintf("%d/%s", n, mode), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				ok(e)
				defer s.Close()
				s.writeSnapCatalogs = true
				ok(s.CreateBucket("fixture"))
				ok(s.CreateBucket("basis"))
				for i := range 16 {
					_, e = s.PutObject("basis", fmt.Sprintf("src/%02d", i), src[i*65536:(i+1)*65536], "", nil)
					ok(e)
				}
				fill := func(phase int) {
					var changes []TransactionChange
					for i := range n {
						key := fmt.Sprintf("key/%06d", i)
						if mode == "alias" || mode == "late" && i >= n/2 {
							changes = append(changes, TransactionChange{Copy: fmt.Sprintf("s3://basis/src/%02d", i%8+phase*8), To: "s3://fixture/" + key})
						} else {
							off := (i%8 + phase*8) * 65536
							_, e = s.PutObject("fixture", key, src[off:off+65536], "", nil)
							ok(e)
						}
					}
					if len(changes) > 0 {
						_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
						ok(e)
					}
				}
				fill(0)
				series := newUUIDv7()
				a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "alias", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
				ok(e)
				fill(1)
				b, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
				ok(e)
				c, e := s.snapCatalogAt(a.Members[0].ID)
				ok(e)
				if c == nil {
					t.Fatal("expected native catalog")
				}
				c, e = s.snapCatalogAt(b.Members[0].ID)
				ok(e)
				if c == nil {
					t.Fatal("expected native catalog")
				}
				var want *CaptureDiff
				for trial := range 4 {
					for arm := range 2 {
						stock := (trial+arm)%2 == 0
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						st := time.Now()
						var got *CaptureDiff
						if stock {
							got, e = s.stockCaptureDiff1813(series, a.Generation, fmt.Sprint(b.Generation), 17)
						} else {
							got, e = s.CaptureDiff(series, a.Generation, fmt.Sprint(b.Generation), 17)
						}
						ns := time.Since(st).Nanoseconds()
						runtime.ReadMemStats(&y)
						ok(e)
						if want == nil {
							want = got
						} else if !reflect.DeepEqual(want, got) {
							t.Fatal("exact full native diff mismatch")
						}
						if len(got.Members) != 1 || got.Members[0].Changed != int64(n) {
							t.Fatal("actual change geometry", got)
						}
						t.Logf("n=%d mode=%s stock=%v trial=%d ns=%d alloc=%d needs=%d", n, mode, stock, trial, ns, y.TotalAlloc-x.TotalAlloc, got.Needs)
					}
				}
				v, e := s.Verify(true)
				ok(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			})
		}
	}
}
