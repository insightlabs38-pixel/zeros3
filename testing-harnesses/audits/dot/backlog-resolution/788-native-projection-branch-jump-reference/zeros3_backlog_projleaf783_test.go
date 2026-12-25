package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"
)

func leafSymbol783(leaf int, digest [32]byte) symbol779 {
	// Complete leaf index and 240-bit hint. It is a candidate identity only;
	// native full root proof remains mandatory after fetching rows.
	var id [32]byte
	binary.BigEndian.PutUint16(id[:2], uint16(leaf))
	copy(id[2:], digest[:30])
	return symbol779{id, checksum779(id)}
}

var caps783 = []int{24, 96, 768, 6144}

func leafSketch783(t *projectionTree, seed uint64) [][]cell779 {
	out := make([][]cell779, len(caps783))
	for j, n := range caps783 {
		out[j] = make([]cell779, n)
	}
	for i, d := range t.levels[namespaceProjectionDepth] {
		if d == ([32]byte{}) {
			continue
		}
		x := leafSymbol783(i, d)
		for _, tab := range out {
			add779(tab, x.id, x.check, 1, seed)
		}
	}
	return out
}
func updateSketch783(old [][]cell779, a, b *projectionTree, seed uint64) ([][]cell779, int) {
	out := make([][]cell779, len(old))
	for i, tab := range old {
		out[i] = slices.Clone(tab)
	}
	changed := 0
	for i, x := range a.levels[namespaceProjectionDepth] {
		y := b.levels[namespaceProjectionDepth][i]
		if x == y {
			continue
		}
		changed++
		if x != ([32]byte{}) {
			v := leafSymbol783(i, x)
			for _, tab := range out {
				add779(tab, v.id, v.check, -1, seed)
			}
		}
		if y != ([32]byte{}) {
			v := leafSymbol783(i, y)
			for _, tab := range out {
				add779(tab, v.id, v.check, 1, seed)
			}
		}
	}
	return out, changed
}
func leafPlan783(dest, source *projectionPeer, ids []int) (projectionPlan, error) {
	p := projectionPlan{rounds: 0}
	var absent, present []projectionPosition
	for start := 0; start < len(ids); start += namespaceProjectionBatch {
		batch := ids[start:min(len(ids), start+namespaceProjectionBatch)]
		request := projectionAppendIDs([]byte{4}, batch)
		left, right, e := projectionPair(dest, source, projectionHintsRequest, request, request)
		if e != nil {
			return p, e
		}
		l, r := binaryManifestReader{rest: left}, binaryManifestReader{rest: right}
		for _, id := range batch {
			a := l.take(l.count(namespaceProjectionRows) * 4)
			b := r.take(r.count(namespaceProjectionRows) * 4)
			if l.err != nil || r.err != nil {
				return p, errProjectionProof
			}
			absent = append(absent, projectionHintPositions(a, b, 4, id)...)
			present = append(present, projectionHintPositions(b, a, 4, id)...)
		}
		if projectionDone(&l) != nil || projectionDone(&r) != nil {
			return p, errProjectionProof
		}
		p.rounds++
	}
	left, right, e := projectionPair(dest, source, projectionRowsRequest, projectionAppendPositions(absent, 0), projectionAppendPositions(present, 1))
	if e != nil {
		return p, e
	}
	a, e := projectionReadRows(dest.boundary, left, absent, false)
	if e != nil {
		return p, e
	}
	b, e := projectionReadRows(source.boundary, right, present, true)
	if e != nil {
		return p, e
	}
	p.rounds++
	edits := map[string]projectionEdit{}
	for _, r := range a {
		edits[r.key] = projectionEdit{key: r.key, remove: true}
	}
	for _, r := range b {
		edits[r.key] = r
	}
	selected := make([]projectionEdit, 0, len(edits))
	for _, key := range slices.Sorted(maps.Keys(edits)) {
		selected = append(selected, edits[key])
	}
	status, e := dest.exchange(projectionVerifyRequest, dest.token, projectionAppendEdits(slices.Clone(source.root[:]), selected))
	p.rounds++
	if e != nil || len(status) != len(selected) {
		return p, errProjectionProof
	}
	for i, code := range status {
		if code == 0 {
			continue
		}
		if code > 3 || (code == 3) != selected[i].remove {
			return p, errProjectionProof
		}
		p.edits = append(p.edits, selected[i])
		p.status = append(p.status, code)
	}
	return p, nil
}
func TestBacklogProjLeaf783(t *testing.T) {
	boundary := sha256.Sum256([]byte("local-projection-leaf-reference"))
	genuine := toolchainRows779(t, boundary)
	for _, n := range []int{len(genuine), 100000} {
		var a []projectionRow
		for i := 0; i < n; i++ {
			r := genuine[i%len(genuine)]
			if n != len(genuine) {
				r = newProjectionRow(boundary, fmt.Sprintf("snapshot-%02d/%s", i/len(genuine), r.key), r.sum)
			}
			a = append(a, r)
		}
		for _, d := range []int{4, 32, 256, 2048} {
			t.Run(fmt.Sprintf("n%d/d%d", n, d), func(t *testing.T) {
				b := slices.Clone(a)
				for i := 0; i < d; i++ {
					at := i * n / d
					r := b[at]
					if i%2 == 0 {
						r = newProjectionRow(boundary, r.key+"/moved", r.sum)
					} else {
						r = newProjectionRow(boundary, r.key, a[(at+17)%n].sum)
					}
					b[at] = r
				}
				ta, e := newProjectionTree(boundary, a)
				if e != nil {
					t.Fatal(e)
				}
				tb, e := newProjectionTree(boundary, b)
				if e != nil {
					t.Fatal(e)
				}
				l, r := peer779(ta, 1), peer779(tb, 2)
				now := time.Now()
				stock, e := projectionCompare(&l.peer, &r.peer, false)
				if e != nil {
					t.Fatal(e)
				}
				stockTime := time.Since(now)
				stockWire := l.wire + r.wire
				for _, seed := range []uint64{1, 19, 73} {
					now = time.Now()
					cacheA := leafSketch783(ta, seed)
					cacheB := leafSketch783(tb, seed)
					buildTime := time.Since(now)
					now = time.Now()
					updated, changed := updateSketch783(cacheA, ta, tb, seed)
					updateTime := time.Since(now)
					for k := range cacheB {
						if !slices.Equal(cacheB[k], updated[k]) {
							t.Fatal("incremental sketch mismatch")
						}
					}
					// Verify that the reference obtains the same changed leaf set as exact native comparison.
					now = time.Now()
					var diff map[[32]byte]int32
					ok := false
					var sketchWire int64
					var rounds int
					var leafIDs []int
					for i, tab := range cacheA {
						right := slices.Clone(cacheB[i])
						subtract779(right, tab)
						sketchWire += int64(2*len(tab)*44 + 192)
						rounds++
						diff, ok = decode779(right, seed)
						if ok {
							break
						}
					}
					if !ok {
						t.Logf("leaf783 fallback n=%d d=%d seed=%d stock_wire=%d attempt_wire=%d", n, d, seed, stockWire, sketchWire)
						continue
					}
					set := map[int]bool{}
					for id, sign := range diff {
						k := int(binary.BigEndian.Uint16(id[:2]))
						actual := ta.levels[namespaceProjectionDepth][k]
						if sign > 0 {
							actual = tb.levels[namespaceProjectionDepth][k]
						}
						if actual == ([32]byte{}) || leafSymbol783(k, actual).id != id {
							t.Fatal("leaf identity")
						}
						set[k] = true
					}
					for i := range ta.levels[namespaceProjectionDepth] {
						if (ta.levels[namespaceProjectionDepth][i] != tb.levels[namespaceProjectionDepth][i]) != set[i] {
							t.Fatal("leaf diff")
						}
					}
					leafIDs = slices.Sorted(maps.Keys(set))
					ll, rr := peer779(ta, 1), peer779(tb, 2)
					if e = projectionOpenPair(&ll.peer, &rr.peer); e != nil {
						t.Fatal(e)
					}
					p, e := leafPlan783(&ll.peer, &rr.peer, leafIDs)
					if e != nil {
						t.Fatal("native exact proof", e)
					}
					if !slices.EqualFunc(p.edits, stock.edits, func(a, b projectionEdit) bool { return a.key == b.key && a.sum == b.sum && a.remove == b.remove }) || !bytes.Equal(p.status, stock.status) {
						t.Fatal("native edits mismatch")
					}
					resident := 0
					for _, tab := range cacheA {
						resident += len(tab) * 48
					}
					t.Logf("leaf783 n=%d d=%d seed=%d leaves=%d changed=%d stock_wire=%d stock_rounds=%d stock_time=%s cached_wire=%d cached_rounds=%d cached_compare=%s build_both=%s scan_update=%s table_resident_per_peer=%d", n, d, seed, len(leafIDs), changed, stockWire, stock.rounds, stockTime, sketchWire+ll.wire+rr.wire, rounds+p.rounds+1, time.Since(now), buildTime, updateTime, resident)
				}
			})
		}
	}
}
