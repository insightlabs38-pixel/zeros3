package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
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
func remote262StockHit(b *remoteBody, path string) *remoteReadIndex {
	if b.side.ReadIndexBytes == 0 {
		return nil
	}
	k := remoteReadIndexKey{path, b.side.ReadIndexSHA256}
	c := &remoteReadIndexes
	c.Lock()
	if ri := c.m[k]; ri != nil {
		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}
		c.Unlock()
		return ri
	}
	c.Unlock()
	return nil
}

func TestBacklogRemote262LRU(t *testing.T) {
	remoteReadIndexes.Lock()
	oldM, oldOrder, oldUsed := remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	defer func() {
		remoteReadIndexes.Lock()
		defer remoteReadIndexes.Unlock()
		remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = oldM, oldOrder, oldUsed
	}()
	f := remote262Fixtures(t, 512)
	var total int64
	for _, x := range f {
		total += x.idx.bytes
	}
	t.Logf("actual_stubs=%d native_verified_index_bytes=%d", len(f), total)
	for _, n := range []int{64, 256, 512} {
		for _, mode := range []string{"same", "burst", "random"} {
			trace := make([]int, 65536)
			r := rand.New(rand.NewSource(int64(n)))
			for i := range trace {
				switch mode {
				case "same":
					trace[i] = n - 1
				case "burst":
					trace[i] = (i / 16) % n
				default:
					trace[i] = r.Intn(n)
				}
			}
			expected := &remote262Slice{entries: map[remoteReadIndexKey]*remoteReadIndex{}}
			for _, x := range f[:n] {
				expected.entries[x.key] = x.idx
				expected.order = append(expected.order, x.key)
			}
			for _, i := range trace {
				expected.hit(f[i].key)
			}
			for rep := 0; rep < 4; rep++ {
				for _, v := range []int{rep % 3, (rep + 1) % 3, (rep + 2) % 3} {
					var hit func(remoteReadIndexKey) *remoteReadIndex
					var order func() []remoteReadIndexKey
					if v == 2 {
						c := &remote262Linked{entries: map[remoteReadIndexKey]*list.Element{}}
						for _, x := range f[:n] {
							c.entries[x.key] = c.l.PushBack(remote262Node{x.key, x.idx})
						}
						hit, order = c.hit, c.order
					} else {
						c := &remote262Slice{entries: map[remoteReadIndexKey]*remoteReadIndex{}, tail: v == 1}
						for _, x := range f[:n] {
							c.entries[x.key] = x.idx
							c.order = append(c.order, x.key)
						}
						hit = c.hit
						order = func() []remoteReadIndexKey { return c.order }
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for _, i := range trace {
						if hit(f[i].key) != f[i].idx {
							t.Fatal("exact cache pointer")
						}
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(expected.order, order()) {
						t.Fatal("exact LRU ordering")
					}
					t.Logf("stubs=%d pattern=%s rep=%d variant=%d wall=%s alloc=%d", n, mode, rep, v, d, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	// Both actual native candidate and exact original cache-hit path use the same loaded verified indexes.
	for _, n := range []int{64, 512} {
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
			var want []remoteReadIndexKey
			for rep := 0; rep < 4; rep++ {
				for _, native := range []bool{rep%2 == 1, rep%2 == 0} {
					remoteReadIndexes.Lock()
					remoteReadIndexes.m = map[remoteReadIndexKey]*remoteReadIndex{}
					remoteReadIndexes.order = nil
					remoteReadIndexes.used = 0
					for _, v := range f[:n] {
						remoteReadIndexes.m[v.key] = v.idx
						remoteReadIndexes.order = append(remoteReadIndexes.order, v.key)
						remoteReadIndexes.used += v.idx.bytes
					}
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
							got = remote262StockHit(v.body, v.key.path)
						}
						if got != v.idx {
							t.Fatal("exact native cache hit")
						}
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					remoteReadIndexes.Lock()
					order := slices.Clone(remoteReadIndexes.order)
					remoteReadIndexes.Unlock()
					if want == nil {
						want = order
					} else if !reflect.DeepEqual(want, order) {
						t.Fatal("native exact order")
					}
					t.Logf("native stubs=%d pattern=%s rep=%d candidate=%t wall=%s alloc=%d", n, pattern, rep, native, d, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	// Actual native stock hit sequence on all local verified stubs, not only the reference order.
	remoteReadIndexes.Lock()
	remoteReadIndexes.order = nil
	remoteReadIndexes.m = map[remoteReadIndexKey]*remoteReadIndex{}
	remoteReadIndexes.used = 0
	remoteReadIndexes.Unlock()
	for _, x := range f {
		if x.body.readIndex(x.key.path) == nil {
			t.Fatal("reload actual native")
		}
	}
	for i := range 65536 {
		j := (i / 16) % len(f)
		got := f[j].body.readIndex(f[j].key.path)
		if got == nil || !bytes.Equal(got.entries[0].data, f[j].idx.entries[0].data) {
			t.Fatal("native read bytes")
		}
	}
	oldLimit := remoteReadIndexCacheBytes
	defer func() { remoteReadIndexCacheBytes = oldLimit }()
	remoteReadIndexCacheBytes = total / 32
	remoteReadIndexes.Lock()
	remoteReadIndexes.order = nil
	remoteReadIndexes.m = map[remoteReadIndexKey]*remoteReadIndex{}
	remoteReadIndexes.used = 0
	remoteReadIndexes.Unlock()
	model := map[remoteReadIndexKey]int64{}
	var order []remoteReadIndexKey
	var used int64
	rand := rand.New(rand.NewSource(262))
	for i := 0; i < 2048; i++ {
		x := f[rand.Intn(len(f))]
		if got := x.body.readIndex(x.key.path); got == nil || !reflect.DeepEqual(got, x.idx) {
			t.Fatal("actual native cold index")
		}
		if _, had := model[x.key]; had {
			j := slices.Index(order, x.key)
			order = append(slices.Delete(order, j, j+1), x.key)
		} else {
			model[x.key] = x.idx.bytes
			used += x.idx.bytes
			order = append(order, x.key)
			for used > remoteReadIndexCacheBytes && len(order) > 1 {
				old := order[0]
				order = order[1:]
				used -= model[old]
				delete(model, old)
			}
		}
		if i%16 == 0 {
			remoteReadIndexes.Lock()
			same := used == remoteReadIndexes.used && len(model) == len(remoteReadIndexes.m) && reflect.DeepEqual(order, remoteReadIndexes.order)
			remoteReadIndexes.Unlock()
			if !same {
				t.Fatal("exact native capped admission/order", i)
			}
		}
	}
	t.Logf("native controlled cap=%d actual_reads=2048 final_rows=%d", remoteReadIndexCacheBytes, len(order))

}
