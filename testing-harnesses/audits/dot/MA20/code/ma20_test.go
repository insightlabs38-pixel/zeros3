package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func ma20PageBytes(seed int) []byte {
	p := make([]byte, remotePageBytes)
	for i := range p {
		p[i] = byte(((i*73 + seed*171) >> 3) ^ i ^ seed)
	}
	return p
}
func ma20Warm(n int) *remoteStore {
	r := newRemoteStore(remoteConfig{Endpoint: "http://127.0.0.1", Bucket: "unused"})
	pg, _ := r.acquire("object", 0, int64(n-1))
	for i, p := range pg {
		p.data = ma20PageBytes(i)
	}
	r.settle(pg, nil)
	return r
}
func ma20ReadIndex(n int) []byte {
	b := append([]byte(remoteReadIndexMagic), remoteReadIndexVersion, 14, 0, 0)
	b = binary.LittleEndian.AppendUint32(b, uint32(n))
	b = binary.LittleEndian.AppendUint32(b, 0)
	for i := range n {
		b = binary.LittleEndian.AppendUint64(b, uint64(i*143+16))
		b = append(b, byte(i%3), 0, 0, 0)
		b = binary.LittleEndian.AppendUint32(b, uint32(i%71+32))
	}
	for i := range n {
		for j := range i%71 + 32 {
			b = append(b, byte(i*33+j))
		}
	}
	return b
}
func ma20BuildFixture(t testing.TB, n int) (*os.File, packInfo, int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	data := map[[32]byte][]byte{}
	batch := make([]compactCandidate, 0, n)
	for i := range n {
		p := bytes.Repeat([]byte(fmt.Sprintf("%04d corpus: ordinary cache index fixture block|", i)), 2048)
		p = p[:min(len(p), 192<<10)]
		h := sha256.Sum256(p)
		data[h] = p
		batch = append(batch, compactCandidate{sum: h, size: int64(len(p))})
	}
	path, entries, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) { return data[h], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 14))
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { f.Close() })
	info, _, e := statPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	blocked := 0
	for _, r := range entries {
		if isBlockedCodec(r.codec) {
			blocked++
		}
	}
	if blocked == 0 {
		t.Fatal("fixture has no authenticated block table")
	}
	return f, info, blocked
}

type ma20OldLRU struct {
	order []remoteReadIndexKeyMA20
	m     map[remoteReadIndexKeyMA20]*remoteReadIndex
	used  int64
}

