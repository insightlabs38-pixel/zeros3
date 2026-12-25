package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func stockCompare792(dest, source *projectionPeer, mirror bool) (projectionPlan, error) {
	if err := projectionOpenPair(dest, source); err != nil {
		if err == errProjectionUnavailable {
			return projectionPlan{}, errProjectionUnsupported
		}
		return projectionPlan{}, err
	}
	if mirror && !dest.mirror {
		return projectionPlan{}, errors.New("destination has not enabled projection mirror removals")
	}
	if !source.bucketExists {
		return projectionPlan{}, errNoSuchBucket
	}
	if dest.root == source.root {
		return projectionPlan{rounds: 1}, nil
	}
	p, err := stockTraverse792(dest, source, mirror, false)
	if errors.Is(err, errProjectionProof) {
		return stockTraverse792(dest, source, mirror, true)
	}
	return p, err
}

func stockTraverse792(dest, source *projectionPeer, mirror, strict bool) (projectionPlan, error) {
	p := projectionPlan{rounds: 1, strict: strict}
	lw, bw := 4, 4
	if strict {
		lw, bw = 32, 32
	}
	ids := []int{0}
	for level := 0; level < namespaceProjectionDepth && len(ids) > 0; level++ {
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

func same792(t *testing.T, a, b projectionPlan) {
	t.Helper()
	if !slices.Equal(a.edits, b.edits) || !bytes.Equal(a.status, b.status) || !slices.Equal(a.guards, b.guards) {
		t.Fatal("native exact plan difference")
	}
}
func TestBacklogNativeProjJump792(t *testing.T) {
	boundary := sha256.Sum256([]byte("local-native-projection-jump"))
	genuine := toolchainRows779(t, boundary)
	for _, n := range []int{len(genuine), 100000} {
		if os.Getenv("ZEROS3_792_RACE_SMALL") == "1" && n == 100000 {
			continue
		}
		var a []projectionRow
		for i := 0; i < n; i++ {
			r := genuine[i%len(genuine)]
			if n != len(genuine) {
				r = newProjectionRow(boundary, fmt.Sprintf("snapshot-%02d/%s", i/len(genuine), r.key), r.sum)
			}
			a = append(a, r)
		}
		for _, d := range []int{0, 1, 4, 32, 256, 2048} {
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
				for _, mirror := range []bool{false, true} {
					l, r := peer779(ta, 1), peer779(tb, 2)
					stock, e := stockCompare792(&l.peer, &r.peer, mirror)
					if e != nil {
						t.Fatal(e)
					}
					ll, rr := peer779(ta, 1), peer779(tb, 2)
					candidate, e := projectionCompare(&ll.peer, &rr.peer, mirror)
					if e != nil {
						t.Fatal(e)
					}
					same792(t, stock, candidate)
					if d == 0 {
						if candidate.rounds != 1 || ll.wire+rr.wire != l.wire+r.wire {
							t.Fatal("equal root")
						}
					} else if candidate.rounds != stock.rounds-1 {
						t.Fatal("expected one fewer round", stock.rounds, candidate.rounds)
					}
					// Strict traversal itself must remain byte and plan identical.
					l2, r2 := peer779(ta, 1), peer779(tb, 2)
					if e = projectionOpenPair(&l2.peer, &r2.peer); e != nil {
						t.Fatal(e)
					}
					q, e := stockTraverse792(&l2.peer, &r2.peer, mirror, true)
					if e != nil {
						t.Fatal(e)
					}
					l3, r3 := peer779(ta, 1), peer779(tb, 2)
					if e = projectionOpenPair(&l3.peer, &r3.peer); e != nil {
						t.Fatal(e)
					}
					z, e := projectionTraverse(&l3.peer, &r3.peer, mirror, true)
					if e != nil {
						t.Fatal(e)
					}
					same792(t, q, z)
					if q.rounds != z.rounds || l2.wire+r2.wire != l3.wire+r3.wire {
						t.Fatal("strict changed")
					}
					t.Logf("local792 n=%d d=%d mirror=%t stock_rounds=%d native_rounds=%d stock_wire=%d native_wire=%d", n, d, mirror, stock.rounds, candidate.rounds, l.wire+r.wire, ll.wire+rr.wire)
				}
			})
		}
	}
}

type wire792 struct{ bytes, calls int64 }

