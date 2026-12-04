package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

var lr14Boundary = sha256.Sum256([]byte("lr14-original-root-v1"))

type lr14Meter struct {
	mu  sync.Mutex
	c   lr14Charge
	req int
	by  [6]int
}

func (m *lr14Meter) add(op byte, c lr14Charge) {
	m.mu.Lock()
	m.req++
	m.by[op] += c.plain
	m.c.plain += c.plain
	m.c.zip += c.zip
	m.c.bitmap += c.bitmap
	m.c.coords += c.coords
	m.c.front += c.front
	m.c.combination += c.combination
	m.mu.Unlock()
}
func lr14Local(t *projectionTree, scope projectionScope, m *lr14Meter, codec bool) *projectionPeer {
	e := &projectionCacheEntry{tree: t, token: [16]byte{1, 2, 3}, mirror: true, bucketExists: true}
	exchange := func(op byte, token [16]byte, d []byte) ([]byte, error) {
		if op != projectionRootRequest && token != e.token {
			return nil, errProjectionStale
		}
		raw, err := projectionQuery(e, op, d)
		fixed := len(projectionRequestBody(scope, op, token, nil)) + 32
		if err == nil {
			if codec {
				m.add(op, lr14ChargeProof(op, d, raw, fixed, true))
			} else {
				m.add(op, lr14Charge{plain: fixed + len(d) + len(raw)})
			}
		}
		return raw, err
	}
	return &projectionPeer{boundary: scope.boundary, exchange: exchange}
}

type lr14Tree struct {
	tree   *projectionTree
	values map[string][32]byte
}

func lr14TreeFor(t *testing.T, m map[string][32]byte) lr14Tree {
	t.Helper()
	rows := make([]projectionRow, 0, len(m))
	for k, sum := range m {
		row := newProjectionRow(lr14Boundary, k, sum)
		row.guard = sha256.Sum256([]byte("scope/guard:" + k))
		rows = append(rows, row)
	}
	rt, err := newProjectionTree(lr14Boundary, rows)
	if err != nil {
		t.Fatal(err)
	}
	return lr14Tree{tree: rt, values: m}
}
func lr14MakeTarget(keys []string, changes int, unrelated bool) (map[string][32]byte, map[string][32]byte) {
	m := make(map[string][32]byte, len(keys))
	for _, k := range keys {
		m[k] = sha256.Sum256([]byte("src/v1/" + k))
	}
	n := maps.Clone(m)
	if unrelated {
		clear(n)
		for _, k := range keys {
			id := sha256.Sum256([]byte("other/" + k))
			n[fmt.Sprintf("unrelated/%x", id)] = id
		}
		return m, n
	}
	for i, k := range keys[:min(changes, len(keys))] {
		switch i % 3 {
		case 0:
			n[k] = sha256.Sum256([]byte("src/v2/" + k))
		case 1:
			delete(n, k)
		case 2:
			n["newVersion/"+k] = sha256.Sum256([]byte("src/release/" + k))
		}
	}
	return m, n
}
func lr14Oracle(t *testing.T, p projectionPlan, left, right map[string][32]byte, mirror bool) {
	t.Helper()
	want := make(map[string]byte)
	for k, v := range left {
		if new, ok := right[k]; !ok {
			want[k] = 3
		} else if v != new {
			want[k] = 2
		}
	}
	for k := range right {
		if _, ok := left[k]; !ok {
			want[k] = 1
		}
	}
	for i, e := range p.edits {
		if i >= len(p.status) || p.status[i] != want[e.key] {
			t.Fatalf("status differs for %s", e.key)
		}
		if !e.remove && e.sum != right[e.key] {
			t.Fatalf("value differs for %s", e.key)
		}
		delete(want, e.key)
	}
	if len(want) != 0 {
		t.Fatalf("independent oracle missed %d cases", len(want))
	}
	if mirror {
		for _, guard := range p.guards {
			if guard.sum != sha256.Sum256([]byte("scope/guard:"+guard.key)) {
				t.Fatal("guard did not preserve identity")
			}
		}
	}
}
func lr14KeysFor(t *testing.T, family string) []string {
	t.Helper()
	if family == "development" || family == "random-control" {
		keys := make([]string, 4096)
		for i := range keys {
			if family == "development" {
				keys[i] = fmt.Sprintf("project/group-%d/file-%08d.bin", i%8, i)
			}
			if family == "random-control" {
				keys[i] = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint("letter-", i))))
			}
		}
		return keys
	}
	raw, e := os.ReadFile("input/" + family + ".paths")
	if e != nil {
		t.Fatal(e)
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
}

