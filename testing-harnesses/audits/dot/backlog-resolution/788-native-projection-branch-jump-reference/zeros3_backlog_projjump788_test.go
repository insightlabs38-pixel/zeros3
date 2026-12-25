package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
	"time"
)

func jump788(dest, source *projectionPeer, start int) (projectionPlan, error) {
	var p projectionPlan
	if e := projectionOpenPair(dest, source); e != nil {
		return p, e
	}
	if dest.root == source.root {
		return projectionPlan{rounds: 1}, nil
	}
	ids := make([]int, 1<<(4*start))
	for i := range ids {
		ids[i] = i
	}
	for level := start; level < namespaceProjectionDepth && len(ids) > 0; level++ {
		request := projectionAppendIDs([]byte{byte(level), 4}, ids)
		left, right, e := projectionPair(dest, source, projectionBranchesRequest, request, request)
		if e != nil {
			return p, e
		}
		expected := len(ids) * namespaceProjectionWidth * 4
		if len(left) != expected || len(right) != expected {
			return p, errProjectionProof
		}
		next := []int{}
		at := 0
		for _, id := range ids {
			for child := 0; child < namespaceProjectionWidth; child++ {
				if !bytes.Equal(left[at:at+4], right[at:at+4]) {
					next = append(next, id*namespaceProjectionWidth+child)
				}
				at += 4
			}
		}
		ids = next
		p.rounds++
	}
	// Native exact verification; an omitted/truncated hint must fail and use strict native traversal.
	q, e := leafPlan783(dest, source, ids)
	q.rounds += p.rounds + 1
	if e == errProjectionProof {
		return projectionTraverse(dest, source, false, true)
	}
	return q, e
}
func TestBacklogProjJump788(t *testing.T) {
	boundary := sha256.Sum256([]byte("local-projection-jump-reference"))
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
		for _, d := range []int{0, 4, 32, 256, 2048} {
			t.Run(fmt.Sprintf("n%d/d%d", n, d), func(t *testing.T) {
				b := slices.Clone(a)
				for i := 0; i < d; i++ {
					at := i * n / max(1, d)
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
				wall := time.Since(now)
				stockWire := l.wire + r.wire
				t.Logf("jump788 n=%d d=%d mode=stock rounds=%d bytes=%d wall=%s", n, d, stock.rounds, stockWire, wall)
				for _, start := range []int{1, 2, 3} {
					ll, rr := peer779(ta, 1), peer779(tb, 2)
					now := time.Now()
					q, e := jump788(&ll.peer, &rr.peer, start)
					elapsed := time.Since(now)
					if e != nil || !slices.EqualFunc(q.edits, stock.edits, func(a, b projectionEdit) bool { return a.key == b.key && a.sum == b.sum && a.remove == b.remove }) || !bytes.Equal(q.status, stock.status) {
						t.Fatal("native exact", e)
					}
					wire := ll.wire + rr.wire
					t.Logf("jump788 n=%d d=%d mode=%d rounds=%d bytes=%d wall=%s", n, d, start, q.rounds, wire, elapsed)
				}
				if d > 0 {
					ll, rr := peer779(ta, 1), peer779(tb, 2)
					if e = projectionOpenPair(&ll.peer, &rr.peer); e != nil {
						t.Fatal(e)
					}
					if _, e = leafPlan783(&ll.peer, &rr.peer, nil); e == nil {
						t.Fatal("omitted differing leaves unexpectedly prove")
					}
				}
			})
		}
	}
}
