package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLR33NativeSnapshots(t *testing.T) {
	g1CDCSpecific(t, "hook")
	const n = 518
	for _, route := range []struct {
		name, fixture string
		newest        bool
	}{{"oldest", "lua.tar", false}, {"newest", "nginx.tar", true}} {
		t.Run(route.name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(os.Getenv("LR33_FIXTURES"), route.fixture))
			mustOK(t, err)
			raw = raw[57903 : 57903+141000]
			l := newAuthLab(t)
			for i := range n {
				j := i
				if route.newest {
					j = n - 1 - i
				}
				size := 105000
				if j >= n-4 {
					size = 132000 + (j%2)*2711
				}
				v := bytes.Clone(raw[:size])
				for p := 3088 + j%17; p < len(v); p += 9973 {
					binary.LittleEndian.PutUint16(v[p:], uint16(j+1011))
				}
				l.put("series/version", v)
				if i < n-1 {
					ens, err := l.s.captureSnapshotEntries("b", "series")
					mustOK(t, err)
					if len(ens) != 1 {
						t.Fatalf("unexpected snapshot count %d", len(ens))
					}
					mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ens}))
				}
			}
			l.offline(func() {})
			sr, err := l.s.refreshAuthSimilarityStage()
			mustOK(t, err)
			mustOK(t, l.s.publishAuthSimilarityStage(filepath.Base(sr.Directory)))
			for _, withIndex := range []bool{false, true} {
				for _, k := range []int{2, 8} {
					pol := AuthPolicy{AllowDelta: true, MinObject: 120000, NoReadCost: true, Order: route.name, Strategy: "forced", Candidates: k, MinSaving: .01, PriceCurrentStorage: true}
					if withIndex {
						q, err := l.s.openCurrentAuthSimilarityQuery()
						mustOK(t, err)
						pol.similarity = q
					}
					r, e := l.s.AuthorityMigrateContext(context.Background(), pol)
					if withIndex {
						pol.similarity.close()
					}
					mustOK(t, e)
					if len(r.Plans) != n {
						t.Fatalf("history inventory lost versions: got %d want %d", len(r.Plans), n)
					}
					if r.Plans[n-5].Size >= pol.MinObject || r.Plans[n-4].Size < pol.MinObject {
						t.Fatal("fixture order did not enter long-history path")
					}
					m := 0
					for _, p := range r.Plans {
						if p.Form == "delta?" {
							m++
						}
					}
					if m == 0 || withIndex && r.SimilarityMatches == 0 {
						t.Fatalf("fixture failed to exercise real delta/index: admitted=%d indexed=%d", m, r.SimilarityMatches)
					}
					data, err := json.Marshal(r.Plans)
					mustOK(t, err)
					t.Logf("LR33NATIVE route=%s index=%t k=%d plans=%d deltas=%d discoveries=%d queries=%d hash=%x", route.name, withIndex, k, len(r.Plans), m, r.SimilarityMatches, r.SimilarityQueries, sha256.Sum256(data))
				}
			}
		})
	}
}

func TestLR33IndexedTieAndFailure(t *testing.T) {
	// The real index supplies both an old same-key position and a competing
	// different-key source. The exact history bonus, not feature scan order,
	// separates them; index failure must still preserve the newest history tie.
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	b := genRandomBytes(331, 200000)
	b2 := bytes.Clone(b)
	b3 := bytes.Clone(b)
	b2[83451] ^= 1
	b3[134441] ^= 1
	for _, x := range []struct {
		key string
		v   []byte
	}{{"history", b}, {"other", b2}, {"target", b3}} {
		mustPutObject(t, s, "b", x.key, x.v, "", nil)
	}
	sr, err := s.refreshAuthSimilarityStage()
	mustOK(t, err)
	mustOK(t, s.publishAuthSimilarityStage(filepath.Base(sr.Directory)))
	q, err := s.openCurrentAuthSimilarityQuery()
	mustOK(t, err)
	defer q.close()
	m := lr33Case(512, 2, 0, 0)
	target := len(m.order) - 1
	m.pol.similarity = q
	m.indexedBases = make(map[[32]byte]int)
	for _, x := range []struct {
		j    int
		body []byte
	}{{0, b}, {1, b2}, {target, b3}} {
		o := m.order[x.j]
		o.sha = sha256.Sum256(x.body)
		o.man.TotalLength = int64(len(x.body))
		if x.j != target {
			m.indexedBases[o.sha] = x.j
		}
	}
	feats := authFeatures(b3, 16)
	extra, err := m.indexedCandidates(target, feats, false)
	mustOK(t, err)
	if extra[0] == 0 || extra[1] == 0 {
		t.Fatalf("incomplete real posting fixture %v", extra)
	}
	for _, w := range []bool{false, true} {
		for _, k := range []int{1, 2, 8} {
			m.pol.Candidates = k
			got, want := m.candidates(target, feats, w), lr33Oracle(m, feats, extra, w)
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("native indexed order got=%v want=%v extra=%v", got, want, extra)
			}
		}
	}
	mustOK(t, q.catalog.Close())
	got, want := m.candidates(target, feats, false), lr33Oracle(m, feats, nil, false)
	if !q.failed || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("failure changed fallback got=%v want=%v failed=%t", got, want, q.failed)
	}
	t.Logf("LR33INDEX matches=%v failure=%t fallback=%v", extra, q.failed, got)
}