// All in-memory alternative sizes are measurement-only. They never reach
// a server or change the signature/MAC/root decision of the original tree.
func TestLR14Matrix(t *testing.T) {
	phase := os.Getenv("LR14_PHASE")
	families := []string{"development"}
	if phase == "holdout" {
		families = []string{"go", "kube", "python", "random-control"}
	}
	ds := projectionScope{bucket: "to", prefix: "replica", boundary: lr14Boundary}
	ss := projectionScope{bucket: "from", prefix: "source", boundary: lr14Boundary}
	for _, family := range families {
		keys := lr14KeysFor(t, family)
		parts := [][]string{keys[:4096]}
		if len(keys) > 4096 {
			parts = append(parts, keys[4096:min(4096+16384, len(keys))])
		}
		for part, key := range parts {
			args := []int{0, 1, 24, 256, len(key) / 4, -1}
			if phase != "holdout" {
				args = []int{0, 1, 24, 256}
			}
			for _, amount := range args {
				name := fmt.Sprintf("%s/%d/%d", family, part, amount)
				t.Run(name, func(t *testing.T) {
					left, right := lr14MakeTarget(key, amount, amount < 0)
					ld, lS := lr14TreeFor(t, left), lr14TreeFor(t, right)
					var stock, over, large lr14Meter
					at := time.Now()
					baseline, e := projectionCompare(lr14Local(ld.tree, ds, &stock, true), lr14Local(lS.tree, ss, &stock, true), true)
					codecNS := time.Since(at).Nanoseconds()
					if e != nil {
						t.Fatal(e)
					}
					lr14Oracle(t, baseline, left, right, true)
					fixed := len(projectionRequestBody(ds, projectionBranchesRequest, [16]byte{}, nil)) + len(projectionRequestBody(ss, projectionBranchesRequest, [16]byte{}, nil)) + 64
					for _, lesson := range []struct {
						label     string
						max, wave int
						meter     *lr14Meter
					}{{"bounded", 4600, 2300, &over}, {"wide", 70000, 35000, &large}} {
						st := &lr14Waves{limit: lesson.max, fixed: fixed, perWave: lesson.wave}
						got, e := lr14CompareOverlap(lr14Local(ld.tree, ds, lesson.meter, false), lr14Local(lS.tree, ss, lesson.meter, false), true, st)
						if e != nil || !reflect.DeepEqual(baseline, got) {
							t.Fatalf("overlap plan differs: %v", e)
						}
						if lesson.meter.c.plain-stock.c.plain > st.spent || st.spent > st.limit {
							t.Fatal("overlap is over budget")
						}
						t.Logf("WAVES,%s,%d,%d,%d,%s,%d,%d,%d,%d,%d,%d,%d", family, part, len(key), amount, lesson.label, baseline.rounds, st.steps, stock.c.plain, lesson.meter.c.plain, lesson.meter.req, st.queued, st.spent)
					}
					t.Logf("BODY,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d", family, part, len(key), amount, len(baseline.edits), stock.req, stock.c.plain, stock.c.zip, stock.c.bitmap, stock.c.coords, stock.c.front, stock.c.combination, stock.by[1], stock.by[2], stock.by[3], stock.by[4], codecNS)
				})
			}
		}
	}
}
