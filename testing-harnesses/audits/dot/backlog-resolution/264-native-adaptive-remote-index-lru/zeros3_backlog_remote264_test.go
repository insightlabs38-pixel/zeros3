package main

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/rand"
	"runtime"
	"time"
	"unsafe"

	"os"
	"path/filepath"
	"reflect"

	"slices"
	"sync"
	"testing"
)

type remote262Fixture struct {
	key  remoteReadIndexKey
	body *remoteBody
	idx  *remoteReadIndex
}

func remote262Fixtures(t *testing.T, n int) []remote262Fixture {
	t.Helper()
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var out []remote262Fixture
	for i := 0; i < n; i++ {
		off := (i * 7919) % (len(raw) - (64 << 10))
		data := raw[off : off+(64<<10)]
		b, e := s.newPackBuilder(tierHot, nil, 1)
		if e != nil {
			t.Fatal(e)
		}
		b.Add(sha256.Sum256(data), data)
		path, entries, e := b.Finish()
		if e != nil || len(entries) != 1 {
			t.Fatal(e)
		}
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		id := hex.EncodeToString(b.sum[:])
		idx, e := buildRemoteReadIndex(f, st.Size(), id, 0)
		if e != nil || len(idx) == 0 {
			t.Fatal("actual verified read index", e)
		}
		ie := entries[0]
		sum := sha256.Sum256(idx)
		side := remoteSidecar{Version: remoteSidecarVersion, ID: id, Key: "packs/" + id + packFileSuffix, Size: st.Size(), ObjectSize: st.Size(), IndexOffset: int64(ie.off) + int64(ie.stored), ReadIndexBytes: int64(len(idx)), ReadIndexSHA256: hex.EncodeToString(sum[:])}
		h := sha256.New()
		if _, e = io.Copy(h, io.NewSectionReader(f, 0, st.Size())); e != nil {
			t.Fatal(e)
		}
		side.ObjectSHA256 = hex.EncodeToString(h.Sum(nil))
		if e = side.validate(); e != nil {
			t.Fatal("actual sidecar", e)
		}
		stub, e := writeRemoteStub(dir, f, side, idx)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if e = os.Remove(path); e != nil {
			t.Fatal(e)
		}
		body := &remoteBody{side: side}
		parsed := body.readIndex(stub)
		if parsed == nil {
			t.Fatal("actual native verified local stub")
		}
		want, e := parseRemoteReadIndex(idx)
		if e != nil || !reflect.DeepEqual(parsed, want) {
			t.Fatal("read index exact", e)
		}
		out = append(out, remote262Fixture{remoteReadIndexKey{stub, side.ReadIndexSHA256}, body, parsed})
	}
	return out
}

type remote262Slice struct {
	mu      sync.Mutex
	entries map[remoteReadIndexKey]*remoteReadIndex
	order   []remoteReadIndexKey
	tail    bool
}

func (c *remote262Slice) hit(k remoteReadIndexKey) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.entries[k]
	if v == nil {
		return nil
	}
	if c.tail && len(c.order) > 0 && c.order[len(c.order)-1] == k {
		return v
	}
	if i := slices.Index(c.order, k); i >= 0 {
		c.order = append(slices.Delete(c.order, i, i+1), k)
	}
	return v
}

type remote262Node struct {
	k remoteReadIndexKey
	v *remoteReadIndex
}
type remote262Linked struct {
	mu      sync.Mutex
	entries map[remoteReadIndexKey]*list.Element
	l       list.List
}

func (c *remote262Linked) hit(k remoteReadIndexKey) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[k]
	if e == nil {
		return nil
	}
	c.l.MoveToBack(e)
	return e.Value.(remote262Node).v
}
func (c *remote262Linked) order() []remoteReadIndexKey {
	o := make([]remoteReadIndexKey, 0, c.l.Len())
	for e := c.l.Front(); e != nil; e = e.Next() {
		o = append(o, e.Value.(remote262Node).k)
	}
	return o
}