func (c *ma20OldLRU) hit(k remoteReadIndexKeyMA20) *remoteReadIndex {
	if r := c.m[k]; r != nil {
		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}
		return r
	}
	return nil
}
func (c *ma20OldLRU) store(k remoteReadIndexKeyMA20, r *remoteReadIndex, limit int64) {
	c.m[k], c.order, c.used = r, append(c.order, k), c.used+r.bytes
	for c.used > limit && len(c.order) > 1 {
		key := c.order[0]
		c.order = c.order[1:]
		c.used -= c.m[key].bytes
		delete(c.m, key)
	}
}
func ma20Caches(n int) (*ma20OldLRU, *remoteIndexCache, []remoteReadIndexKeyMA20) {
	a := &ma20OldLRU{m: make(map[remoteReadIndexKeyMA20]*remoteReadIndex)}
	c := &remoteIndexCache{}
	k := make([]remoteReadIndexKeyMA20, n)
	for i := range n {
		k[i] = remoteReadIndexKeyMA20{path: fmt.Sprintf("pack-%06d", i), sha: fmt.Sprintf("sha-%d", i%7)}
		r := &remoteReadIndex{bytes: int64(i%127 + 128)}
		a.store(k[i], r, 1<<29)
		c.store(k[i], r, 1<<29)
	}
	return a, c, k
}
func TestMA20Equality(t *testing.T) {
	r, s := ma20Warm(11), ma20Warm(11)
	for _, o := range []int64{1, remotePageBytes - 44, remotePageBytes + 77, 4 * remotePageBytes, 8*remotePageBytes + 17} {
		for _, n := range []int{512, 4096} {
			a, b := make([]byte, n), make([]byte, n)
			e := r.readAt("object", 11*remotePageBytes, a, o, true)
			ee := s.readAtMA20("object", 11*remotePageBytes, b, o, true)
			if e != nil || ee != nil || !bytes.Equal(a, b) {
				t.Fatal("remote page", o, n, e, ee)
			}
		}
	}
	if r.snapshot() != s.snapshot() {
		t.Fatal("cache hit accounting differences")
	}
	for _, name := range []string{"https://store.example/bucket/prefix", "", strings.Repeat("longURL/", 100), "UTF-8-資料"} {
		if remoteDiskName(name, "immutable-body", "testsha") != remoteDiskNameMA20(name, "immutable-body", "testsha") {
			t.Fatal("disk identity")
		}
	}
	// Warm prefetch takes no transport path and releases byte reservations.
	x, y := ma20Warm(11), ma20Warm(11)
	x.prefetch("object", 11*remotePageBytes, [][2]int64{{1, 3 * remotePageBytes}})
	y.prefetchMA20("object", 11*remotePageBytes, [][2]int64{{1, 3 * remotePageBytes}})
	if y.ahead.Load() != 0 || x.stats.PageHits.Load() != y.stats.PageHits.Load() || x.stats.PrefetchPages.Load() != y.stats.PrefetchPages.Load() {
		t.Fatal("warm prefetch accounting")
	}
	for _, n := range []int{1, 129, 4096} {
		b := ma20ReadIndex(n)
		a, e := parseRemoteReadIndex(b)
		z, ee := parseRemoteReadIndexMA20(b)
		if e != nil || ee != nil || a.rawLog != z.rawLog || a.align != z.align || a.bytes != z.bytes {
			t.Fatal("index parse", n, e, ee)
		}
		for i := -1; i <= n; i++ {
			for _, off := range []uint64{uint64(i*143 + 16), uint64(i*143 + 17)} {
				q, ok := a.find(off)
				qq, kk := z.find(off)
				if ok != kk || !reflect.DeepEqual(q, qq) || cap(q.data) != cap(qq.data) {
					t.Fatal("find", off, n)
				}
			}
		}
	}
	for _, n := range []int{4, 96} {
		f, info, _ := ma20BuildFixture(t, n)
		for _, off := range []int64{0, 16383, 4 << 20} {
			a, e := buildRemoteReadIndex(f, info.size, info.id, off)
			b, ee := buildRemoteReadIndexMA20(f, info.size, info.id, off)
			if e != nil || ee != nil || len(a) == 0 || !bytes.Equal(a, b) {
				t.Fatal("built index bytes", n, off, e, ee)
			}
		}
	}
	stats := new(remoteStats)
	cache := openRemoteDiskCache(t.TempDir(), 16<<20, stats)
	defer cache.close()
	for k := int64(0); k < 12; k++ {
		b := ma20PageBytes(int(k))
		if k%2 == 0 {
			cache.put("verified.rpc", k, b)
		} else {
			cache.putMA20("verified.rpc", k, b)
		}
		z, ok := cache.get("verified.rpc", k, len(b))
		if !ok || !bytes.Equal(z, b) {
			t.Fatal("cache footer proof", k)
		}
	}
	a, b, keys := ma20Caches(1024)
	for i := range 24000 {
		if i%11 == 0 {
			q := remoteReadIndexKeyMA20{path: fmt.Sprint("new", i)}
			r := &remoteReadIndex{bytes: int64(i%41 + 100)}
			a.store(q, r, 1<<17)
			b.store(q, r, 1<<17)
		} else if k := keys[i%len(keys)]; a.hit(k) != b.hit(k) {
			t.Fatal("cache result", i)
		}
		if a.used != b.used || len(a.m) != len(b.m) {
			t.Fatal("eviction accounting", i)
		}
	}
	var order []remoteReadIndexKeyMA20
	for e := b.old; e != nil; e = e.next {
		order = append(order, e.key)
	}
	if !slices.Equal(a.order, order) {
		t.Fatal("verified cache LRU order")
	}
	var final []remoteReadIndexKeyMA20
	for node := b.old; node != nil; node = node.next {
		final = append(final, node.key)
	}
	if a.used != b.used || len(a.m) != len(b.m) || !slices.Equal(a.order, final) {
		t.Fatal("LRU eviction order differs")
	}
	roots := map[string]struct{}{}
	for i := range 70 {
		if remoteCohort(roots, false) != remoteCohortMA20(roots, false) || remoteCohort(roots, true) != remoteCohortMA20(roots, true) {
			t.Fatal("cohort", i)
		}
		roots[fmt.Sprintf("current\x00bucket\x00資料/%04d", i)] = struct{}{}
	}
}

