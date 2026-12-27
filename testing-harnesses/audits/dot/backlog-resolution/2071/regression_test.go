package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

// stockReadIndexes2058 caches parsed read indexes by stub path and digest (LRU).
var stockReadIndexes2058 = struct {
	sync.Mutex
	m     map[remoteReadIndexKey]*remoteReadIndex
	order *adaptiveOrder2071 // least recently used first
	used  int64
}{m: map[remoteReadIndexKey]*remoteReadIndex{}}

// readIndex returns the body's verified read index, nil when it has none or
// it cannot be read intact (partial reads then fall back to whole records).
func (b *remoteBody) readIndexStock2058(path string) *remoteReadIndex {
	if b.side.ReadIndexBytes == 0 {
		return nil
	}
	k := remoteReadIndexKey{path, b.side.ReadIndexSHA256}
	c := &stockReadIndexes2058
	c.Lock()
	if ri := c.m[k]; ri != nil {
		if c.order != nil {
			c.order.touch(k)
		}
		c.Unlock()
		return ri
	}
	c.Unlock()
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	buf := make([]byte, b.side.ReadIndexBytes)
	_, err = f.ReadAt(buf, packHeaderSize)
	f.Close()
	if err != nil {
		return nil
	}
	if sum := sha256.Sum256(buf); hex.EncodeToString(sum[:]) != b.side.ReadIndexSHA256 {
		log.Printf("zeros3: read index of offloaded pack %s does not match its sidecar; reading records whole", b.side.ID)
		return nil
	}
	ri, err := parseRemoteReadIndex(buf)
	if err != nil {
		log.Printf("zeros3: offloaded pack %s: %v; reading records whole", b.side.ID, err)
		return nil
	}
	c.Lock()
	defer c.Unlock()
	if old := c.m[k]; old != nil {
		return old
	}
	if c.order == nil {
		c.order = newAdaptiveOrder2071()
	}
	c.m[k], c.used = ri, c.used+ri.bytes
	c.order.add(k)
	for c.used > remoteReadIndexCacheBytes && c.order.count() > 1 {
		v := c.order.pop()
		c.used -= c.m[v].bytes
		delete(c.m, v)
	}
	return ri
}

// Compact intrusive LRU: positions are stable slot indices, recycled on eviction.
// Index zero is a sentinel. The entire order, including its map, is reset together.
type adaptiveNode2071 struct {
	key        remoteReadIndexKey
	prev, next int
}
type adaptiveOrder2071 struct {
	small            []remoteReadIndexKey
	nodes            []adaptiveNode2071
	at               map[remoteReadIndexKey]int
	head, tail, free int
}

func newAdaptiveOrder2071() *adaptiveOrder2071 {
	return &adaptiveOrder2071{}
}
func (o *adaptiveOrder2071) unlink(i int) {
	p, n := o.nodes[i].prev, o.nodes[i].next
	if p != 0 {
		o.nodes[p].next = n
	} else {
		o.head = n
	}
	if n != 0 {
		o.nodes[n].prev = p
	} else {
		o.tail = p
	}
}
func (o *adaptiveOrder2071) back(i int) {
	o.nodes[i].prev, o.nodes[i].next = o.tail, 0
	if o.tail != 0 {
		o.nodes[o.tail].next = i
	} else {
		o.head = i
	}
	o.tail = i
}
func (o *adaptiveOrder2071) touch(k remoteReadIndexKey) {
	if o.at == nil {
		if n := len(o.small); n > 0 && o.small[n-1] == k {
			return
		}
		if i := slices.Index(o.small, k); i >= 0 {
			o.small = append(slices.Delete(o.small, i, i+1), k)
		}
		return
	}
	if i, ok := o.at[k]; ok && i != o.tail {
		o.unlink(i)
		o.back(i)
	}
}
func (o *adaptiveOrder2071) count() int {
	if o.at == nil {
		return len(o.small)
	}
	return len(o.at)
}
func (o *adaptiveOrder2071) add(k remoteReadIndexKey) {
	if o.at == nil {
		o.small = append(o.small, k)
		if len(o.small) <= 32 {
			return
		}
		old := o.small
		o.small = nil
		o.nodes = make([]adaptiveNode2071, 1, len(old)+1)
		o.at = make(map[remoteReadIndexKey]int, len(old))
		for _, v := range old {
			o.add(v)
		}
		return
	}
	i := o.free
	if i != 0 {
		o.free = o.nodes[i].next
		o.nodes[i] = adaptiveNode2071{key: k}
	} else {
		i = len(o.nodes)
		o.nodes = append(o.nodes, adaptiveNode2071{key: k})
	}
	o.at[k] = i
	o.back(i)
}
func (o *adaptiveOrder2071) pop() remoteReadIndexKey {
	if o.at == nil {
		k := o.small[0]
		o.small[0] = remoteReadIndexKey{}
		o.small = o.small[1:]
		return k
	}
	i := o.head
	k := o.nodes[i].key
	o.unlink(i)
	delete(o.at, k)
	o.nodes[i] = adaptiveNode2071{next: o.free}
	o.free = i
	if len(o.at) <= 16 {
		o.small = make([]remoteReadIndexKey, 0, len(o.at))
		for j := o.head; j != 0; j = o.nodes[j].next {
			o.small = append(o.small, o.nodes[j].key)
		}
		o.nodes, o.at = nil, nil
		o.head, o.tail, o.free = 0, 0, 0
	}
	return k
}

