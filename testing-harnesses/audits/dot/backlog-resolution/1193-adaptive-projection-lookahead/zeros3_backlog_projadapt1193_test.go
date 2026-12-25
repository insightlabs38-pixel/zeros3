package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type measuredProjection1193 struct {
	http.ResponseWriter
	bytes *atomic.Int64
}

func (w measuredProjection1193) Write(b []byte) (int, error) {
	n, e := w.ResponseWriter.Write(b)
	w.bytes.Add(int64(n))
	return n, e
}
func TestBacklogProjectionAdapt1193(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1193_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e" {
		t.Fatal("source", e)
	}
	put := func(s *Store, key string, b []byte) {
		end := s.beginOp()
		defer end()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	for _, n := range []int{256, 2048} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var stores [2]*Store
			var cfg [2]syncClientConfig
			var delay, req, res, calls atomic.Int64
			for i := 0; i < 2; i++ {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				stores[i] = s
				defer s.Close()
				avail, total, e := statfsSpace(dir)
				if e != nil || avail < 2*spaceFloorAuto(total)+(40<<20) {
					t.Fatal("actual fixture headroom", avail, total, e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				for k := 0; k < n; k++ {
					src := k % 16
					if i == 1 && k%127 == 0 {
						src += 16
					}
					put(s, fmt.Sprintf("scope/entry-%06d", k), data[src*1024:(src+1)*1024])
				}
				creds := Credentials{AccessKeyID: fmt.Sprintf("LOCAL1193SIDE%d", i), SecretAccessKey: fmt.Sprintf("LocalOnlyProjection1193Secret%d", i)}
				srv := NewServer(s, creds, "us-east-1")
				srv.projections = &projectionCache{}
				ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == namespaceProjectionPath {
						time.Sleep(time.Duration(delay.Load()))
						calls.Add(1)
						if r.ContentLength > 0 {
							req.Add(r.ContentLength)
						}
						srv.ServeHTTP(measuredProjection1193{w, &res}, r)
						return
					}
					srv.ServeHTTP(w, r)
				}))
				defer ts.Close()
				cfg[i] = syncClientConfig{Endpoint: ts.URL, Bucket: "b", Creds: creds, Region: "us-east-1"}
			}
			scope := projectionScope{bucket: "b", prefix: "scope", boundary: sha256.Sum256([]byte("owned-signed-adaptive1193"))}
			run := func(arm int) (projectionPlan, error) {
				peers := []projectionPeer{{boundary: scope.boundary, exchange: projectionHTTP(context.Background(), cfg[0], scope)}, {boundary: scope.boundary, exchange: projectionHTTP(context.Background(), cfg[1], scope)}}
				if arm == 0 {
					return projectionCompare(&peers[0], &peers[1], false)
				}
				return projectionCompare1193(&peers[0], &peers[1], false)
			}
			oracle, e := run(0)
			if e != nil {
				t.Fatal("warm exact baseline", e)
			}
			if len(oracle.edits) != (n+126)/127 {
				t.Fatal("independent expected changed rows", len(oracle.edits))
			}
			for i, x := range oracle.edits {
				if oracle.status[i] != 2 || x.remove {
					t.Fatal("expected changed only")
				}
			}
			oracle.rounds = 0
			for _, ms := range []int64{0, 4, 16} {
				delay.Store(ms * int64(time.Millisecond))
				for rot := 0; rot < 3; rot++ {
					for j := 0; j < 2; j++ {
						arm := (rot + j) % 2
						r0, s0, c0 := req.Load(), res.Load(), calls.Load()
						start := time.Now()
						p, e := run(arm)
						elapsed := time.Since(start)
						if e != nil {
							t.Fatal(e)
						}
						rounds := p.rounds
						p.rounds = 0
						if !reflect.DeepEqual(p, oracle) {
							t.Fatal("actual signed plan differs")
						}
						t.Logf("adapt1193 rows=%d delay_ms=%d rot=%d arm=%d rounds=%d calls=%d req=%d resp=%d wall_ns=%d", n, ms, rot, arm, rounds, calls.Load()-c0, req.Load()-r0, res.Load()-s0, elapsed.Nanoseconds())
					}
				}
			}
			for _, s := range stores {
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("deep", e, v.Issues)
				}
			}
		})
	}
}
func projectionCompare1193(dest, source *projectionPeer, mirror bool) (projectionPlan, error) {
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
	p, err := projectionTraverse1193(dest, source, mirror, false)
	if errors.Is(err, errProjectionProof) {
		return projectionTraverse1193(dest, source, mirror, true)
	}
	return p, err
}

func projectionTraverse1193(dest, source *projectionPeer, mirror, strict bool) (projectionPlan, error) {
	p := projectionPlan{rounds: 1, strict: strict}
	lw, bw := 4, 4
	if strict {
		lw, bw = 32, 32
	}
	ids := []int{0}
	var smallRound time.Duration
	for level := 0; level < namespaceProjectionDepth && len(ids) > 0; level++ {
		request := projectionAppendIDs([]byte{byte(level), byte(bw)}, ids)
		roundStart := time.Now()
		left, right, err := projectionPair(dest, source, projectionBranchesRequest, request, request)
		if level == 0 {
			smallRound = time.Since(roundStart)
		}
		if err != nil {
			return p, err
		}
		expected := len(ids) * namespaceProjectionWidth * bw
		if len(left) != expected || len(right) != expected {
			return p, errProjectionProof
		}
		var next []int
		var zero [32]byte
		nonzero := 0
		at := 0
		for _, id := range ids {
			for child := range namespaceProjectionWidth {
				if !bytes.Equal(left[at:at+bw], zero[:bw]) {
					nonzero++
				}
				if !bytes.Equal(right[at:at+bw], zero[:bw]) {
					nonzero++
				}
				if !bytes.Equal(left[at:at+bw], right[at:at+bw]) {
					next = append(next, id*namespaceProjectionWidth+child)
				}
				at += bw
			}
		}
		ids = next
		p.rounds++
		// A performance-only occupancy estimate from short hints; never infer
		// equality or emptiness. Query every expanded leaf from both peers.
		if !strict && level == namespaceProjectionDepth-2 && smallRound >= 5*time.Millisecond &&
			ids != nil && len(ids)*namespaceProjectionWidth <= 4096 &&
			4*nonzero*bw <= 3*(len(left)+len(right)) {
			expanded := make([]int, 0, len(ids)*namespaceProjectionWidth)
			for _, id := range ids {
				for i := 0; i < namespaceProjectionWidth; i++ {
					expanded = append(expanded, id*namespaceProjectionWidth+i)
				}
			}
			ids = expanded
			break
		}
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