func remote264Keys(o *remoteReadIndexOrder) []remoteReadIndexKey {
	if o == nil {
		return nil
	}
	if o.at == nil {
		return slices.Clone(o.small)
	}
	keys := make([]remoteReadIndexKey, 0, len(o.at))
	for i := o.head; i != 0; i = o.nodes[i].next {
		if len(keys) >= len(o.at) {
			panic("LRU cycle")
		}
		keys = append(keys, o.nodes[i].key)
	}
	return keys
}
func TestBacklogRemote264Native(t *testing.T) {
	remoteReadIndexes.Lock()
	oldM, oldOrder, oldUsed := remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	oldLimit := remoteReadIndexCacheBytes
	defer func() {
		remoteReadIndexCacheBytes = oldLimit
		remoteReadIndexes.Lock()
		defer remoteReadIndexes.Unlock()
		remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = oldM, oldOrder, oldUsed
	}()
	f := remote262Fixtures(t, 512)
	var total int64
	for _, x := range f {
		total += x.idx.bytes
	}
	for rep := 0; rep < 4; rep++ {
		for _, native := range []bool{rep%2 == 1, rep%2 == 0} {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			if native {
				order := newRemoteReadIndexOrder()
				for _, x := range f {
					order.add(x.key)
				}
				runtime.KeepAlive(order)
			} else {
				var order []remoteReadIndexKey
				for _, x := range f {
					order = append(order, x.key)
				}
				runtime.KeepAlive(order)
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&b)
			t.Logf("actual 512-entry directory construction rep=%d native=%t wall=%s allocated=%d", rep, native, elapsed, b.TotalAlloc-a.TotalAlloc)
		}
	}
	for _, n := range []int{1, 8, 32, 64, 256, 512} {
		for _, pattern := range []string{"same", "burst", "random"} {
			trace := make([]int, 65536)
			r := rand.New(rand.NewSource(int64(n)))
			for i := range trace {
				switch pattern {
				case "same":
					trace[i] = n - 1
				case "burst":
					trace[i] = (i / 16) % n
				default:
					trace[i] = r.Intn(n)
				}
			}
			var expected []remoteReadIndexKey
			for rep := 0; rep < 4; rep++ {
				for _, native := range []bool{rep%2 == 1, rep%2 == 0} {
					c := &remote262Slice{entries: map[remoteReadIndexKey]*remoteReadIndex{}}
					remoteReadIndexes.Lock()
					remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, newRemoteReadIndexOrder(), 0
					for _, x := range f[:n] {
						c.entries[x.key] = x.idx
						c.order = append(c.order, x.key)
						remoteReadIndexes.m[x.key] = x.idx
						remoteReadIndexes.order.add(x.key)
						remoteReadIndexes.used += x.idx.bytes
					}
					slots := cap(remoteReadIndexes.order.nodes)
					remoteReadIndexes.Unlock()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for _, i := range trace {
						v := f[i]
						var got *remoteReadIndex
						if native {
							got = v.body.readIndex(v.key.path)
						} else {
							got = c.hit(v.key)
						}
						if got != v.idx {
							t.Fatal("exact hit")
						}
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					var order []remoteReadIndexKey
					if native {
						remoteReadIndexes.Lock()
						order = remote264Keys(remoteReadIndexes.order)
						remoteReadIndexes.Unlock()
					} else {
						order = c.order
					}
					if expected == nil {
						expected = slices.Clone(order)
					} else if !reflect.DeepEqual(expected, order) {
						t.Fatal("exact LRU order")
					}
					t.Logf("stubs=%d pattern=%s rep=%d native=%t wall=%s alloc=%d node_backing=%d", n, pattern, rep, native, d, b.TotalAlloc-a.TotalAlloc, uintptr(slots)*unsafe.Sizeof(remoteReadIndexNode{}))
				}
			}
		}
	}
	// Actual cold native stubs and bounded slot reuse under existing cap semantics.
	remoteReadIndexCacheBytes = total / 8
	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	have := map[remoteReadIndexKey]int64{}
	var order []remoteReadIndexKey
	var used int64
	r := rand.New(rand.NewSource(264))
	peak := 0
	for i := range 4096 {
		if i == 2048 {
			remoteReadIndexCacheBytes = total / 32
		}
		x := f[r.Intn(len(f))]
		got := x.body.readIndex(x.key.path)
		if got == nil || !reflect.DeepEqual(got, x.idx) {
			t.Fatal("exact cold native index")
		}
		if _, ok := have[x.key]; ok {
			j := slices.Index(order, x.key)
			order = append(slices.Delete(order, j, j+1), x.key)
		} else {
			have[x.key] = x.idx.bytes
			used += x.idx.bytes
			order = append(order, x.key)
			peak = max(peak, len(order))
			for used > remoteReadIndexCacheBytes && len(order) > 1 {
				old := order[0]
				order = order[1:]
				used -= have[old]
				delete(have, old)
			}
		}
		if i%16 == 0 {
			remoteReadIndexes.Lock()
			equal := reflect.DeepEqual(order, remote264Keys(remoteReadIndexes.order)) && used == remoteReadIndexes.used && len(have) == len(remoteReadIndexes.m) && len(remoteReadIndexes.order.nodes) <= peak+1
			remoteReadIndexes.Unlock()
			if !equal {
				t.Fatal("real capped order/slot reuse", i)
			}
		}
	}
	// Independent concurrent normal reads.
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 512 {
				x := f[(i/8+worker*13)%len(f)]
				got := x.body.readIndex(x.key.path)
				if got == nil || !reflect.DeepEqual(got, x.idx) {
					t.Errorf("concurrent exact cache %d", worker)
					return
				}
			}
		}()
	}
	wg.Wait()
	remoteReadIndexes.Lock()
	defer remoteReadIndexes.Unlock()
	keys := remote264Keys(remoteReadIndexes.order)
	seen := map[remoteReadIndexKey]bool{}
	var charge int64
	for _, k := range keys {
		if seen[k] || remoteReadIndexes.m[k] == nil {
			t.Fatal("native LRU membership")
		}
		seen[k] = true
		charge += remoteReadIndexes.m[k].bytes
	}
	if len(keys) != len(remoteReadIndexes.m) || charge != remoteReadIndexes.used || charge > remoteReadIndexCacheBytes && len(keys) > 1 {
		t.Fatal("LRU charge")
	}
	t.Logf("actual_stubs=%d final_capped=%d recycled_slots=%d used=%d", len(f), len(keys), len(remoteReadIndexes.order.nodes), charge)
}