type lru2044 struct{}

func (c *lru2044) read(b *remoteBody, path string) *remoteReadIndex { return b.readIndex(path) }
func (c *lru2044) snapshot() ([]remoteReadIndexKey, int64) {
	c2 := &remoteReadIndexes
	c2.Lock()
	defer c2.Unlock()
	var a []remoteReadIndexKey
	for el := c2.order.Front(); el != nil; el = el.Next() {
		a = append(a, el.Value.(remoteReadIndexCacheEntry).key)
	}
	return a, c2.used
}
func nativeReset2058() {
	c := &remoteReadIndexes
	c.Lock()
	defer c.Unlock()
	c.m = map[remoteReadIndexKey]*list.Element{}
	c.order.Init()
	c.used = 0
}
func stockReset2044() {
	c := &stockReadIndexes2058
	c.Lock()
	defer c.Unlock()
	c.m = map[remoteReadIndexKey]*remoteReadIndex{}
	c.order = nil
	c.used = 0
}
func stockSnapshot2044() ([]remoteReadIndexKey, int64) {
	c := &stockReadIndexes2058
	c.Lock()
	defer c.Unlock()
	if c.order == nil {
		return nil, c.used
	}
	if c.order.at == nil {
		return slices.Clone(c.order.small), c.used
	}
	var keys []remoteReadIndexKey
	for i := c.order.head; i != 0; i = c.order.nodes[i].next {
		keys = append(keys, c.order.nodes[i].key)
	}
	return keys, c.used
}
func cpu2044() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogEarlierAdaptiveVsList2071(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	defer stockReset2044()
	defer nativeReset2058()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	// Real bytes: independently pinned complete upstream source archives from2042.
	files, e := filepath.Glob("/tmp/zs-resume/studies/2042/data/*/*.tar.gz")
	must(e)
	if len(files) < 6 {
		t.Fatal("actual archives")
	}
	var material []byte
	for _, path := range files {
		b, e := os.ReadFile(path)
		must(e)
		material = append(material, b...)
	}
	makeIndex := func(n int, base int) ([]byte, *remoteBody) {
		builder, e := s.newPackBuilder(tierHot, nil, n)
		must(e)
		seen := map[[32]byte]bool{}
		for i := 0; i < n; i++ {
			lo := base + i*32768
			b := material[lo : lo+32768]
			id := sha256.Sum256(b)
			if seen[id] {
				t.Fatal("distinct raw record")
			}
			seen[id] = true
			builder.Add(id, b)
		}
		path, entries, e := builder.Finish()
		must(e)
		info, check, e := verifyPackFile(path)
		must(e)
		if len(check) != len(entries) {
			t.Fatal("pack verify")
		}
		f, e := os.Open(path)
		must(e)
		ri, e := buildRemoteReadIndex(f, info.id, entries, 0)
		must(e)
		var hdr [packHeaderSize]byte
		_, e = f.ReadAt(hdr[:], 0)
		must(e)
		f.Close()
		must(os.Remove(path))
		parsed, e := parseRemoteReadIndex(ri)
		must(e)
		if len(parsed.entries) != n {
			t.Fatal("actual index entries")
		}
		id := sha256.Sum256(ri)
		body := &remoteBody{side: remoteSidecar{ID: info.id, ReadIndexBytes: int64(len(ri)), ReadIndexSHA256: hex.EncodeToString(id[:])}}
		data := append(hdr[:], ri...)
		t.Logf("actual raw pack records=%d read-index=%d pack=%s", n, len(ri), info.id)
		return data, body
	}
	small, bs := makeIndex(1, 0)
	large, bl := makeIndex(512, 65536)
	type entry struct {
		path string
		b    *remoteBody
	}
	dir := t.TempDir()
	build := func(n int, b *remoteBody, raw []byte, prefix string) []entry {
		v := make([]entry, n)
		for i := range v {
			p := filepath.Join(dir, fmt.Sprintf("%s-%05d.pack", prefix, i))
			must(os.WriteFile(p, raw, 0600))
			v[i] = entry{p, b}
		}
		return v
	}
	equal := func(a, b *remoteReadIndex) bool {
		if a == nil || b == nil {
			return a == b
		}
		if a.bytes != b.bytes || a.rawLog != b.rawLog || a.align != b.align || len(a.entries) != len(b.entries) {
			return false
		}
		for i, x := range a.entries {
			y := b.entries[i]
			if x.off != y.off || x.kind != y.kind || !bytes.Equal(x.data, y.data) {
				return false
			}
		}
		return true
	}
	// Actual eviction budget using authenticated large indices and distinct stub paths.
	n := int(remoteReadIndexCacheBytes/bl.side.ReadIndexBytes) + 25
	evict := build(n, bl, large, "evict")
	stockReset2044()
	nativeReset2058()
	c := &lru2044{}
	for i := 0; i < n+90; i++ {
		j := i
		if i >= n {
			j = (i * 97) % n
		}
		x := evict[j]
		a := x.b.readIndexStock2058(x.path)
		b := c.read(x.b, x.path)
		if !equal(a, b) || a == nil {
			t.Fatal("actual exact index")
		}
		q, u := stockSnapshot2044()
		r, v := c.snapshot()
		if u != v || !slices.Equal(q, r) {
			t.Fatal("exact LRU order/charge", i)
		}
	}
	q, u := stockSnapshot2044()
	t.Logf("actual eviction stubs=%d retained=%d charge=%d", n, len(q), u)
	bad := *bl
	bad.side.ReadIndexSHA256 = fmt.Sprintf("%064x", 1)
	if bad.readIndexStock2058(evict[0].path) != nil || c.read(&bad, evict[0].path) != nil {
		t.Fatal("invalid digest admitted")
	}
	stockReset2044()
	nativeReset2058()
	// Exact duplicate cold misses and racing verified hits, on owned local stubs.
	var wg sync.WaitGroup
	start := make(chan struct{})
	got := make([]*remoteReadIndex, 16)
	for i := range got {
		wg.Add(1)
		go func(i int) { defer wg.Done(); <-start; got[i] = evict[0].b.readIndex(evict[0].path) }(i)
	}
	close(start)
	wg.Wait()
	for _, p := range got {
		if p == nil || p != got[0] {
			t.Fatal("duplicate cold misses diverged")
		}
	}
	keys, charge := (&lru2044{}).snapshot()
	if len(keys) != 1 || charge != got[0].bytes {
		t.Fatal("duplicate cold charge")
	}
	start = make(chan struct{})
	for i := range 8 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for j := range 128 {
				x := evict[(i*37+j*13)%64]
				if p := x.b.readIndex(x.path); !equal(p, got[0]) {
					t.Error("concurrent verified hit mismatch")
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	keys, charge = (&lru2044{}).snapshot()
	seen := map[remoteReadIndexKey]bool{}
	for _, k := range keys {
		if seen[k] {
			t.Fatal("duplicate list node")
		}
		seen[k] = true
	}
	if charge != int64(len(keys))*got[0].bytes {
		t.Fatal("concurrent charge")
	}
	for _, n := range []int{16, 512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			v := build(n, bs, small, fmt.Sprint(n))
			defer stockReset2044()
			defer nativeReset2058()
			for pair := 0; pair < 8; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					stockReset2044()
					nativeReset2058()
					c := &lru2044{}
					runtime.GC()
					var fillA, fillB runtime.MemStats
					runtime.ReadMemStats(&fillA)
					fillCPU, fillWall := cpu2044(), time.Now()
					for _, x := range v {
						if arm == 0 {
							if x.b.readIndexStock2058(x.path) == nil {
								t.Fatal("warm")
							}
						} else {
							if c.read(x.b, x.path) == nil {
								t.Fatal("warm")
							}
						}
					}
					runtime.ReadMemStats(&fillB)
					elapsedCPU, elapsedWall := cpu2044()-fillCPU, time.Since(fillWall).Nanoseconds()
					runtime.GC()
					var live runtime.MemStats
					runtime.ReadMemStats(&live)
					var ord []remoteReadIndexKey
					var charge int64
					if arm == 0 {
						ord, charge = stockSnapshot2044()
					} else {
						ord, charge = c.snapshot()
					}
					t.Logf("cold fill stubs=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d live-heap-delta=%d retained=%d raw-charge=%d", n, pair, arm, elapsedCPU, elapsedWall, fillB.TotalAlloc-fillA.TotalAlloc, fillB.Mallocs-fillA.Mallocs, int64(live.HeapAlloc)-int64(fillA.HeapAlloc), len(ord), charge)
					for _, shape := range []string{"tail", "rotating"} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := cpu2044()
						now := time.Now()
						var sum int64
						for i := 0; i < 32768; i++ {
							k := n - 1
							if shape == "rotating" {
								k = (i*97 + 13) % n
							}
							x := v[k]
							var r *remoteReadIndex
							if arm == 0 {
								r = x.b.readIndexStock2058(x.path)
							} else {
								r = c.read(x.b, x.path)
							}
							if r == nil {
								t.Fatal("hot verified")
							}
							sum += r.bytes
						}
						cpu := cpu2044() - start
						wall := time.Since(now)
						runtime.ReadMemStats(&b)
						t.Logf("actual stubs=%d shape=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d sum=%d", n, shape, pair, arm, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, sum)
					}
				}
			}
		})
	}
}
