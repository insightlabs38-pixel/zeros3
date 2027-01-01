package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

func df247Batch(was, now map[string][]byte) *RecordBatch {
	b := &RecordBatch{}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		if v, ok := was[k]; !ok || !bytes.Equal(v, now[k]) {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: now[k]})
		}
	}
	for _, k := range slices.Sorted(maps.Keys(was)) {
		if _, ok := now[k]; !ok {
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
		}
	}
	return b
}

func df247Put(t *testing.T, s *Store, id string, was, now df236Model) *RecordsRoot {
	t.Helper()
	b := df247Batch(was, now)
	if len(b.Ops) == 0 {
		r, err := s.RecordsRootAt(id, 0)
		mustOK(t, err)
		return r
	}
	res, err := s.RecordsCommit(id, b)
	mustOK(t, err)
	return res.Root
}

// df247Merge3 is the independent oracle: a merge of plain maps, key by key.
func df247Merge3(base, ours, theirs df236Model) (out df236Model, conflicts []string) {
	out = df236Model{}
	keys := map[string]bool{}
	for _, m := range []df236Model{base, ours, theirs} {
		for k := range m {
			keys[k] = true
		}
	}
	same := func(a, b df236Model, k string) bool {
		x, xok := a[k]
		y, yok := b[k]
		return xok == yok && bytes.Equal(x, y)
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		use := ours
		if !same(ours, theirs, k) && !same(theirs, base, k) {
			if use = theirs; !same(ours, base, k) {
				conflicts, use = append(conflicts, k), ours
			}
		}
		if v, ok := use[k]; ok {
			out[k] = v
		}
	}
	return out, conflicts
}

func df247Edit(r *rand.Rand, m df236Model, n, seed int) df236Model {
	m = m.clone()
	for i := range n {
		k := df236Key(r, 400)
		if r.IntN(4) == 0 {
			delete(m, k)
		} else {
			m[k] = df236Value(r, seed*1000+i)
		}
	}
	return m
}

// Random forks are merged back and forth; every merge is the oracle's, whichever side is ours, and the base of the next one is the
// state that the last one took.
func TestDF247RecordsMergeModel(t *testing.T) {
	s := newTestStore(t)
	for seed := range 6 {
		r := rand.New(rand.NewPCG(uint64(seed), 247))
		a, err := s.RecordsCreate("")
		mustOK(t, err)
		ma := df247Edit(r, df236Model{}, 150, seed)
		df247Put(t, s, a.ID, df236Model{}, ma)
		b, err := s.RecordsFork(a.ID, 0, "")
		mustOK(t, err)
		mb, base := ma.clone(), ma.clone()
		for round := range 4 {
			na, nb := df247Edit(r, ma, r.IntN(25), seed*100+round*2), df247Edit(r, mb, r.IntN(25), seed*100+round*2+1)
			df247Put(t, s, a.ID, ma, na)
			tip := df247Put(t, s, b.ID, mb, nb)
			ma, mb = na, nb
			want, conflicts := df247Merge3(base, ma, mb)
			q := &RecordsMergeRequest{From: RecordsAt{ID: b.ID}, Plan: true}
			got, err := s.RecordsMerge(a.ID, q)
			mustOK(t, err)
			keys := []string{}
			for _, c := range got.Conflicts {
				keys = append(keys, c.Key)
				x, xok := base[c.Key]
				if (c.Base != nil) != xok || xok && c.Base.Size != int64(len(x)) {
					t.Fatalf("conflict %q: base %+v", c.Key, c.Base)
				}
			}
			if !slices.Equal(keys, conflicts) && len(keys)+len(conflicts) > 0 || got.ConflictCount != len(conflicts) {
				t.Fatalf("seed %d round %d: conflicts %q, want %q", seed, round, keys, conflicts)
			}
			q.Plan = false
			if len(conflicts) > 0 {
				before, _ := s.RecordsRootAt(a.ID, 0)
				if got, err = s.RecordsMerge(a.ID, q); err != nil || got.Status != "conflict" {
					t.Fatalf("%+v %v", got, err)
				}
				if after, _ := s.RecordsRootAt(a.ID, 0); after.commit != before.commit {
					t.Fatal("a merge with conflicts changed the head")
				}
				for i, k := range conflicts { // every way to decide one
					x := RecordsResolve{Key: k, Take: []string{"theirs", "ours", "delete", "value"}[i%4]}
					switch x.Take {
					case "theirs":
						if v, ok := mb[k]; ok {
							want[k] = v
						} else {
							delete(want, k)
						}
					case "delete":
						delete(want, k)
					case "value":
						x.Value = df236Value(r, i)
						want[k] = x.Value
					}
					q.Resolve = append(q.Resolve, x)
				}
			}
			// The same merge from the other side, on forks, has the same contents when nothing was resolved.
			fa, err := s.RecordsFork(a.ID, 0, "")
			mustOK(t, err)
			fb, err := s.RecordsFork(b.ID, 0, "")
			mustOK(t, err)
			if got, err = s.RecordsMerge(a.ID, q); err != nil || got.ConflictCount != 0 {
				t.Fatalf("seed %d round %d: %+v %v", seed, round, got, err)
			}
			df236Check(t, s, a.ID, 0, want)
			if got.Status == "unchanged" != (got.Base.Commitment == got.From.Commitment) {
				t.Fatalf("status %+v", got)
			}
			if len(conflicts) == 0 {
				back, err := s.RecordsMerge(fb.ID, &RecordsMergeRequest{From: RecordsAt{ID: fa.ID}})
				mustOK(t, err)
				if back.Root.Contents() != got.Root.Contents() {
					t.Fatal("a merge depends on which side is ours")
				}
			}
			again, err := s.RecordsMerge(a.ID, &RecordsMergeRequest{From: RecordsAt{ID: b.ID}})
			mustOK(t, err)
			if again.Status != "unchanged" || again.Root.commit != got.Root.commit {
				t.Fatalf("a second merge of the same state: %+v", again)
			}
			ma, base = want, mb
			_ = tip
			if round == 2 { // and the other way: b takes a, as a whole when it went no further
				x, err := s.RecordsMerge(b.ID, &RecordsMergeRequest{From: RecordsAt{ID: a.ID}})
				mustOK(t, err)
				if x.Status != "taken" && x.Root.Contents() != got.Root.Contents() {
					t.Fatalf("%+v", x)
				}
				mb, base = ma.clone(), ma.clone()
				df236Check(t, s, b.ID, 0, mb)
			}
		}
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("%+v", v.Issues)
	}
}