func peerHTTP792(t *testing.T, sc syncClientConfig, scope projectionScope) (projectionPeer, *wire792) {
	t.Helper()
	w := new(wire792)
	ex := projectionHTTP(t.Context(), sc, scope)
	p := projectionPeer{boundary: scope.boundary, exchange: func(op byte, token [16]byte, data []byte) ([]byte, error) {
		b, e := ex(op, token, data)
		w.calls++
		w.bytes += int64(len(projectionRequestBody(scope, op, token, data)) + len(b) + 32)
		return b, e
	}}
	return p, w
}
func put792(t *testing.T, s *Store, key string, b []byte) {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogNativeProjSigned792(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	for _, x := range []*Store{s, d} {
		if e = x.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZEROS3_BACKLOG_792_GO")
	var actual [][]byte
	var keys []string
	e = filepath.WalkDir(filepath.Join(root, "src"), func(path string, entry fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if entry.IsDir() || !entry.Type().IsRegular() || len(actual) >= 256 {
			return nil
		}
		st, e := entry.Info()
		if e != nil {
			return e
		}
		if st.Size() < 128 || st.Size() > 16<<10 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		keys = append(keys, filepath.ToSlash(rel))
		actual = append(actual, b)
		return nil
	})
	if e != nil || len(actual) < 256 {
		t.Fatal(e, len(actual))
	}
	for i, b := range actual {
		put792(t, s, "source/"+keys[i], b)
		put792(t, d, "dest/"+keys[i], b)
	}
	put792(t, d, "outside/unchanged", actual[0])
	var delay atomic.Int64
	mk := func(store *Store, label string) (syncClientConfig, *httptest.Server) {
		c := Credentials{AccessKeyID: label + "-user", SecretAccessKey: label + "-local-fixture"}
		srv := NewServer(store, c, defaultRegion)
		srv.projections = &projectionCache{}
		srv.projectionMirror = true
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == namespaceProjectionPath {
				time.Sleep(time.Duration(delay.Load()))
			}
			srv.ServeHTTP(w, r)
		}))
		return syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: c, Region: defaultRegion}, h
	}
	sc, sh := mk(s, "source")
	defer sh.Close()
	dc, dh := mk(d, "dest")
	defer dh.Close()
	boundary := sha256.Sum256([]byte("signed-owned-local-projection"))
	a, b := projectionScope{bucket: "b", prefix: "dest", boundary: boundary}, projectionScope{bucket: "b", prefix: "source", boundary: boundary}
	prev := 0
	for _, n := range []int{0, 4, 32, 128} {
		for ; prev < n; prev++ {
			put792(t, s, "source/"+keys[prev], actual[(prev+17)%len(actual)])
		}
		// Warm projection caches at their actual current root before timing.
		delay.Store(0)
		l, _ := peerHTTP792(t, dc, a)
		r, _ := peerHTTP792(t, sc, b)
		if e = projectionOpenPair(&l, &r); e != nil {
			t.Fatal("warm signed root", e)
		}
		for _, rtt := range []time.Duration{2 * time.Millisecond, 20 * time.Millisecond} {
			delay.Store(int64(rtt))
			reps := 4
			if os.Getenv("ZEROS3_792_RACE_SMALL") == "1" {
				reps = 1
			}
			for rep := 0; rep < reps; rep++ {
				var baseline, candidate projectionPlan
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					ll, lw := peerHTTP792(t, dc, a)
					rr, rw := peerHTTP792(t, sc, b)
					now := time.Now()
					var q projectionPlan
					if mode == 0 {
						q, e = stockCompare792(&ll, &rr, true)
						baseline = q
					} else {
						q, e = projectionCompare(&ll, &rr, true)
						candidate = q
					}
					wall := time.Since(now)
					if e != nil {
						t.Fatal("signed exact", mode, e)
					}
					t.Logf("signed792 changed=%d rtt=%s mode=%d rep=%d edits=%d rounds=%d bytes=%d calls=%d wall=%s", n, rtt, mode, rep, len(q.edits), q.rounds, lw.bytes+rw.bytes, lw.calls+rw.calls, wall)
				}
				same792(t, baseline, candidate)
				if n == 0 && candidate.rounds != 1 {
					t.Fatal("equal root cost")
				}
			}
		}
	}
	if _, e = d.lookupObject("b", "outside/unchanged"); e != nil {
		t.Fatal("outside scope disappeared", e)
	}
}
