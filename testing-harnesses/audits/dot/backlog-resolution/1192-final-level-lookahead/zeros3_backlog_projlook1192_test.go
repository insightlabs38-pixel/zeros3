package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogProjectionLook1192(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1192_ROOT")
	files := []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex", "clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll", "ckshard700-native/base-qkv.safetensors", "ckshard700-native/instruct-qkv.safetensors"}
	var sums [][32]byte
	for _, p := range files {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(b)
		v, e := projectionIdentity(syncIdentity{sha: sum, known: true, size: int64(len(b)), contentType: "application/octet-stream"})
		if e != nil {
			t.Fatal(e)
		}
		sums = append(sums, v)
		t.Logf("input1192 %s %x", p, sum)
	}
	boundary := sha256.Sum256([]byte("owned-projection-lookahead1192"))
	for _, n := range []int{256, 4096, 65536, 131072} {
		rows := make([]projectionRow, n)
		for i := range rows {
			rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sums[i%len(sums)])
		}
		a, e := newProjectionTree(boundary, rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, changes := range []int{1, 16, 128, min(n, 1024)} {
			rng := rand.New(rand.NewPCG(uint64(n), uint64(changes)))
			edited := slices.Clone(rows)
			for i, k := range rng.Perm(n)[:changes] {
				key := rows[k].key
				if i%3 == 1 {
					key = fmt.Sprintf("new/%08d", k)
				}
				edited[k] = newProjectionRow(boundary, key, sums[(k+1)%len(sums)])
			}
			b, e := newProjectionTree(boundary, edited)
			if e != nil {
				t.Fatal(e)
			}
			for _, strict := range []bool{false, true} {
				var oracle projectionPlan
				for rot := 0; rot < 3; rot++ {
					for j := 0; j < 2; j++ {
						arm := (rot + j) % 2
						pa, ma := peer1190(t, a, 0, 1)
						pb, mb := peer1190(t, b, 0, 2)
						start := time.Now()
						cp := cpu1188()
						if e = projectionOpenPair(&pa, &pb); e != nil {
							t.Fatal(e)
						}
						var p projectionPlan
						if arm == 0 {
							p, e = projectionTraverse(&pa, &pb, false, strict)
						} else {
							p, e = projectionTraverse1192(&pa, &pb, false, strict)
						}
						elapsed, cpu := time.Since(start), cpu1188()-cp
						if e != nil {
							t.Fatal("exact native query/verify", e)
						}
						rounds := p.rounds
						p.rounds = 0
						if rot == 0 && j == 0 {
							oracle = p
						} else if !reflect.DeepEqual(oracle, p) {
							t.Fatal("exact plan differs")
						}
						if pa.root != a.root() || pb.root != b.root() {
							t.Fatal("exact roots changed")
						}
						ma.plus(*mb)
						total := ma.req + ma.raw + ma.mac
						t.Logf("projlook1192 rows=%d change=%d strict=%t rot=%d arm=%d rounds=%d edits=%d bytes=%d branch=%d calls=%v cpu_ns=%d wall_ns=%d", n, changes, strict, rot, arm, rounds, len(p.edits), total, ma.branchRaw, ma.calls, cpu, elapsed.Nanoseconds())
					}
				}
			}
		}
	}
}
func projectionTraverse1192(dest, source *projectionPeer, mirror, strict bool) (projectionPlan, error) {
	p := projectionPlan{rounds: 1, strict: strict}
	lw, bw := 4, 4
	if strict {
		lw, bw = 32, 32
	}
	ids := []int{0}
	for level := 0; level < namespaceProjectionDepth-1 && len(ids) > 0; level++ {
		request := projectionAppendIDs([]byte{byte(level), byte(bw)}, ids)
		left, right, err := projectionPair(dest, source, projectionBranchesRequest, request, request)
		if err != nil {
			return p, err
		}
		expected := len(ids) * namespaceProjectionWidth * bw
		if len(left) != expected || len(right) != expected {
			return p, errProjectionProof
		}
		var next []int
		at := 0
		for _, id := range ids {
			for child := range namespaceProjectionWidth {
				if !bytes.Equal(left[at:at+bw], right[at:at+bw]) {
					next = append(next, id*namespaceProjectionWidth+child)
				}
				at += bw
			}
		}
		ids = next
		p.rounds++
	}
	// Speculative last-level fanout: query actual authenticated row hints from
	// every descendant of each differing parent; never infer emptiness/equality.
	expanded := make([]int, 0, len(ids)*namespaceProjectionWidth)
	for _, id := range ids {
		for i := 0; i < namespaceProjectionWidth; i++ {
			expanded = append(expanded, id*namespaceProjectionWidth+i)
		}
	}
	ids = expanded
	var absent, present []projectionPosition
	leafBatch := namespaceProjectionBatch
	if strict {
		leafBatch = 1024
	}
	for start := 0; start < len(ids); start += leafBatch {
		batch := ids[start:min(len(ids), start+leafBatch)]
		request := projectionAppendIDs([]byte{byte(lw)}, batch)
		left, right, err := projectionPair(dest, source, projectionHintsRequest, request, request)
		if err != nil {
			return p, err
		}
		l := binaryManifestReader{rest: left}
		r := binaryManifestReader{rest: right}
		for _, id := range batch {
			a := l.take(l.count(namespaceProjectionRows) * lw)
			b := r.take(r.count(namespaceProjectionRows) * lw)
			if l.err != nil || r.err != nil {
				return p, errProjectionProof
			}
			absent = append(absent, projectionHintPositions(a, b, lw, id)...)
			present = append(present, projectionHintPositions(b, a, lw, id)...)
		}
		if projectionDone(&l) != nil || projectionDone(&r) != nil {
			return p, errProjectionProof
		}
		p.rounds++
	}
	var leftMode byte
	if mirror {
		leftMode = 2 // local root guard
	}
	left, right, err := projectionPair(dest, source, projectionRowsRequest,
		projectionAppendPositions(absent, leftMode), projectionAppendPositions(present, 1))
	if err != nil {
		return p, err
	}
	a, err := projectionReadRows(dest.boundary, left, absent, mirror)
	if err != nil {
		return p, err
	}
	b, err := projectionReadRows(source.boundary, right, present, true)
	if err != nil {
		return p, err
	}
	p.rounds++
	edits := make(map[string]projectionEdit, len(a)+len(b))
	old := make(map[string]projectionEdit, len(a))
	for _, row := range a {
		old[row.key] = row
		edits[row.key] = projectionEdit{key: row.key, remove: true}
	}
	for _, row := range b {
		edits[row.key] = row
	}
	selected := make([]projectionEdit, 0, len(edits))
	for _, key := range slices.Sorted(maps.Keys(edits)) {
		selected = append(selected, edits[key])
	}
	result, err := dest.exchange(projectionVerifyRequest, dest.token, projectionAppendEdits(slices.Clone(source.root[:]), selected))
	p.rounds++
	if err != nil {
		return p, err
	}
	if len(result) != len(selected) {
		return p, errProjectionProof
	}
	for i, code := range result {
		edit := selected[i]
		if code == 0 {
			continue
		}
		if code > 3 || (code == 3) != edit.remove {
			return p, errProjectionProof
		}
		p.edits, p.status = append(p.edits, edit), append(p.status, code)
		if mirror && edit.remove {
			p.guards = append(p.guards, old[edit.key])
		}
	}
	return p, nil
}
