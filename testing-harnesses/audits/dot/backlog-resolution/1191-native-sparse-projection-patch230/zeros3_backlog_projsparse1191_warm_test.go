package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProjectionSparse1191Warm(t *testing.T) {
	boundary := sha256.Sum256([]byte("owned-warm-projection1191"))
	for _, n := range []int{256, 4096, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := make([]projectionRow, n)
			for i := range rows {
				rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sha256.Sum256([]byte(fmt.Sprint(i%13))))
			}
			for rot := 0; rot < 5; rot++ {
				a, e := newProjectionTreeDense1191(boundary, rows)
				if e != nil {
					t.Fatal(e)
				}
				b, e := newProjectionTree(boundary, rows)
				if e != nil {
					t.Fatal(e)
				}
				trees := []*projectionTree{a, b}
				var totalCPU, totalWall, totalAlloc, branchCPU [2]int64
				for iteration := 0; iteration < 64; iteration++ {
					edits := make([]projectionEdit, 16)
					offset := (iteration * 16) % n
					for k := range edits {
						edits[k] = projectionEdit{key: rows[offset+k].key, sum: sha256.Sum256(fmt.Appendf(nil, "edit-%d-%d-%d", rot, iteration, k))}
					}
					for j := 0; j < 2; j++ {
						arm := (j + rot + iteration) % 2
						tr := trees[arm]
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						cp, st := cpu1191(), time.Now()
						leaves, _, count, e := tr.affected(edits)
						if e != nil || count != n {
							t.Fatal(e, count)
						}
						if arm == 0 {
							tr.foldStock1191(leaves, true)
						} else {
							tr.fold(leaves, true)
						}
						totalCPU[arm] += cpu1191() - cp
						totalWall[arm] += time.Since(st).Nanoseconds()
						runtime.ReadMemStats(&m1)
						totalAlloc[arm] += int64(m1.TotalAlloc - m0.TotalAlloc)
					}
					if a.root() != b.root() {
						t.Fatal("exact committed update")
					}
					ids := []int{0, 1, 2, 3, 16, 32, 64, 128, 256, 512, 1024, 2048, 4095}
					for _, w := range []int{4, 32} {
						req := projectionAppendIDs([]byte{namespaceProjectionDepth - 1, byte(w)}, ids)
						var bodies [2][]byte
						for j := 0; j < 2; j++ {
							arm := (j + rot + iteration) % 2
							entry := &projectionCacheEntry{tree: trees[arm]}
							cp := cpu1191()
							if arm == 0 {
								bodies[arm], e = projectionQueryStock1191(entry, projectionBranchesRequest, req)
							} else {
								bodies[arm], e = projectionQuery(entry, projectionBranchesRequest, req)
							}
							branchCPU[arm] += cpu1191() - cp
							if e != nil {
								t.Fatal(e)
							}
						}
						if !bytes.Equal(bodies[0], bodies[1]) {
							t.Fatal("exact warm branch bytes")
						}
					}
				}
				exactProjection1191(t, b, a)
				for arm := 0; arm < 2; arm++ {
					t.Logf("warm1191 rows=%d rot=%d arm=%d cpu_ns=%d wall_ns=%d alloc=%d branch_cpu_ns=%d sparse=%t", n, rot, arm, totalCPU[arm], totalWall[arm], totalAlloc[arm], branchCPU[arm], trees[arm].leafGroups != nil)
				}
			}
		})
	}
}

func projectionQueryStock1191(e *projectionCacheEntry, op byte, data []byte) ([]byte, error) {
	t := e.tree
	r := binaryManifestReader{rest: data}
	var out []byte
	switch op {
	case projectionRootRequest:
		root := t.root()
		out = append(out, e.token[:]...)
		out = append(out, root[:]...)
		out = append(out, byte(btoi(e.mirror)), byte(btoi(e.bucketExists)))
	case projectionBranchesRequest:
		level := r.count(namespaceProjectionDepth - 1)
		width := r.count(32)
		if width != 4 && width != 32 {
			return nil, errProjectionProof
		}
		ids := projectionIDs(&r, len(t.levels[level]))
		out = make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
		for _, id := range ids {
			children := t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]
			for _, child := range children {
				out = append(out, child[:width]...)
			}
		}
	case projectionHintsRequest:
		width := r.count(32)
		if width != 4 && width != 32 {
			return nil, errProjectionProof
		}
		ids := projectionIDs(&r, namespaceProjectionBatch)
		for _, id := range ids {
			entries := t.leaves[id]
			out = binary.AppendUvarint(out, uint64(len(entries)))
			for _, row := range entries {
				if width == 4 {
					out = binary.BigEndian.AppendUint32(out, row.hint)
				} else {
					full := projectionEntryDigest(t.boundary, row.key, row.sum)
					out = append(out, full[:]...)
				}
			}
			if len(out) > namespaceProjectionLimit {
				return nil, errProjectionUnavailable
			}
		}
	case projectionRowsRequest:
		mode := r.count(2)
		n := r.count(min(namespaceProjectionRows, len(r.rest)/2))
		last := projectionPosition{-1, -1}
		for range n {
			pos := projectionPosition{r.count(namespaceProjectionBatch - 1), r.count(namespaceProjectionRows - 1)}
			rows := t.leaves[pos.leaf]
			if r.err != nil || pos.row >= len(rows) || pos.leaf < last.leaf || pos.leaf == last.leaf && pos.row <= last.row {
				return nil, errProjectionProof
			}
			row := rows[pos.row]
			out = appendManifestString(out, row.key)
			if mode == 1 {
				out = append(out, row.sum[:]...)
			} else if mode == 2 {
				out = append(out, row.guard[:]...)
			}
			if len(out) > namespaceProjectionLimit {
				return nil, errProjectionUnavailable
			}
			last = pos
		}
	case projectionVerifyRequest:
		var want [32]byte
		copy(want[:], r.take(32))
		edits := projectionReadEdits(&r)
		if err := projectionDone(&r); err != nil {
			return nil, err
		}
		leaves, status, _, err := t.affected(edits)
		if err != nil {
			return nil, err
		}
		if t.foldStock1191(leaves, false) != want {
			return nil, errProjectionProof
		}
		out = status
	default:
		return nil, errProjectionProof
	}
	if err := projectionDone(&r); err != nil {
		return nil, err
	}
	return out, nil
}