// What no base can be told for is refused, by name, and a named base decides it.
func TestDF247RecordsMergeBase(t *testing.T) {
	s, other := newTestStore(t), newTestStore(t)
	put := func(s *Store, id, k, v string) *RecordsRoot {
		t.Helper()
		r, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: k, Value: []byte(v)}}})
		mustOK(t, err)
		return r.Root
	}
	merge := func(id, from string, gen uint64, base *RecordsAt) (*RecordsMerged, error) {
		return s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: from, Generation: gen}, Base: base, Prefer: "ours"})
	}
	refused := func(err error, what string) {
		t.Helper()
		if !errors.Is(err, errRecordsBase) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	a, err := s.RecordsCreate("")
	mustOK(t, err)
	put(s, a.ID, "k", "0")
	stranger, err := s.RecordsCreate("")
	mustOK(t, err)
	_, err = merge(a.ID, stranger.ID, 0, nil)
	refused(err, "unrelated")

	// Another store's copy of the collection that went on by itself: the same ID, the same numbers, another line.
	var file bytes.Buffer
	_, err = s.RecordsExport(&file, a.ID, 0, 0)
	mustOK(t, err)
	_, err = other.RecordsImport(bytes.NewReader(file.Bytes()), false)
	mustOK(t, err)
	put(s, a.ID, "here", "1")
	put(other, a.ID, "there", "1")
	put(other, a.ID, "there2", "1")
	file.Reset()
	_, err = other.RecordsExport(&file, a.ID, 0, 0)
	mustOK(t, err)
	if _, err := s.RecordsImport(bytes.NewReader(file.Bytes()), false); err == nil {
		t.Fatal("a copy that went on elsewhere was taken as the collection's own next generations")
	}
	in, err := s.RecordsImport(bytes.NewReader(file.Bytes()), true)
	mustOK(t, err)
	copyID := in.ID
	_, err = merge(a.ID, copyID, 0, nil)
	refused(err, "a copy that went on elsewhere")
	m, err := merge(a.ID, copyID, 0, &RecordsAt{ID: a.ID, Generation: 2})
	mustOK(t, err)
	if m.Status != "merged" || m.Taken != 2 || m.Own != 1 || m.Root.Records != 4 {
		t.Fatalf("%+v", m)
	}

	// Crosswise: each side takes a state of the other before the other took it.
	b, err := s.RecordsFork(a.ID, 0, "")
	mustOK(t, err)
	a1, b1 := put(s, a.ID, "x", "a"), put(s, b.ID, "y", "b")
	_, err = merge(a.ID, b.ID, b1.Gen, nil)
	mustOK(t, err)
	_, err = merge(b.ID, a.ID, a1.Gen, nil)
	mustOK(t, err)
	_, err = merge(a.ID, b.ID, 0, nil)
	refused(err, "crosswise")
	_, err = merge(a.ID, b.ID, 0, &RecordsAt{ID: b.ID, Generation: b1.Gen})
	mustOK(t, err)

	// The base is gone; then a commitment that is another's.
	c, err := s.RecordsCreate("")
	mustOK(t, err)
	put(s, c.ID, "k", "1")
	d, err := s.RecordsFork(c.ID, 2, "")
	mustOK(t, err)
	put(s, c.ID, "k", "2")
	put(s, d.ID, "l", "3")
	_, err = s.RecordsRetain(c.ID, 1)
	mustOK(t, err)
	_, err = merge(c.ID, d.ID, 0, nil)
	refused(err, "base gone")
	_, err = merge(c.ID, d.ID, 0, &RecordsAt{ID: d.ID, Generation: 1, Commitment: fmt.Sprintf("%x", b1.commit)})
	refused(err, "base with another commitment")
	m, err = merge(c.ID, d.ID, 0, &RecordsAt{ID: d.ID, Generation: 1}) // the fork's first generation is the same state
	mustOK(t, err)
	if m.Status != "merged" || m.Taken != 1 || m.Own != 1 {
		t.Fatalf("%+v", m)
	}

	// Requests that say something else than they seem to.
	for i, q := range []RecordsMergeRequest{
		{From: RecordsAt{ID: "x"}}, {From: RecordsAt{ID: d.ID}, Prefer: "mine"}, {From: RecordsAt{ID: d.ID}, Version: 9},
		{From: RecordsAt{ID: d.ID}, Resolve: []RecordsResolve{{Key: "k", Take: "value"}}},
		{From: RecordsAt{ID: d.ID}, Resolve: []RecordsResolve{{Key: "k", Take: "ours"}, {Key: "k", Take: "ours"}}},
		{From: RecordsAt{ID: d.ID}, Resolve: []RecordsResolve{{Key: "no conflict", Take: "ours"}}},
	} {
		if _, err := s.RecordsMerge(c.ID, &q); !errors.Is(err, errRecords) {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	if _, err := s.RecordsMerge(c.ID, &RecordsMergeRequest{From: RecordsAt{ID: d.ID}, Expect: 1}); !errors.Is(err, errRecordsConflict) {
		t.Fatalf("stale: %v", err)
	}
	x := RecordsResolve{Key: "\xff", Take: "value", Value: []byte{0, 0xff}}
	raw, err := json.Marshal(x)
	mustOK(t, err)
	var y RecordsResolve
	mustOK(t, json.Unmarshal(raw, &y))
	if y.Key != x.Key || !bytes.Equal(y.Value, x.Value) {
		t.Fatalf("%s: %+v", raw, y)
	}
}

// What a capture says changed of a collection is what its diff says, and what a store needs for it is what the generations name apart.
func TestDF247RecordsCaptureDiff(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 247))
	a, err := s.RecordsCreate("")
	mustOK(t, err)
	m := df247Edit(r, df236Model{}, 300, 1)
	df247Put(t, s, a.ID, df236Model{}, m)
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app",
		Members: []CaptureMember{{Name: "rows", Kind: "records", ID: a.ID}}}
	c1, err := s.CaptureTake(req, nil)
	mustOK(t, err)
	d, err := s.CaptureDiff(c1.Series, 1, captureNow, 100)
	mustOK(t, err)
	if !d.Equal || d.NeedsBytes != 0 {
		t.Fatalf("%+v", d)
	}
	n := df247Edit(r, m, 40, 2)
	df247Put(t, s, a.ID, m, n)
	if d, err = s.CaptureDiff(c1.Series, 1, captureNow, captureMaxListed); err != nil {
		t.Fatal(err)
	}
	var added, removed, changed int64
	for k, v := range n {
		if w, ok := m[k]; !ok {
			added++
		} else if !bytes.Equal(v, w) {
			changed++
		}
	}
	for k := range m {
		if _, ok := n[k]; !ok {
			removed++
		}
	}
	x := d.Members[0]
	if d.Equal || x.Added != added || x.Removed != removed || x.Changed != changed || int64(len(x.Changes)) != added+removed+changed {
		t.Fatalf("%+v, want %d %d %d", x, added, removed, changed)
	}
	var file bytes.Buffer
	st, err := s.RecordsExport(&file, a.ID, 2, 3)
	mustOK(t, err)
	if d.Needs != st.Nodes+st.Chunks {
		t.Fatalf("needs %d nodes and chunks, an export holds %d and %d", d.Needs, st.Nodes, st.Chunks)
	}
}
