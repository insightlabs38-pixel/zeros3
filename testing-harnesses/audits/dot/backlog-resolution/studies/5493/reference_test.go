package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ends5485 struct{ A, B uint64 }
type window5485 struct {
	Quarter   string
	Snapshots []struct{ Name, SHA256 string }
}

func read5485(t *testing.T, p string) map[ends5485]string {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	m := map[ends5485]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		a := strings.Fields(sc.Text())
		if len(a) == 0 || strings.HasPrefix(a[0], "#") {
			continue
		}
		if len(a) != 3 {
			t.Fatal(a)
		}
		v, e := strconv.ParseUint(a[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		w, e := strconv.ParseUint(a[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		k := ends5485{v, w}
		if _, ok := m[k]; ok {
			t.Fatal("duplicate ends")
		}
		m[k] = a[2]
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	return m
}
func TestNativeAdjIsolatedPolicy5493(t *testing.T) {
	ctx := context.Background()
	raw, e := os.ReadFile(os.Getenv("ZS_CAIDA_WINDOWS5485"))
	if e != nil {
		t.Fatal(e)
	}
	var windows []window5485
	if e = json.Unmarshal(raw, &windows); e != nil || len(windows) != 2 {
		t.Fatal(e)
	}
	var oldShare, oldBytes, oldRuns = adjFoldShare, adjFoldBytes, adjRunsMax
	defer func() { adjFoldShare, adjFoldBytes, adjRunsMax = oldShare, oldBytes, oldRuns }()
	type policy struct {
		Name         string
		Share, Bytes int64
		Runs         int
		Rebuild      bool
	}
	policies := []policy{{"stock", oldShare, oldBytes, oldRuns, false}, {"delayed", 2, 0, 6, false}, {"rebuild", oldShare, oldBytes, oldRuns, true}}
	for _, w := range windows {
		for _, p := range policies {
			if len(w.Snapshots) != 7 {
				t.Fatal("window geometry")
			}
			db := t.TempDir()
			s, e := OpenStore(db)
			if e != nil {
				t.Fatal(e)
			}
			schema := &TypedSchema{}
			if e = schema.UnmarshalJSON([]byte(`{"fields":[{"id":1,"name":"from","type":"uint64"},{"id":2,"name":"to","type":"uint64"},{"id":4,"name":"label","type":"text"}],"key":["from","to"]}`)); e != nil {
				t.Fatal(e)
			}
			src, e := s.TypedCreate(schema, "longitudinal")
			if e != nil {
				t.Fatal(e)
			}
			def := AdjacencyDef{Source: src.ID, From: IndexField{Path: "from"}, To: IndexField{Path: "to"}, Label: &IndexField{Path: "label"}}
			id := ""
			prev := map[ends5485]string{}
			for epoch, shot := range w.Snapshots {
				now := read5485(t, filepath.Join(os.Getenv("ZS_CAIDA_DIR5485"), shot.Name))
				batch := &TypedBatch{}
				// Deterministic order (stock sorts by key); unchanged edges not written.
				keys := make([]ends5485, 0, len(now)+len(prev))
				for k, l := range now {
					if old, ok := prev[k]; !ok || old != l {
						keys = append(keys, k)
					}
				}
				for k := range prev {
					if _, ok := now[k]; !ok {
						keys = append(keys, k)
					}
				}
				slices.SortFunc(keys, func(a, b ends5485) int {
					if a.A < b.A {
						return -1
					}
					if a.A > b.A {
						return 1
					}
					if a.B < b.B {
						return -1
					}
					if a.B > b.B {
						return 1
					}
					return 0
				})
				for _, k := range keys {
					v, ok := now[k]
					o := TypedOp{Op: "delete", Key: []TypedValue{TypedUint(k.A), TypedUint(k.B)}}
					if ok {
						o.Op = "put"
						o.Set = []TypedCell{{4, TypedBytes(v)}}
					}
					batch.Ops = append(batch.Ops, o)
				}
				if len(batch.Ops) > 0 {
					if _, e = s.TypedCommit(src.ID, batch); e != nil {
						t.Fatal(e)
					}
				}
				prev = now
				// Actual degree and complete selected neighbour-label multiset oracle.
				lists := [2]map[uint64][]string{make(map[uint64][]string), make(map[uint64][]string)}
				verts := map[uint64]int{}
				for k, l := range now {
					lists[0][k.A] = append(lists[0][k.A], fmt.Sprintf("%d:%s", k.B, l))
					lists[1][k.B] = append(lists[1][k.B], fmt.Sprintf("%d:%s", k.A, l))
					verts[k.A]++
					verts[k.B]++
				}
				var vv []uint64
				for v := range verts {
					vv = append(vv, v)
				}
				slices.Sort(vv)
				var query []uint64
				for i := 0; i < len(vv); i += max(1, len(vv)/64) {
					query = append(query, vv[i])
				}
				slices.SortFunc(vv, func(a, b uint64) int {
					if verts[a] != verts[b] {
						return verts[b] - verts[a]
					}
					if a < b {
						return -1
					}
					if a > b {
						return 1
					}
					return 0
				})
				query = append(query, vv[:min(12, len(vv))]...)
				slices.Sort(query)
				query = slices.Compact(query)
				for _, dir := range []int{0, 1} {
					for _, v := range query {
						slices.Sort(lists[dir][v])
					}
				}
				adjFoldShare, adjFoldBytes, adjRunsMax = p.Share, p.Bytes, p.Runs
				before, allocatedBefore := disk5493(t, db)

				start := time.Now()
				var res *AdjResult
				if epoch == 0 {
					res, e = s.AdjCreate(def, AdjRefreshOptions{})
					if e == nil {
						id = res.ID
					}
				} else {
					res, e = s.AdjRefresh(id, AdjRefreshOptions{Rebuild: p.Rebuild})
				}
				took := time.Since(start)
				after, allocatedAfter := disk5493(t, db)
				if e != nil || res.State.Records != int64(len(now)) || !res.State.Complete {
					t.Fatal(p.Name, shot.Name, res, e)
				}
				// Explicit reset of decoded adj-page cache, independent of other caches/devices.
				c := &s.vols.adj
				c.mu.Lock()
				c.m = nil
				c.lru.Init()
				c.bytes = 0
				c.mu.Unlock()
				x, e := s.AdjOpen(id, 0)
				if e != nil {
					t.Fatal(e)
				}
				at := time.Now()
				var returned int
				for dir := range 2 {
					it := x.Iter(dir == 1)
					for _, v := range query {
						n, ok, e := x.Vertex(IndexInt(false, v))
						if e != nil {
							t.Fatal(e)
						}
						if !ok {
							if len(lists[dir][v]) != 0 {
								t.Fatal("vertex", v)
							}
							continue
						}
						d, e := x.Degree(dir == 1, n, nil)
						if e != nil || d != int64(len(lists[dir][v])) {
							t.Fatal("degree", p.Name, shot.Name, dir, v, d, e)
						}
						var actual []string
						for it.Seek(n, nil); it.Next(); {
							l, e := x.Label(it.Label())
							if e != nil {
								t.Fatal(e)
							}
							actual = append(actual, fmt.Sprintf("%d:%s", it.Neighbor(), l.bytes()))
						}
						if e = it.Err(); e != nil {
							t.Fatal(e)
						}
						slices.Sort(actual)
						if !slices.Equal(actual, lists[dir][v]) {
							t.Fatal("exact adjacency", p.Name, shot.Name, dir, v)
						}
						returned += len(actual)
					}
				}
				queryTime := time.Since(at)
				t.Logf("window%s epoch%d shot%s policy%s edges%d changes%d written%d folded%d steps%d runs%d rawPageReads%d logicalPageBytes%d rows%d writeNs%d queryNs%d logicalDiskDelta%d allocatedDelta%d", w.Quarter, epoch, shot.Name, p.Name, len(now), len(batch.Ops), res.Written, res.Folded, res.Steps, len(res.State.Runs), x.Pages.Load(), x.Bytes.Load(), returned, took.Nanoseconds(), queryTime.Nanoseconds(), after-before, allocatedAfter-allocatedBefore)
				x.Close()
				if epoch == len(w.Snapshots)-1 {
					if _, e = s.AdjVerify(ctx, id, 0); e != nil {
						t.Fatal("final native proof", p.Name, e)
					}
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func disk5493(t *testing.T, db string) (logical, allocated int64) {
	t.Helper()
	e := filepath.WalkDir(db, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if i.Mode().IsRegular() {
			logical += i.Size()
			if st, ok := i.Sys().(*syscall.Stat_t); ok {
				allocated += st.Blocks * 512
			} else {
				return fmt.Errorf("no allocated block receipt")
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
