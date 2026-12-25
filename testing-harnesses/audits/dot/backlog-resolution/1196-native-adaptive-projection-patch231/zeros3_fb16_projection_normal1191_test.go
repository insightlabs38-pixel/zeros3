package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type fb16ProjectionWire struct {
	bytes, calls int64
}

func fb16ProjectionPeer(t *projectionTree, scope projectionScope, fault func(byte, []byte, []byte) []byte) (projectionPeer, *fb16ProjectionWire) {
	usage := &fb16ProjectionWire{}
	entry := &projectionCacheEntry{tree: t, token: [16]byte{1, 2, 3}, mirror: true, bucketExists: true}
	return projectionPeer{boundary: t.boundary, exchange: func(op byte, token [16]byte, data []byte) ([]byte, error) {
		if op != projectionRootRequest && token != entry.token {
			return nil, errProjectionStale
		}
		raw, err := projectionQuery(entry, op, data)
		if fault != nil && err == nil {
			raw = fault(op, data, raw)
		}
		request := projectionRequestBody(scope, op, token, data)
		usage.calls++
		usage.bytes += int64(len(request) + len(raw) + 32)
		return raw, err
	}}, usage
}

func fb16ProjectionMap(t *testing.T, values map[string][32]byte) *projectionTree {
	t.Helper()
	rows := make([]projectionRow, 0, len(values))
	for key, id := range values {
		rows = append(rows, newProjectionRow([32]byte{}, key, id))
	}
	tree, err := newProjectionTree([32]byte{}, rows)
	mustOK(t, err)
	return tree
}

func fb16ExactDiff(a, b map[string][32]byte) map[string]byte {
	out := map[string]byte{}
	for k, v := range a {
		if other, ok := b[k]; !ok {
			out[k] = 3
		} else if other != v {
			out[k] = 2
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out[k] = 1
		}
	}
	return out
}

func fb16CheckProjectionPlan(t *testing.T, p projectionPlan, want map[string]byte) {
	t.Helper()
	got := make(map[string]byte, len(p.edits))
	for i, edit := range p.edits {
		if _, found := got[edit.key]; found {
			t.Fatalf("duplicate planned edit %q", edit.key)
		}
		got[edit.key] = p.status[i]
	}
	if !maps.Equal(want, got) {
		t.Fatalf("projection diff got %d edits, exact comparison got %d", len(got), len(want))
	}
}

func TestFB16ProjectionRandomized(t *testing.T) {
	scopeA, scopeB := projectionScope{bucket: "source", prefix: "one"}, projectionScope{bucket: "dest", prefix: "another"}
	for seed := uint64(1); seed <= 36; seed++ {
		rng := rand.New(rand.NewPCG(seed, 1111))
		a, b := map[string][32]byte{}, map[string][32]byte{}
		for i := range 320 {
			if rng.IntN(7) != 0 {
				a[fmt.Sprintf("entry/%04d", i)] = sha256.Sum256(fmt.Appendf(nil, "value-%d", i))
			}
		}
		a["000-first"] = sha256.Sum256([]byte("unchanged contents"))
		a["zzz-last"] = sha256.Sum256([]byte("old last value"))
		maps.Copy(b, a)
		b["000-first"] = sha256.Sum256([]byte("metadata-only equality revision"))
		delete(b, "zzz-last")
		b["zzzz-new-last"] = sha256.Sum256([]byte("new last value"))
		for i := 0; i < 20+int(seed); i++ {
			key := fmt.Sprintf("entry/%04d", rng.IntN(380))
			if rng.IntN(4) == 0 {
				delete(b, key)
			} else {
				b[key] = sha256.Sum256(fmt.Appendf(nil, "new-%d-%d", seed, i))
			}
		}
		ta, tb := fb16ProjectionMap(t, a), fb16ProjectionMap(t, b)
		pa, _ := fb16ProjectionPeer(ta, scopeA, nil)
		pb, _ := fb16ProjectionPeer(tb, scopeB, nil)
		before := ta.root()
		plan, err := projectionCompare(&pa, &pb, true)
		mustOK(t, err)
		fb16CheckProjectionPlan(t, plan, fb16ExactDiff(a, b))
		if ta.root() != before || len(plan.guards) == 0 {
			t.Fatal("dry proof changed the tree or omitted removal guards")
		}
		leaves, _, count, err := ta.affected(plan.edits)
		mustOK(t, err)
		ta.fold(leaves, true)
		if ta.root() != tb.root() || count != len(b) {
			t.Fatal("incremental root and independently built root differ")
		}
	}
}

func TestFB16ProjectionWireScale(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("ZEROS3_FB16_SCALE"))
	if n == 0 {
		t.Skip("set ZEROS3_FB16_SCALE=1000000")
	}
	if n != 1_000_000 {
		t.Fatal("scale fixture expects one million rows")
	}
	start := time.Now()
	rows := make([]projectionRow, n)
	for i := range rows {
		key := fmt.Sprintf("obj/%07d.data", i)
		rows[i] = newProjectionRow([32]byte{}, key, sha256.Sum256([]byte(key)))
	}
	a, err := newProjectionTree([32]byte{}, rows)
	mustOK(t, err)
	b, err := newProjectionTree([32]byte{}, rows)
	mustOK(t, err)
	t.Logf("rows=%d setup=%s", n, time.Since(start))
	for _, change := range []int{0, 1, 1000, 100000} {
		t.Run(strconv.Itoa(change), func(t *testing.T) {
			var edits, undo []projectionEdit
			want := map[string]byte{}
			for i := range change {
				row := rows[(i*104729+31419)%n]
				edit := projectionEdit{key: row.key, sum: sha256.Sum256(row.sum[:])}
				edits, undo = append(edits, edit), append(undo, projectionEdit{key: row.key, sum: row.sum})
				want[row.key] = 2
			}
			less := func(a, b projectionEdit) int { return strings.Compare(a.key, b.key) }
			slices.SortFunc(edits, less)
			slices.SortFunc(undo, less)
			leaves, _, _, err := b.affected(edits)
			mustOK(t, err)
			b.fold(leaves, true)
			de, dWire := fb16ProjectionPeer(a, projectionScope{bucket: "to", prefix: "root"}, nil)
			src, sWire := fb16ProjectionPeer(b, projectionScope{bucket: "from", prefix: "prefix"}, nil)
			start := time.Now()
			plan, err := projectionCompare(&de, &src, false)
			mustOK(t, err)
			fb16CheckProjectionPlan(t, plan, want)
			wire := dWire.bytes + sWire.bytes
			t.Logf("differences=%d application_bytes=%d bytes_per_change=%.3f rounds=%d peer_requests=%d strict=%t elapsed=%s",
				change, wire, float64(wire)/float64(max(1, change)), plan.rounds, dWire.calls+sWire.calls, plan.strict, time.Since(start))
			switch {
			case change == 0 && plan.rounds != 1:
				t.Fatal("equal roots required traversal")
			case change > 0 && change <= 1000 && wire > 2048*int64(change):
				t.Fatalf("sparse wire gate missed: %d", wire)
			case change >= 100000 && wire > 250*int64(change):
				t.Fatalf("dense wire gate missed: %d", wire)
			}
			if plan.rounds > namespaceProjectionDepth+4 {
				t.Fatalf("overshot fixed tree descent: %d rounds", plan.rounds)
			}
			leaves, _, _, err = b.affected(undo)
			mustOK(t, err)
			b.fold(leaves, true)
			if b.root() != a.root() {
				t.Fatal("restored rows produced a different root")
			}
		})
	}
}
