package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

type snapAgg2621 struct {
	first, last    string
	objects, bytes int64
}
type snapAggCache2621 struct {
	s                  *Store
	nodes              map[volRef]snapAgg2621
	hits, misses, rows int
}

func (c *snapAggCache2621) node(ref volRef) (snapAgg2621, error) {
	if ref.n == 0 {
		return snapAgg2621{}, nil
	}
	if v, ok := c.nodes[ref]; ok {
		c.hits++
		return v, nil
	}
	c.misses++
	n, e := c.s.mapNode(snapMap, ref)
	if e != nil {
		return snapAgg2621{}, e
	}
	v := snapAgg2621{first: n.keys[0], last: n.keys[len(n.keys)-1]}
	if ref.level == 0 {
		for i := range n.keys {
			r, e := snapDecodeRow(n.vals[i])
			if e != nil {
				return snapAgg2621{}, e
			}
			v.objects++
			v.bytes += r.size
			c.rows++
		}
	} else {
		for i, k := range n.kids {
			r, e := c.node(k)
			if e != nil {
				return snapAgg2621{}, e
			}
			if r.first != n.keys[i] || i+1 < len(n.keys) && r.last >= n.keys[i+1] {
				return snapAgg2621{}, fmt.Errorf("%w: catalog node %x holds keys of another", errSnapshotCorrupt, k.sum)
			}
			v.last = r.last
			v.objects += r.objects
			v.bytes += r.bytes
		}
	}
	if len(c.nodes) < 16384 {
		if c.nodes == nil {
			c.nodes = map[volRef]snapAgg2621{}
		}
		c.nodes[ref] = v
	}
	return v, nil
}
func (c *snapAggCache2621) summary(root *snapCatalog) error {
	v, e := c.node(root.tree)
	if e != nil {
		return e
	}
	if v.objects != root.objects || v.bytes != root.bytes {
		return fmt.Errorf("%w: the catalog has %d objects of %d bytes, its root says %d of %d", errSnapshotCorrupt, v.objects, v.bytes, root.objects, root.bytes)
	}
	return nil
}
func TestBacklogSnapshotSummarySubtree2621(t *testing.T) {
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
	root := filepath.Join(runtime.GOROOT(), "src")
	var staged []TransactionChange
	var total int
	var files []string
	flush := func() {
		if len(staged) == 0 {
			return
		}
		_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
		must(e)
		staged = nil
		total = 0
	}
	count := 0
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if count >= 4096 {
			return fs.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if len(data) > 512<<10 {
			return nil
		}
		if total+len(data) > 4<<20 || len(staged) >= 128 {
			flush()
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		// Transaction URI accepts real path segments; encode only segments, preserving actual hierarchy.
		parts := strings.Split(filepath.ToSlash(rel), "/")
		for i := range parts {
			parts[i] = url.PathEscape(parts[i])
		}
		key := strings.Join(parts, "/")
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + key, Base64: data})
		files = append(files, path)
		total += len(data)
		count++
		return nil
	})
	must(e)
	flush()
	if count != 4096 {
		t.Fatal("actual source corpus", count)
	}
	var ids []string
	var want []snapshotSummary
	for j := 0; j < 6; j++ {
		if j > 0 {
			for i := 0; i < 8; i++ {
				idx := (j*127 + i*439) % len(files)
				data, e := os.ReadFile(files[idx])
				must(e)
				rel, e := filepath.Rel(root, files[idx])
				must(e)
				// Add a deterministic copy of real bytes to distinguish content generation.
				rel = filepath.ToSlash(rel)
				_, e = s.PutObject("fixture", rel, append(data, []byte(fmt.Sprintf("\n// local snapshot fixture generation %d\n", j))...), "", nil)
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
		for _, mode := range []string{"visitor", "subtree"} {
			s, e = OpenStore(dir)
			must(e)
			debug.FreeOSMemory()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			var got []snapshotSummary
			cache := snapAggCache2621{s: s}
			for _, id := range ids {
				c, e := s.snapCatalogAt(id)
				must(e)
				if mode == "visitor" {
					must(s.snapRows(c, func(string, *snapRow) error { return nil }))
				} else {
					must(cache.summary(c))
				}
				got = append(got, c.summary())
			}
			runtime.ReadMemStats(&post)
			wall := time.Since(start)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("summary mismatch")
			}
			t.Logf("rep=%d mode=%s actual snapshots=%d rows=%d allocated=%d mallocs=%d wall=%s hits=%d misses=%d decoded rows=%d", rep, mode, len(ids), len(ids)*count, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, wall, cache.hits, cache.misses, cache.rows)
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
		cache := snapAggCache2621{s: s}
		v := cache.summary(&bad)
		if v != nil && !errors.Is(v, errSnapshotCorrupt) {
			v = fmt.Errorf("%w: %w", errSnapshotCorrupt, v)
		}
		if stock == nil || v == nil || stock.Error() != v.Error() {
			t.Fatal("validation parity", kind, stock, v)
		}
	}
}