var ma20Sink uint64

func BenchmarkMA20(b *testing.B) {
	sel := os.Getenv("MA20_VARIANT") == "candidate"
	for _, pages := range []int{1, 4} {
		b.Run(fmt.Sprintf("ready-read-%d", pages), func(b *testing.B) {
			r := ma20Warm(48)
			m := r.readAt
			if sel {
				m = r.readAtMA20
			}
			buf := make([]byte, 4096)
			if pages > 1 {
				buf = make([]byte, pages*int(remotePageBytes))
			}
			b.ResetTimer()
			b.ReportAllocs()
			for i := range b.N {
				if err := m("object", 48*remotePageBytes, buf, int64(i%16)*remotePageBytes, true); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("warm-prefetch", func(b *testing.B) {
		r := ma20Warm(16)
		m := r.prefetch
		if sel {
			m = r.prefetchMA20
		}
		ranges := [][2]int64{{0, 8 * remotePageBytes}}
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			m("object", 16*remotePageBytes, ranges)
			for r.ahead.Load() != 0 {
				runtime.Gosched()
			}
		}
	})
	b.Run("disk-name", func(b *testing.B) {
		m := remoteDiskName
		if sel {
			m = remoteDiskNameMA20
		}
		b.ReportAllocs()
		for range b.N {
			ma20Sink = uint64(len(m("https://object.example/cold/a/", strings.Repeat("a", 48), "aa72925831ee0")))
		}
	})
	b.Run("disk-put", func(b *testing.B) {
		c := openRemoteDiskCache(b.TempDir(), 64<<20, new(remoteStats))
		defer c.close()
		m := c.put
		if sel {
			m = c.putMA20
		}
		data := ma20PageBytes(0)
		b.ResetTimer()
		b.ReportAllocs()
		for i := range b.N {
			m("verified.rpc", int64(i%128), data)
		}
	})
	for _, n := range []int{128, 8192} {
		data := ma20ReadIndex(n)
		b.Run(fmt.Sprintf("parse-%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if sel {
					r, e := parseRemoteReadIndexMA20(data)
					if e != nil {
						b.Fatal(e)
					}
					ma20Sink = uint64(len(r.payloads))
				} else {
					r, e := parseRemoteReadIndex(data)
					if e != nil {
						b.Fatal(e)
					}
					ma20Sink = uint64(len(r.entries))
				}
			}
		})
		b.Run(fmt.Sprintf("find-%d", n), func(b *testing.B) {
			a, e := parseRemoteReadIndex(data)
			if e != nil {
				b.Fatal(e)
			}
			z, e := parseRemoteReadIndexMA20(data)
			if e != nil {
				b.Fatal(e)
			}
			m := a.find
			if sel {
				m = z.find
			}
			b.ResetTimer()
			b.ReportAllocs()
			for i := range b.N {
				r, _ := m(uint64(((i*89)%n)*143 + 16))
				ma20Sink = r.off
			}
		})
		b.Run(fmt.Sprintf("lru-%d", n), func(b *testing.B) {
			a, c, keys := ma20Caches(n)
			m := a.hit
			if sel {
				m = c.hit
			}
			b.ResetTimer()
			b.ReportAllocs()
			for i := range b.N {
				ma20Sink = uint64(m(keys[(i*89)%n]).bytes)
			}
		})
	}
	b.Run("build-blocked-32", func(b *testing.B) {
		f, p, _ := ma20BuildFixture(b, 32)
		m := buildRemoteReadIndex
		if sel {
			m = buildRemoteReadIndexMA20
		}
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			idx, e := m(f, p.size, p.id, 1)
			if e != nil {
				b.Fatal(e)
			}
			ma20Sink = uint64(len(idx))
		}
	})
	b.Run("cohort-64", func(b *testing.B) {
		r := make(map[string]struct{}, 64)
		for i := range 64 {
			r[fmt.Sprintf("current\x00bucket\x00key-%06d", i)] = struct{}{}
		}
		m := remoteCohort
		if sel {
			m = remoteCohortMA20
		}
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			ma20Sink = uint64(len(m(r, false)))
		}
	})
}
