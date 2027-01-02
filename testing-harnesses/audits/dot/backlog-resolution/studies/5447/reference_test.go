package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
)

type factEntry5447 struct {
	key    qpFactKey
	leaves int
	wire   []byte
}

func catalogue5447(ctx context.Context, s *Store, r *RecordsRoot) (map[qpFactKey]factEntry5447, error) {
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		return nil, e
	}
	defer rd.Close()
	if rd.root.Commitment() != r.Commitment() {
		return nil, fmt.Errorf("root identity")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return nil, e
	}
	ids, _, e := qpIDs(src)
	if e != nil {
		return nil, e
	}
	fs := src.fields()
	var want []int
	for i, f := range fs {
		if f.Name == "project" || f.Name == "t" || f.Name == "v" {
			want = append(want, i)
		}
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	out := map[qpFactKey]factEntry5447{}
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if !g.facts {
			return nil
		}
		for _, f := range want {
			k := qpFactKey{g.sum, ids[f]}
			z := s.qpGroupOf(k, len(g.node.kids))
			if z == nil {
				return fmt.Errorf("learned fact group missing")
			}
			wire := z.encode()
			d := qpGroupDecode(wire, len(g.node.kids))
			if d == nil || !bytes.Equal(wire, d.encode()) {
				return fmt.Errorf("fact wire")
			}
			out[k] = factEntry5447{k, len(g.node.kids), wire}
		}
		return nil
	})
	return out, e
}
func sameCatalogue5447(a, b map[qpFactKey]factEntry5447) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		x, ok := b[k]
		if !ok || x.leaves != v.leaves || !bytes.Equal(x.wire, v.wire) {
			return false
		}
	}
	return true
}

type model5447 struct {
	cap                                           int64
	gen                                           [2]map[factsKey]int
	sizes                                         [2]int64
	history                                       map[factsKey]int64
	policy                                        int
	clock                                         int64
	hit, miss, promote, written, missWire, rotate int64
}

