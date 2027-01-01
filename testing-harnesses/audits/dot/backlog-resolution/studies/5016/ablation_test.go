package sidecar

import (
	"bufio"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func (s *sidecar) batchNoCopy(n *node, ops []operation) *node {
	if len(ops) == 0 {
		return n
	}
	if n == nil {
		for i, o := range ops {
			if o.remove {
				live := append([]operation(nil), ops[:i]...)
				for _, o := range ops[i+1:] {
					if !o.remove {
						live = append(live, o)
					}
				}
				return s.build(live)
			}
		}
		return s.build(ops)
	}
	filtered := ops
	shared := n.prefix
	// Existing slice stays immutable; allocate only on actual outside-prefix deletion.
	copied := false
	for i, o := range ops {
		keep := !o.remove || strings.HasPrefix(o.path, n.prefix)
		if !keep && !copied {
			filtered = append([]operation(nil), ops[:i]...)
			copied = true
		}
		if keep && copied {
			filtered = append(filtered, o)
		}
		if keep && !o.remove && !strings.HasPrefix(o.path, shared) {
			shared = common(shared, o.path)
		}
	}
	if len(filtered) == 0 {
		return n
	}
	var kids [16]*node
	if len(shared) < len(n.prefix) {
		at := len(shared)
		groups := groupOps(filtered, at)
		edge := nibble(n.prefix[at])
		kids[edge] = s.batchNoCopy(n, groups[edge])
		groups[edge] = nil
		for i, g := range groups {
			if len(g) > 0 {
				kids[i] = s.batchNoCopy(nil, g)
			}
		}
	} else if n.key != "" {
		if len(filtered) != 1 || filtered[0].key != n.key {
			panic("leaf group")
		}
		o := filtered[0]
		if o.remove {
			return nil
		}
		if n.value == o.value {
			return n
		}
		return s.leaf(o)
	} else {
		shared = n.prefix
		groups := groupOps(filtered, len(shared))
		for _, c := range n.kids {
			kids[c.edge] = c.node
		}
		changed := false
		for i, g := range groups {
			if len(g) > 0 {
				old := kids[i]
				kids[i] = s.batchNoCopy(old, g)
				changed = changed || kids[i] != old
			}
		}
		if !changed {
			return n
		}
	}
	return s.branch(shared, kids)
}
func (s *sidecar) applyNoCopy(ops []operation) error {
	ops = slices.Clone(ops)
	slices.SortFunc(ops, func(a, b operation) int { return strings.Compare(a.key, b.key) })
	for i, o := range ops {
		if len(o.key) < 2 || o.key[len(o.key)-1] != 0 || strings.ContainsRune(o.key[:len(o.key)-1], 0) || len(o.key) > 32767 || i > 0 && ops[i-1].key == o.key {
			return fmt.Errorf("noncanonical or duplicate key")
		}
	}
	s.encoded = 0
	s.encodedBytes = 0
	s.root = s.batchNoCopy(s.root, ops)
	return nil
}
func TestActualGoSidecarAblation5016(t *testing.T) {
	labels := []string{"base", "scatter32", "dense32", "mixed512", "revert"}
	batch := map[string][]operation{}
	for _, label := range labels {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_SIDECAR_INPUT"), label+".jsonl.gz"))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(gz)
		for sc.Scan() {
			var row struct {
				Key   string
				Value *string
			}
			if e = json.Unmarshal(sc.Bytes(), &row); e != nil {
				t.Fatal(e)
			}
			k, e := hex.DecodeString(row.Key)
			if e != nil {
				t.Fatal(e)
			}
			var v digest
			if row.Value != nil {
				v = mustDigest(t, *row.Value)
			}
			batch[label] = append(batch[label], makeOp(string(k), v, row.Value == nil))
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		gz.Close()
		f.Close()
	}
	for rep := 0; rep < 7; rep++ {
		stock, fast := newSidecar(), newSidecar()
		state := map[string]digest{}
		for _, label := range labels {
			ops := slices.Clone(batch[label])
			r := rand.New(rand.NewSource(int64(rep*7919 + 3)))
			r.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })
			for _, x := range ops {
				if x.remove {
					delete(state, x.key)
				} else {
					state[x.key] = x.value
				}
			}
			fullOps := make([]operation, 0, len(state))
			for k, v := range state {
				fullOps = append(fullOps, makeOp(k, v, false))
			}
			slices.SortFunc(fullOps, func(a, b operation) int { return strings.Compare(a.key, b.key) })
			full := newSidecar()
			order := []int{0, 1, 2}
			if rep%2 == 1 {
				order = []int{2, 1, 0}
			}
			for _, arm := range order {
				x := stock
				work := ops
				fn := stock.apply
				name := "stock"
				if arm == 1 {
					x = fast
					fn = fast.applyNoCopy
					name = "no-copy"
				} else if arm == 2 {
					x = full
					work = fullOps
					fn = full.apply
					name = "full"
				}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				if e := fn(work); e != nil {
					t.Fatal(e)
				}
				rc, e := x.commit()
				if e != nil || rc.discarded != 0 {
					t.Fatal(rc, e)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				t.Logf("rep=%d label=%s arm=%s ops=%d nodes=%d bytes=%d alloc=%d elapsed_ns=%d", rep, label, name, len(work), rc.nodes, rc.bytes, after.TotalAlloc-before.TotalAlloc, elapsed.Nanoseconds())
			}
			if stock.root.hash != fast.root.hash || stock.root.hash != full.root.hash || len(stock.published) != len(fast.published) {
				t.Fatal("root mismatch")
			}
			for h, n := range stock.published {
				if f := fast.published[h]; f == nil || string(n.wire) != string(f.wire) {
					t.Fatal("retained mismatch")
				}
			}
			a, al, ab, e := stock.verify()
			if e != nil {
				t.Fatal(e)
			}
			b, bl, bb, e := fast.verify()
			if e != nil {
				t.Fatal(e)
			}
			c, cl, cb, e := full.verify()
			if e != nil {
				t.Fatal(e)
			}
			if len(a) != len(b) || len(a) != len(c) || ab != bb || ab != cb || len(al) != len(state) || len(bl) != len(state) || len(cl) != len(state) {
				t.Fatal("full proof")
			}
			for k, v := range state {
				if al[k] != v || bl[k] != v || cl[k] != v {
					t.Fatal("leaf")
				}
			}
		}
	}
}
