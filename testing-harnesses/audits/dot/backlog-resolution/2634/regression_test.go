package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"

	"os"

	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

type snapAgg2634 struct {
	first, last    string
	objects, bytes int64
}
type snapAggCache2634 struct {
	budget, charged    int
	s                  *Store
	nodes              map[volRef]snapAgg2634
	hits, misses, rows int
}

func (c *snapAggCache2634) node(ref volRef) (snapAgg2634, error) {
	if ref.n == 0 {
		return snapAgg2634{}, nil
	}
	if v, ok := c.nodes[ref]; ok {
		c.hits++
		return v, nil
	}
	c.misses++
	n, e := c.s.mapNode(snapMap, ref)
	if e != nil {
		return snapAgg2634{}, e
	}
	v := snapAgg2634{first: n.keys[0], last: n.keys[len(n.keys)-1]}
	if ref.level == 0 {
		for i := range n.keys {
			r, e := snapDecodeRow(n.vals[i])
			if e != nil {
				return snapAgg2634{}, e
			}
			v.objects++
			v.bytes += r.size
			c.rows++
		}
	} else {
		for i, k := range n.kids {
			r, e := c.node(k)
			if e != nil {
				return snapAgg2634{}, e
			}
			if r.first != n.keys[i] || i+1 < len(n.keys) && r.last >= n.keys[i+1] {
				return snapAgg2634{}, fmt.Errorf("%w: catalog node %x holds keys of another", errSnapshotCorrupt, k.sum)
			}
			v.last = r.last
			v.objects += r.objects
			v.bytes += r.bytes
		}
	}
	cost := len(v.first) + len(v.last) + 128
	if len(c.nodes) < 16384 && (c.budget == 0 || cost <= c.budget-c.charged) {
		c.charged += cost
		if c.nodes == nil {
			c.nodes = map[volRef]snapAgg2634{}
		}
		c.nodes[ref] = v
	}
	return v, nil
}
func (c *snapAggCache2634) summary(root *snapCatalog) error {
	v, e := c.node(root.tree)
	if e != nil {
		return e
	}
	if v.objects != root.objects || v.bytes != root.bytes {
		return fmt.Errorf("%w: the catalog has %d objects of %d bytes, its root says %d of %d", errSnapshotCorrupt, v.objects, v.bytes, root.objects, root.bytes)
	}
	return nil
}
func TestBacklogNativeSnapshotSummaryBudget2634(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	const count = 4096
	var keys []string
	for i := 0; i < count; i += 64 {
		req := TransactionRequest{Version: 1}
		for j := i; j < i+64; j++ {
			body := raw[j*2048 : (j+1)*2048]
			sum := fmt.Sprintf("%x", sha256.Sum256(body))
			key := fmt.Sprintf("%04d-%s", j, strings.Repeat(sum, 15))
			if len(key) > snapCatNameMax {
				t.Fatal("key contract")
			}
			keys = append(keys, key)
			req.Do = append(req.Do, TransactionChange{Put: "s3://fixture/" + key, Base64: body})
		}
		_, e = s.Transact(t.Context(), req)
		must(e)
	}

	var ids []string
	var want []snapshotSummary
	for j := 0; j < 6; j++ {
		if j > 0 {
			for i := 0; i < 8; i++ {
				idx := (j*127 + i*439) % len(keys)
				data := raw[idx*2048 : (idx+1)*2048]
				_, e = s.PutObject("fixture", keys[idx], append(bytes.Clone(data), []byte(fmt.Sprintf(" generation %d", j))...), "", nil)
				must(e)
			}
		}

		snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
		must(e)
		c, e := s.snapCatalogAt(snap.SnapshotID)
		must(e)
		if c == nil || c.objects != int64(count) {
			t.Fatal("not native catalog", snap)
		}
		ids = append(ids, c.id)
		want = append(want, c.summary())
		t.Logf("native catalog %s rows=%d bytes=%d root=%x descriptor=%d SHA=%x", c.id, c.objects, c.bytes, c.tree.sum, len(c.raw), sha256.Sum256(c.raw))
	}
	must(s.Close())
	for rep := 0; rep < 4; rep++ {
		for _, mode := range []string{"visitor", "subtree-count", "native"} {
			s, e = OpenStore(dir)
			must(e)
			debug.FreeOSMemory()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			var got []snapshotSummary
			cache := snapAggCache2634{s: s}
			native := &snapSummaryMemo{}

			for _, id := range ids {
				c, e := s.snapCatalogAt(id)
				must(e)
				if mode == "visitor" {
					must(s.snapRows(c, func(string, *snapRow) error { return nil }))
				} else if mode == "native" {
					must(native.check(s, c))
				} else {
					must(cache.summary(c))
				}
				got = append(got, c.summary())
			}
			if mode == "native" {
				if native.charged > snapSummaryMemoMaxBytes || len(native.nodes) > snapSummaryMemoMax || native.charged < snapSummaryMemoMaxBytes-8192 {
					t.Fatal("native retained budget", native.charged, len(native.nodes))
				}
				cache.charged = native.charged
			}
			if mode == "subtree-count" && cache.charged <= snapSummaryMemoMaxBytes {
				t.Fatal("fixture did not exercise byte limit", cache.charged)
			}
			runtime.ReadMemStats(&post)
			wall := time.Since(start)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("summary mismatch")
			}
			t.Logf("rep=%d mode=%s actual snapshots=%d rows=%d allocated=%d mallocs=%d wall=%s hits=%d misses=%d decoded rows=%d retained charge=%d entries=%d", rep, mode, len(ids), len(ids)*count, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, wall, cache.hits, cache.misses, cache.rows, cache.charged, max(len(cache.nodes), len(native.nodes)))
			must(s.Close())
		}
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	actual, e := s.listSnapshotSummaries()
	must(e)
	if !reflect.DeepEqual(actual, want) {
		t.Fatal("whole native list differs")
	}
	c, e := s.snapCatalogAt(ids[0])
	must(e)
	for _, kind := range []string{"missing-node", "count-mismatch", "bytes-mismatch"} {
		bad := *c
		if kind == "missing-node" {
			bad.tree.sum = sha256.Sum256([]byte("absent isolated catalog fixture"))
		} else if kind == "count-mismatch" {
			bad.objects++
		} else {
			bad.bytes++
		}
		_, stock := s.snapDescriptor(&bad)
		native := &snapSummaryMemo{}
		must(native.check(s, c))
		v := native.check(s, &bad)
		if v != nil && !errors.Is(v, errSnapshotCorrupt) {
			v = fmt.Errorf("%w: %w", errSnapshotCorrupt, v)
		}
		if stock == nil || v == nil || stock.Error() != v.Error() {
			t.Fatal("validation parity", kind, stock, v)
		}
	}
}