func newModel5447(cap int64, policy int) *model5447 {
	return &model5447{cap: cap, policy: policy, gen: [2]map[factsKey]int{make(map[factsKey]int), make(map[factsKey]int)}, history: map[factsKey]int64{}}
}
func (m *model5447) add(k factsKey, n int, promote bool) {
	if m.sizes[0] > 0 && (m.sizes[0] > m.cap-int64(n) || len(m.gen[0]) >= factsEntryMax) {
		m.gen[1], m.sizes[1] = m.gen[0], m.sizes[0]
		m.gen[0], m.sizes[0] = map[factsKey]int{}, 0
		m.history = map[factsKey]int64{}
		m.rotate++
	}
	m.gen[0][k] = n
	m.sizes[0] += int64(factsHead + n + 8)
	m.written += int64(factsHead + n + 8)
	if promote {
		m.promote += int64(factsHead + n + 8)
	}
}
func (m *model5447) get(k factsKey, n int) bool {
	m.clock++
	if _, ok := m.gen[0][k]; ok {
		m.hit++
		return true
	}
	if _, ok := m.gen[1][k]; ok {
		m.hit++
		last := m.history[k]
		if m.policy == 0 || m.policy == 2 && last > 0 || m.policy == 3 && last > 0 && m.clock-last <= int64(max(1, len(m.gen[0]))) {
			m.add(k, n, true)
		} else if m.policy == 2 || m.policy == 3 {
			m.history[k] = m.clock
		}
		return true
	}
	m.miss++
	m.missWire += int64(n)
	m.add(k, n, false)
	return false
}
func TestNativeFactsPromotion5447(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5447"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		T, V                           int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if sc.Err() != nil || len(rows) != 21559 {
		t.Fatal("data", len(rows), sc.Err())
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "fact promotion profile")
	if e != nil {
		t.Fatal(e)
	}
	op := func(id, at int, kind string) json.RawMessage {
		x := rows[at]
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < 8192; i += 512 {
		q := &TypedBatch{}
		for j := i; j < i+512; j++ {
			q.Raw = append(q.Raw, op(j, j, "insert"))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	wire := map[factsKey][]byte{}
	var sets [][]factsKey
	head, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	for epoch := 0; epoch < 12; epoch++ {
		if epoch > 0 {
			q := &TypedBatch{}
			for i := 0; i < 32; i++ {
				j := i + epoch*64
				if epoch%3 == 0 {
					j = i * 251 % 8192
				}
				q.Raw = append(q.Raw, op(j, 8192+epoch*64+i, "put"))
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
			head, e = s.RecordsRootAt(r.ID, 0)
			if e != nil {
				t.Fatal(e)
			}
		}
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
		cat, e := catalogue5447(ctx, s, head)
		if e != nil || len(cat) == 0 {
			t.Fatal("native catalogue", e)
		}
		var keys []factsKey
		for k, v := range cat {
			fk := k.file()
			if old, ok := wire[fk]; ok && !bytes.Equal(old, v.wire) {
				t.Fatal("fact identity")
			}
			wire[fk] = bytes.Clone(v.wire)
			keys = append(keys, fk)
		}
		slices.SortFunc(keys, func(a, b factsKey) int { return bytes.Compare(a[:], b[:]) })
		sets = append(sets, keys)
	}
	var unique int
	for _, v := range wire {
		unique += len(v)
	}
	t.Logf("actual native roots%d uniqueKeys%d uniqueWire%d", len(sets), len(wire), unique)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	orig := factsLogMax
	defer func() { factsLogMax = orig }()
	for _, name := range []string{"scan", "hot", "sliding", "reverse"} {
		var trace []factsKey
		for pass := 0; pass < 5; pass++ {
			for i := range sets {
				switch name {
				case "scan":
					trace = append(trace, sets[i]...)
				case "reverse":
					trace = append(trace, sets[len(sets)-1-i]...)
				case "hot":
					trace = append(trace, sets[i]...)
					trace = append(trace, sets[len(sets)-1]...)
					trace = append(trace, sets[len(sets)-1]...)
				case "sliding":
					trace = append(trace, sets[i]...)
					trace = append(trace, sets[(i+1)%len(sets)]...)
				}
			}
		}
		for _, cap := range []int64{16 << 10, 24 << 10, 32 << 10, 48 << 10, 64 << 10, 96 << 10, 128 << 10} {
			factsLogMax = cap
			store, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			stock := newModel5447(cap, 0)
			never := newModel5447(cap, 1)
			twice := newModel5447(cap, 2)
			recent := newModel5447(cap, 3)
			for i, k := range trace {
				expected := wire[k]
				stock.get(k, len(expected))
				never.get(k, len(expected))
				twice.get(k, len(expected))
				hit := recent.get(k, len(expected))
				actualModel := recent

				actual := store.facts.raw(store, k)
				if (actual != nil) != hit || actual != nil && !bytes.Equal(actual, expected) {
					t.Fatal("native replay", name, cap, i, hit)
				}
				if actual == nil {
					store.facts.putRaw(store, k, expected)
				}
				for v := 0; v < 2; v++ {
					if store.facts.gen[v].size != actualModel.sizes[v] || len(store.facts.gen[v].at) != len(actualModel.gen[v]) {
						t.Fatal("native log geometry", name, cap, i, v, store.facts.gen[v].size, actualModel.sizes[v])
					}
				}

			}
			if e = store.Close(); e != nil {
				t.Fatal(e)
			}
			for _, m := range []*model5447{stock, never, twice, recent} {
				t.Logf("profile%s cap%d policy%d requests%d hits%d misses%d missWire%d promotedBytes%d appendedBytes%d rotations%d liveBytes%d", name, cap, m.policy, len(trace), m.hit, m.miss, m.missWire, m.promote, m.written, m.rotate, m.sizes[0]+m.sizes[1])
			}
		}
	}

	var keys []factsKey
	for k := range wire {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b factsKey) int { return bytes.Compare(a[:], b[:]) })
	k0, k1 := keys[0], keys[1]
	factsLogMax = int64(len(wire[k0]) + factsHead + 8)
	path := t.TempDir()
	store, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	store.facts.putRaw(store, k0, wire[k0])
	store.facts.putRaw(store, k1, wire[k1])
	if _, ok := store.facts.gen[1].at[k0]; !ok {
		t.Fatal("old generation geometry")
	}
	if e = store.Close(); e != nil {
		t.Fatal(e)
	}
	shared, e := OpenStoreShared(path)
	if e != nil {
		t.Fatal(e)
	}
	if b := shared.facts.raw(shared, k0); !bytes.Equal(b, wire[k0]) || len(shared.facts.olderSeen) != 0 {
		t.Fatal("shared old read")
	}
	beforeShared := shared.facts.gen[0].size
	if e = shared.Close(); e != nil {
		t.Fatal(e)
	}
	store, e = OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	if b := store.facts.raw(store, k0); !bytes.Equal(b, wire[k0]) || store.facts.gen[0].size != beforeShared || len(store.facts.olderSeen) != 1 {
		t.Fatal("first old hit should not promote")
	}
	if b := store.facts.raw(store, k0); !bytes.Equal(b, wire[k0]) {
		t.Fatal("second old hit")
	}
	if _, ok := store.facts.gen[0].at[k0]; !ok {
		t.Fatal("recent repeat did not promote")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 32 {
				if b := store.facts.raw(store, k0); !bytes.Equal(b, wire[k0]) {
					t.Error("concurrent exact cached read")
				}
			}
		}()
	}
	wg.Wait()
	if e = store.Close(); e != nil {
		t.Fatal(e)
	}
	// Controlled bounded-history pressure must use stock promotion, not grow map.
	store, e = OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	store.facts.putRaw(store, k0, wire[k0])
	store.facts.putRaw(store, k1, wire[k1])
	store.facts.mu.Lock()
	store.facts.olderSeen = map[factsKey]uint64{}
	for i := 0; i < factsPromotionEntries; i++ {
		var k factsKey
		binary.BigEndian.PutUint64(k[8:], uint64(i))
		if k == k0 {
			t.Fatal("control collision")
		}
		store.facts.olderSeen[k] = 1
	}
	store.facts.mu.Unlock()
	if b := store.facts.raw(store, k0); !bytes.Equal(b, wire[k0]) {
		t.Fatal("bounded fallback wire")
	}
	if _, ok := store.facts.gen[0].at[k0]; !ok || len(store.facts.olderSeen) > factsPromotionEntries {
		t.Fatal("bounded fallback promotion")
	}
	if e = store.Close(); e != nil {
		t.Fatal(e)
	}
	t.Log("shared/reopen/second-hit/concurrent/bounded controls exact")
}
