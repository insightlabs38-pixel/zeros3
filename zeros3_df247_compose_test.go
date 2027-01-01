package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df247Order is a row of the applications below as plain values; the model of a collection is a map of them by key.
type df247Order struct {
	Region string
	ID     int64
	Item   string
	Serial int64 // unique with Item
	Cents  int64
	Status string // "": null
	Note   string // "": missing; long ones are large values
}

type df247Orders map[string]df247Order

// key orders as the collection does: a region before those that it begins, numbers by value.
func (o df247Order) key() string { return fmt.Sprintf("%s\x00\x01%06d", o.Region, o.ID+1000) }

func df247Money(c int64) string {
	return fmt.Sprintf("%d.%02d", c/100, c%100)
}

func (o df247Order) json(ws bool) string {
	m := map[string]any{"region": o.Region, "id": o.ID, "item": o.Item, "serial": o.Serial, "price": df247Money(o.Cents), "status": nil}
	if o.Status != "" {
		m["status"] = o.Status
	}
	if o.Note != "" {
		m["note"] = o.Note
	}
	if ws {
		m["weight"] = 1.5
	}
	b, _ := json.Marshal(m)
	return string(b)
}

const df247Schema = `{"key":["region","id"],"fields":[{"name":"region","type":"text"},{"name":"id","type":"int64"},{"name":"item","type":"text"},
{"name":"serial","type":"int64"},{"name":"price","type":"decimal(12,2)"},{"name":"status","type":"text","nullable":true},{"name":"note","type":"text","optional":true}]}`

func df247Random(r *rand.Rand, serial int64) df247Order {
	o := df247Order{Region: []string{"eu", "us", "us\x00west"}[r.IntN(3)], ID: int64(r.IntN(60)) - 5, Item: []string{"bolt", "nut", "gear"}[r.IntN(3)], Serial: serial,
		Cents: int64(r.IntN(100000)), Status: []string{"", "open", "paid", "sent"}[r.IntN(4)]}
	if r.IntN(3) == 0 {
		o.Note = strings.Repeat(string(rune('a'+r.IntN(26))), []int{5, 300, 2000, 90_000}[r.IntN(4)]) + fmt.Sprint(serial)
	}
	return o
}

// df247Ops is a typed batch that leads from one state to another.
func df247Ops(was, now df247Orders) *TypedBatch {
	b := &TypedBatch{}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		if was[k] != now[k] {
			b.Raw = append(b.Raw, json.RawMessage(`{"op":"put","row":`+now[k].json(false)+`}`))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(was)) {
		if _, ok := now[k]; !ok {
			key, _ := json.Marshal([]any{was[k].Region, was[k].ID})
			b.Raw = append(b.Raw, json.RawMessage(`{"op":"delete","key":`+string(key)+`}`))
		}
	}
	return b
}

// df247Rows reads a collection by a query, each row as canonical JSON of its fields.
func df247Rows(t *testing.T, s *Store, q RecordsQuery) ([]string, *QueryResult) {
	t.Helper()
	q.Version = 1
	out := []string{}
	res, err := s.RecordsQuery(t.Context(), &q, func(x *QueryResult, r *QueryRow) (bool, error) {
		var m map[string]any
		line := x.AppendRow(nil, r)
		if err := json.Unmarshal(line, &m); err != nil {
			return true, err
		}
		b, _ := json.Marshal(m)
		out = append(out, string(b))
		return false, nil
	})
	if err != nil {
		t.Fatalf("query %+v: %v", q, err)
	}
	return out, res
}

func (m df247Orders) rows(ws bool, want func(df247Order) bool) []string {
	out := []string{}
	var l []df247Order
	for _, o := range m {
		if want == nil || want(o) {
			l = append(l, o)
		}
	}
	slices.SortFunc(l, func(a, b df247Order) int {
		if c := strings.Compare(a.Region, b.Region); c != 0 {
			return c
		}
		return int(a.ID - b.ID)
	})
	for _, o := range l {
		out = append(out, o.json(ws))
	}
	return out
}

func df247Object(t *testing.T, s *Store, bucket, key string) string {
	t.Helper()
	_, man, err := s.HeadObject(bucket, key)
	mustOK(t, err)
	b, err := s.manifestBytes(man)
	mustOK(t, err)
	return string(b)
}

func df247Evolve(change string) *TypedBatch {
	b := &TypedBatch{Evolve: make([]TypedChange, 1)}
	if err := json.Unmarshal([]byte(change), &b.Evolve[0]); err != nil {
		panic(err)
	}
	return b
}

func df247Collection(t *testing.T, s *Store) string {
	t.Helper()
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(df247Schema)))
	r, err := s.TypedCreate(x, "")
	mustOK(t, err)
	return r.ID
}

// df247Agree compares a collection with its model, read whole and by each way that an index has.
func df247Agree(t *testing.T, what string, s *Store, id string, gen uint64, m df247Orders, byStatus, byItem string) {
	t.Helper()
	at := RecordsAt{ID: id, Generation: gen}
	if got, _ := df247Rows(t, s, RecordsQuery{From: at, Index: "none"}); !slices.Equal(got, m.rows(false, nil)) {
		t.Fatalf("%s: rows differ:\n%.600s\nwant\n%.600s", what, got, m.rows(false, nil))
	}
	for _, status := range []string{"open", "paid", ""} {
		e := &QueryExpr{Field: "status", Op: "eq", Value: json.RawMessage(`"` + status + `"`)}
		if status == "" {
			e = &QueryExpr{Field: "status", Op: "is", State: "null"}
		}
		want := m.rows(false, func(o df247Order) bool { return o.Status == status })
		for _, ix := range []string{byStatus, "none"} {
			if ix == "" {
				continue
			}
			got, res := df247Rows(t, s, RecordsQuery{From: at, Where: e, Index: ix})
			if !slices.Equal(got, want) || ix != "none" && res.Stats.RowsRead != int64(len(want)) {
				t.Fatalf("%s: status %q by %s: %d rows, want %d (%+v)", what, status, ix, len(got), len(want), res.Stats)
			}
		}
	}
	if byItem != "" {
		got, res := df247Rows(t, s, RecordsQuery{From: at, Where: &QueryExpr{Field: "item", Op: "eq", Value: json.RawMessage(`"gear"`)}, Order: []QueryOrder{{"serial", false}}, Limit: 5, Index: byItem})
		var l []df247Order
		for _, o := range m {
			if o.Item == "gear" {
				l = append(l, o)
			}
		}
		slices.SortFunc(l, func(a, b df247Order) int { return int(a.Serial - b.Serial) })
		want := []string{}
		for _, o := range l[:min(5, len(l))] {
			want = append(want, o.json(false))
		}
		if !slices.Equal(got, want) || res.Stats.Sorted || res.Stats.RowsRead > 64 {
			t.Fatalf("%s: first gears: %v, want %v (%+v)", what, got, want, res.Stats)
		}
	}
}

// Rows, two indexes (one unique), an object, a tree and plain records change in one decision, again and again: after each transaction,
// after each that is refused, and in copies of the store taken at each of its steps, there is all of it or nothing, and the
// indexes answer for what there is.
func TestDF247Atomic(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("app"))
	id := df247Collection(t, s)
	byStatus := df247Index(t, s, id, false, IndexField{Path: "status"}, IndexField{Path: "price", Desc: true}).ID
	byItem := df247Index(t, s, id, true, IndexField{Path: "item"}, IndexField{Path: "serial"}).ID
	log, err := s.RecordsCreate("")
	mustOK(t, err)
	tree, err := s.fileTreeNewAs(newUUIDv7())
	mustOK(t, err)
	treeRoot, err := tree.Commit()
	mustOK(t, err)
	tree.Close()
	r := rand.New(rand.NewPCG(7, 247))
	m, serial := df247Orders{}, int64(0)
	step := 0
	say := func() string { return fmt.Sprint("step ", step) }
	change := func(n df247Orders, indexes ...string) TransactionRequest {
		text := say()
		return TransactionRequest{Version: 3, Do: []TransactionChange{{Put: "s3://app/step", Text: &text}}, Roots: []TransactionRoot{
			{Records: id, Typed: df247Ops(m, n), Indexes: indexes},
			{Tree: treeRoot.Tree, Expect: uint64(step), Do: []FileTreeOp{{Op: "put", Path: "step", Text: &text}}},
			{Records: log.ID, Batch: []RecordOp{{Op: "put", Key: fmt.Sprintf("%05d", step), Value: []byte(text)}}},
		}}
	}
	check := func(what string, s *Store, m df247Orders, step int) {
		t.Helper()
		df247Agree(t, what, s, id, 0, m, byStatus, byItem)
		text := fmt.Sprint("step ", step)
		rd, _ := s.RecordsOpen(log.ID, 0)
		defer rd.Close()
		_, later, _ := rd.Get(fmt.Sprintf("%05d", step+1))
		v, _, err := rd.Get(fmt.Sprintf("%05d", step))
		mustOK(t, err)
		ft, err := s.FileTreeRootAt(treeRoot.Tree, 0)
		mustOK(t, err)
		obj := df247Object(t, s, "app", "step")
		if later || string(v) != text || obj != text || ft.Gen != uint64(step)+1 {
			t.Fatalf("%s: step %d: records %q (later %t), object %q, tree %d", what, step, v, later, obj, ft.Gen)
		}
	}
	edit := func() df247Orders {
		n := maps.Clone(m)
		for more := 1 + r.IntN(12); more > 0 || maps.Equal(m, n); more-- {
			serial++
			o := df247Random(r, serial)
			if r.IntN(4) == 0 {
				delete(n, o.key())
			} else {
				n[o.key()] = o
			}
		}
		return n
	}
	type cut struct{ point, dir string }
	var cuts []cut
	for step = 1; step <= 14; step++ {
		n := edit()
		q := change(n, byStatus, byItem)
		cuts = cuts[:0]
		if step%5 == 0 {
			testHook = func(point string) {
				if slices.Contains([]string{hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced}, point) {
					c := cut{point, filepath.Join(t.TempDir(), "cut")}
					mustOK(t, os.CopyFS(c.dir, os.DirFS(dir)))
					cuts = append(cuts, c)
				}
			}
		}
		res, err := s.Transact(t.Context(), q)
		testHook = nil
		mustOK(t, err)
		if did := res.Roots[0].Typed; did == nil || did.Inserted+did.Updated+did.Deleted+did.Unchanged+did.Absent != len(q.Roots[0].Typed.Raw) || len(res.Roots) != 5 {
			t.Fatalf("step %d: %+v", step, res.Roots)
		}
		for _, c := range cuts {
			x := df163Open(t, c.dir)
			if c.point == hookRootTxnStaged {
				check(c.point, x, m, step-1)
			} else {
				check(c.point, x, n, step)
			}
			for _, ix := range []string{byStatus, byItem} {
				if v, err := x.IndexVerify(t.Context(), ix, 0); err != nil || v == nil {
					t.Fatalf("%s: index: %+v %v", c.point, v, err)
				}
			}
			mustOK(t, x.Close())
		}
		if step%5 == 0 && len(cuts) != 4 {
			t.Fatalf("%d cuts", len(cuts))
		}
		if m = n; step%3 != 0 {
			continue
		}
		check("after", s, m, step)
		// Refused: a tuple that is there, a row that breaks the schema, an object that is not as expected, a stale head.
		heads := func() (l []uint64) {
			for _, x := range []string{id, byStatus, byItem, log.ID} {
				h, err := s.RecordsRootAt(x, 0)
				mustOK(t, err)
				l = append(l, h.Gen)
			}
			return l
		}
		before := heads()
		step++
		dup := maps.Clone(m)
		for _, k := range slices.Sorted(maps.Keys(m))[:1] {
			o := m[k]
			o.ID = 999
			dup[o.key()] = o
		}
		for what, c := range map[string]struct {
			q    TransactionRequest
			want error
		}{
			"unique": {change(dup, byStatus, byItem), errIndexUnique},
			"condition": {func() TransactionRequest {
				q := change(edit(), byItem)
				q.If = []TransactionCondition{{Empty: "s3://app/"}}
				return q
			}(), errTransactionCond},
			"schema": {func() TransactionRequest {
				q := change(m, byItem)
				q.Roots[0].Typed = &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"region":"eu","id":1,"item":null}}`)}}
				return q
			}(), errRecords},
			"stale":    {func() TransactionRequest { q := change(edit(), byItem); q.Roots[0].Expect = before[0] - 1; return q }(), errRecordsConflict},
			"no index": {change(edit(), log.ID), nil},
		} {
			if _, err := s.Transact(t.Context(), c.q); err == nil || c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("%s: %v", what, err)
			}
			if got := heads(); !slices.Equal(got, before) {
				t.Fatalf("%s: a refused transaction moved heads %v to %v", what, before, got)
			}
		}
		step--
		check("after refusals", s, m, step)
	}
	step--

	// A writer that leaves an index out: no row is missed, the query says why it read them all, and the index does not go on by itself.
	step++
	n := edit()
	_, err = s.Transact(t.Context(), change(n, byItem))
	mustOK(t, err)
	m = n
	e := &QueryExpr{Field: "status", Op: "eq", Value: json.RawMessage(`"open"`)}
	got, res := df247Rows(t, s, RecordsQuery{From: RecordsAt{ID: id}, Where: e})
	if want := m.rows(false, func(o df247Order) bool { return o.Status == "open" }); !slices.Equal(got, want) || res.Stats.Path == "index" || len(res.Stats.Why) == 0 {
		t.Fatalf("behind: %d rows, want %d; %+v", len(got), len(want), res.Stats)
	}
	if _, err := s.RecordsQuery(t.Context(), &RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Where: e, Index: byStatus}, nil); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index that is behind answered: %v", err)
	}
	step++
	n = edit()
	_, err = s.Transact(t.Context(), change(n, byStatus, byItem)) // named again, it takes in what it missed
	mustOK(t, err)
	m = n
	check("caught up", s, m, step)
	step++
	n = edit()
	_, err = s.Transact(t.Context(), change(n, byItem))
	mustOK(t, err)
	m = n
	_, err = s.RecordsRetain(id, 1) // and the generation that the other index stands at goes
	mustOK(t, err)
	step++
	if _, err := s.Transact(t.Context(), change(edit(), byStatus)); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index whose generation is gone went on: %v", err)
	}
	step--
	_, err = s.IndexRefresh(byStatus, IndexRefreshOptions{})
	mustOK(t, err)
	check("refreshed", s, m, step)
	// Back by one generation, rows and indexes: they say a source generation that then goes, and hold the records of the head all the same.
	was := m
	step++
	n = edit()
	_, err = s.Transact(t.Context(), change(n, byStatus, byItem))
	mustOK(t, err)
	back := TransactionRequest{Version: 3}
	for _, x := range []string{id, byStatus, byItem} {
		h, err := s.RecordsRootAt(x, 0)
		mustOK(t, err)
		back.Roots = append(back.Roots, TransactionRoot{Records: x, Expect: h.Gen, From: &TransactionFrom{ID: x, Generation: h.ParentGen}})
	}
	_, err = s.Transact(t.Context(), back)
	mustOK(t, err)
	m = was
	check("gone back", s, m, step)
	_, err = s.RecordsRetain(id, 1)
	mustOK(t, err)
	step++
	n = edit()
	_, err = s.Transact(t.Context(), change(n, byStatus, byItem))
	mustOK(t, err)
	m = n
	check("on from there", s, m, step)
	// Plain batches and merges do not reach what has a schema or is an index.
	for _, x := range []string{id, byItem} {
		b := []RecordOp{{Op: "put", Key: "\x10x", Value: []byte("y")}}
		if _, err := s.RecordsCommit(x, &RecordBatch{Ops: b}); err == nil {
			t.Fatal("a plain batch on a typed collection or an index")
		}
		if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: x, Batch: b}}}); err == nil {
			t.Fatal("a plain batch in a transaction on a typed collection or an index")
		}
	}
	// Nor does one kind of collection become the other.
	for _, x := range [][2]string{{id, log.ID}, {log.ID, id}} {
		h, err := s.RecordsRootAt(x[0], 0)
		mustOK(t, err)
		f, err := s.RecordsRootAt(x[1], 0)
		mustOK(t, err)
		if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: x[0], Expect: h.Gen, From: &TransactionFrom{ID: x[1], Generation: f.Gen}}}}); !errors.Is(err, errRecordsTyped) {
			t.Fatalf("a typed collection and an opaque one: %v", err)
		}
	}
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	check("reopened", s, m, step)
	if v, err := s.Verify(true); err != nil || !v.OK() {
		t.Fatalf("%+v %v", v, err)
	}
	mustOK(t, s.Close())
}

// Typed collections that went on from one generation, one of them with another schema, are merged row by row: as the oracle does it over
// plain maps, with rows, null and missing fields and large values, and every result passes the full check of a typed collection.
func TestDF247TypedMerge(t *testing.T) {
	s := newTestStore(t)
	commit := func(id string, was, now df247Orders) {
		t.Helper()
		if b := df247Ops(was, now); len(b.Raw) > 0 {
			_, err := s.TypedCommit(id, b)
			mustOK(t, err)
		}
	}
	all := 0
	for seed := range 8 {
		r := rand.New(rand.NewPCG(uint64(seed), 24700))
		serial := int64(0)
		edit := func(m df247Orders, n int) df247Orders {
			m = maps.Clone(m)
			for range n {
				serial++
				o := df247Random(r, serial)
				if r.IntN(3) == 0 {
					delete(m, o.key())
				} else {
					m[o.key()] = o
				}
			}
			return m
		}
		a := df247Collection(t, s)
		base := edit(df247Orders{}, 80)
		commit(a, df247Orders{}, base)
		f, err := s.RecordsFork(a, 0, "")
		mustOK(t, err)
		ours, theirs := edit(base, 40), edit(base, 40)
		for i, k := range slices.Sorted(maps.Keys(ours)) {
			if i%9 == 0 { // the same on both sides
				theirs[k] = ours[k]
			}
		}
		evolve := func(id string) {
			_, err := s.TypedCommit(id, df247Evolve(`{"op":"add","field":{"name":"weight","type":"float64","nullable":true,"default":1.5}}`))
			mustOK(t, err)
		}
		wide := seed%4 > 0
		if seed%4 == 1 || seed%4 == 3 { // theirs
			evolve(f.ID)
		}
		if seed%4 == 2 || seed%4 == 3 {
			evolve(a)
		}
		commit(a, base, ours)
		commit(f.ID, base, theirs)
		var conflicts []string
		want := df247Orders{}
		for _, k := range slices.Sorted(maps.Keys(func() map[string]bool {
			all := map[string]bool{}
			for _, m := range []df247Orders{base, ours, theirs} {
				for k := range m {
					all[k] = true
				}
			}
			return all
		}())) {
			use := ours
			if ours[k] != theirs[k] && theirs[k] != base[k] {
				if use = theirs; ours[k] != base[k] {
					conflicts, use = append(conflicts, k), ours
				}
			}
			if o, ok := use[k]; ok {
				want[k] = o
			}
		}
		q := &RecordsMergeRequest{From: RecordsAt{ID: f.ID}}
		got, err := s.RecordsMerge(a, q)
		mustOK(t, err)
		name := func(k string) string {
			for _, m := range []df247Orders{base, ours, theirs} {
				if o, ok := m[k]; ok {
					b, _ := json.Marshal([]any{o.Region, o.ID})
					return string(b)
				}
			}
			return ""
		}
		var listed []string
		for _, c := range got.Conflicts {
			listed = append(listed, string(c.Tuple))
			b, err := json.Marshal(c)
			mustOK(t, err)
			var back RecordConflict // as a client has it
			if err := json.Unmarshal(b, &back); err != nil || string(back.Tuple) != string(c.Tuple) || !slices.EqualFunc(back.Rows[:], c.Rows[:], func(x, y json.RawMessage) bool { return bytes.Equal(x, y) }) {
				t.Fatalf("%s: %+v %v", b, back, err)
			}
		}
		if all += len(conflicts); got.ConflictCount != len(conflicts) {
			t.Fatalf("seed %d: conflicts %v, want %v", seed, listed, conflicts)
		}
		for i, k := range conflicts {
			if listed[i] != name(k) {
				t.Fatalf("seed %d: conflicts %v, want %v", seed, listed, conflicts)
			}
			x := RecordsResolve{Tuple: json.RawMessage(name(k)), Take: []string{"theirs", "row", "delete", "ours"}[i%4]}
			switch x.Take {
			case "theirs":
				if o, ok := theirs[k]; ok {
					want[k] = o
				} else {
					delete(want, k)
				}
			case "row":
				serial++
				o := df247Random(r, serial)
				for _, m := range []df247Orders{theirs, ours, base} {
					if p, ok := m[k]; ok {
						o.Region, o.ID = p.Region, p.ID
					}
				}
				x.Row, want[k] = json.RawMessage(o.json(false)), o
			case "delete":
				delete(want, k)
			}
			q.Resolve = append(q.Resolve, x)
		}
		wire, err := json.Marshal(q)
		mustOK(t, err)
		q = &RecordsMergeRequest{}
		mustOK(t, json.Unmarshal(wire, q))
		got, err = s.RecordsMerge(a, q)
		mustOK(t, err)
		rows, _ := df247Rows(t, s, RecordsQuery{From: RecordsAt{ID: a}})
		if w := want.rows(wide, nil); !slices.Equal(rows, w) {
			t.Fatalf("seed %d: %+v\n%.900s\nwant\n%.900s", seed, got, rows, w)
		}
		if c, err := s.TypedCheck(a, 0); err != nil || got.Root.Rows != int64(len(want)) {
			t.Fatalf("seed %d: check: %+v %v; %d rows, want %d", seed, c, err, got.Root.Rows, len(want))
		}
	}
	if all < 24 {
		t.Fatalf("%d conflicts in all", all)
	}
	// In a transaction a conflict refuses all of it, and says which.
	{
		a := df247Collection(t, s)
		o := df247Order{Region: "eu", ID: 1, Item: "nut", Serial: 1}
		commit(a, df247Orders{}, df247Orders{o.key(): o})
		f, err := s.RecordsFork(a, 0, "")
		mustOK(t, err)
		for i, id := range []string{a, f.ID} {
			p := o
			p.Cents = int64(i + 1)
			commit(id, df247Orders{o.key(): o}, df247Orders{o.key(): p})
		}
		head, err := s.RecordsRootAt(a, 0)
		mustOK(t, err)
		q := TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: a, Expect: head.Gen, Bring: &RecordsMergeRequest{From: RecordsAt{ID: f.ID}}}}}
		var refused *RecordsUnmerged
		if _, err := s.Transact(t.Context(), q); !errors.As(err, &refused) || refused.ConflictCount != 1 || string(refused.Conflicts[0].Tuple) != `["eu",1]` {
			t.Fatalf("a merge with a conflict: %v", err)
		}
		q.Roots[0].Bring.Prefer = "theirs"
		res, err := s.Transact(t.Context(), q)
		mustOK(t, err)
		if x := res.Roots[0].Merged; x == nil || x.Resolved != 1 || x.Root.Gen != head.Gen+1 {
			t.Fatalf("%+v", res.Roots[0])
		}
	}
	// Two schemas that both went on are not one.
	a := df247Collection(t, s)
	f, err := s.RecordsFork(a, 0, "")
	mustOK(t, err)
	for i, id := range []string{a, f.ID} {
		_, err := s.TypedCommit(id, df247Evolve(fmt.Sprintf(`{"op":"add","field":{"name":"x%d","type":"int32","nullable":true}}`, i)))
		mustOK(t, err)
	}
	if _, err := s.RecordsMerge(a, &RecordsMergeRequest{From: RecordsAt{ID: f.ID}}); !errors.Is(err, errRecordsSchemas) {
		t.Fatalf("two schemas: %v", err)
	}
}

// One application: orders with a schema and two indexes, what is in stock as plain records, documents as objects, a tree. It is forked
// as a whole; the fork answers by indexes of its own at once. Both sides go on; what both changed is listed row by row and decided
// row by row; the application then has what the oracle says, in one decision with the indexes, while the capture from before still
// reads as it was; it goes back and forward again; the whole leaves in an archive and answers the same queries elsewhere.
func TestDF247Workspace(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("docs"))
	put := func(bucket, key, text string) {
		t.Helper()
		_, err := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://" + bucket + "/" + key, Text: &text}}})
		mustOK(t, err)
	}
	r := rand.New(rand.NewPCG(9, 247))
	id := df247Collection(t, s)
	serial := int64(0)
	edit := func(m df247Orders, n int) df247Orders {
		m = maps.Clone(m)
		for range n {
			serial++
			o := df247Random(r, serial)
			if r.IntN(4) == 0 {
				delete(m, o.key())
			} else {
				m[o.key()] = o
			}
		}
		return m
	}
	commit := func(id string, was, now df247Orders, indexes ...string) {
		t.Helper()
		_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Typed: df247Ops(was, now), Indexes: indexes}}})
		mustOK(t, err)
	}
	m0 := edit(df247Orders{}, 150)
	commit(id, df247Orders{}, m0)
	byStatus := df247Index(t, s, id, false, IndexField{Path: "status"}, IndexField{Path: "price", Desc: true}).ID
	byItem := df247Index(t, s, id, true, IndexField{Path: "item"}, IndexField{Path: "serial"}).ID
	stock, err := s.RecordsCreate("")
	mustOK(t, err)
	stocked := func(id string, kv ...string) {
		t.Helper()
		b := &RecordBatch{}
		for i := 0; i < len(kv); i += 2 {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: kv[i], Value: []byte(kv[i+1])})
		}
		_, err := s.RecordsCommit(id, b)
		mustOK(t, err)
	}
	stocked(stock.ID, "bolt", "10", "nut", "20", "gear", "30", "\xffodd", "40")
	put("docs", "a", "one")
	put("docs", "b", "two")
	tree, err := s.fileTreeNewAs(newUUIDv7())
	mustOK(t, err)
	text := "v0"
	mustOK(t, tree.Apply(&FileTreeOp{Op: "put", Path: "conf", Text: &text}))
	tr, err := tree.Commit()
	mustOK(t, err)
	tree.Close()
	app, err := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "shop", Members: []CaptureMember{
		{Name: "by-item", Kind: "records", ID: byItem}, {Name: "orders", Kind: "records", ID: id}, {Name: "by-status", Kind: "records", ID: byStatus},
		{Name: "stock", Kind: "records", ID: stock.ID}, {Name: "docs", Kind: "snapshot", Bucket: "docs"}, {Name: "files", Kind: "tree", ID: tr.Tree}}}, nil)
	mustOK(t, err)
	work := df211Fork(t, s, app.Series)
	w := df211Members(t, s, work.Series)
	wid, wStatus, wItem, wStock := w["orders"].ID, w["by-status"].ID, w["by-item"].ID, w["stock"].ID
	if wid == id || wStatus == byStatus || wStock == stock.ID {
		t.Fatalf("%+v", w)
	}
	df247Agree(t, "the fork", s, wid, 0, m0, wStatus, wItem)
	for _, ix := range []string{wStatus, wItem} {
		if x, err := s.IndexOpen(ix, 0); err != nil || x.Def().Source != wid {
			t.Fatalf("the fork's index is of %v: %v", x.Def().Source, err)
		} else {
			x.Close()
		}
	}
	// Both sides go on.
	theirs, ours := edit(m0, 40), edit(m0, 40)
	commit(wid, m0, theirs, wStatus, wItem)
	commit(id, m0, ours, byStatus)        // and leaves one index behind
	behind := df211Fork(t, s, app.Series) // with the index that stayed behind: the fork's has nothing, and says so, until it is refreshed
	bm := df211Members(t, s, behind.Series)
	if x, err := s.IndexOpen(bm["by-item"].ID, 0); err != nil || x.State().Complete || x.Root().Records != 2 {
		t.Fatalf("the fork of an index that was behind: %+v %v", x.State(), err)
	} else {
		x.Close()
	}
	df247Agree(t, "a fork with an index behind", s, bm["orders"].ID, 0, ours, bm["by-status"].ID, "")
	_, err = s.IndexRefresh(bm["by-item"].ID, IndexRefreshOptions{})
	mustOK(t, err)
	df247Agree(t, "a fork with an index refreshed", s, bm["orders"].ID, 0, ours, bm["by-status"].ID, bm["by-item"].ID)
	_, err = s.WorkspaceDelete(behind.Series)
	mustOK(t, err)
	stocked(wStock, "bolt", "11", "washer", "5", "\xffodd", "41")
	stocked(stock.ID, "nut", "19")
	put(workBucket+work.Series, "docs/c", "three")
	conf := "v1"
	_, err = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: w["files"].ID, Expect: 1, Do: []FileTreeOp{{Op: "put", Path: "conf", Text: &conf}}}}})
	mustOK(t, err)
	_, err = s.IndexRefresh(byItem, IndexRefreshOptions{})
	mustOK(t, err)
	df247Agree(t, "the fork, later", s, wid, 0, theirs, wStatus, wItem)
	d, err := s.CaptureDiff(work.Series, 0, captureOrigin, 1000)
	mustOK(t, err)
	for _, x := range d.Members {
		if x.Status != "changed" {
			t.Fatalf("member %s: %+v", x.Name, x)
		}
	}
	// The unique index would refuse what both sides did apart: serials are never the same here, so it does not.
	want := maps.Clone(ours)
	var resolve []RecordsResolve
	for _, k := range slices.Sorted(maps.Keys(func() map[string]bool {
		all := map[string]bool{}
		for _, m := range []df247Orders{m0, ours, theirs} {
			for k := range m {
				all[k] = true
			}
		}
		return all
	}())) {
		if theirs[k] == m0[k] || theirs[k] == ours[k] {
			continue
		}
		take := "theirs"
		if ours[k] != m0[k] {
			if len(resolve)%2 == 1 {
				take = "ours"
			}
			o := ours[k]
			for _, m := range []df247Orders{m0, theirs} {
				if p, ok := m[k]; ok {
					o = p
				}
			}
			key, _ := json.Marshal([]any{o.Region, o.ID})
			resolve = append(resolve, RecordsResolve{Tuple: key, Take: take})
		}
		if take == "theirs" {
			if o, ok := theirs[k]; ok {
				want[k] = o
			} else {
				delete(want, k)
			}
		}
	}
	if len(resolve) < 4 {
		t.Fatalf("%d conflicts", len(resolve))
	}
	req := CaptureRequest{Version: captureVersion, Series: app.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: work.Series}}
	got, err := s.CaptureApply(t.Context(), req, 1000)
	mustOK(t, err)
	if got.Refused == "" || got.Conflicts != len(resolve) || got.Capture != nil {
		t.Fatalf("apply: %+v, want %d conflicts", got, len(resolve))
	}
	for _, x := range got.Members {
		if x.Name == "orders" {
			for i, c := range x.Records {
				if string(c.Tuple) != string(resolve[i].Tuple) || c.Rows[1] == nil && c.Rows[2] == nil {
					t.Fatalf("conflict %d: %+v, want %s", i, c, resolve[i].Tuple)
				}
			}
			if len(x.Records) != len(resolve) {
				t.Fatalf("%d records listed", len(x.Records))
			}
		}
	}
	df247Agree(t, "after a refusal", s, id, 0, ours, byStatus, byItem)
	req.Apply.Resolve = map[string][]RecordsResolve{"orders": resolve}
	got, err = s.CaptureApply(t.Context(), req, 1000)
	mustOK(t, err)
	if got.Refused != "" || got.Capture == nil {
		t.Fatalf("apply: %+v", got)
	}
	after := func(what string) {
		t.Helper()
		df247Agree(t, what, s, id, 0, want, byStatus, byItem)
		st := df236Snapshot(t, s, stock.ID, 0)
		if string(st["bolt"]) != "11" || string(st["nut"]) != "19" || string(st["washer"]) != "5" || string(st["\xffodd"]) != "41" || len(st) != 5 {
			t.Fatalf("%s: stock %q", what, st)
		}
		if df247Object(t, s, "docs", "c") != "three" || df247Object(t, s, "docs", "a") != "one" {
			t.Fatalf("%s: documents", what)
		}
	}
	after("applied")
	for _, ix := range []string{byStatus, byItem} {
		if v, err := s.IndexVerify(t.Context(), ix, 0); err != nil {
			t.Fatalf("%+v %v", v, err)
		}
	}
	if again, err := s.CaptureApply(t.Context(), CaptureRequest{Version: captureVersion, Series: app.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: work.Series}}, 10); err != nil || again.Capture != nil || again.Conflicts > 0 {
		t.Fatalf("applied twice: %+v %v", again, err)
	}
	// What was captured reads as it was, by the index generation of its time; then the application goes back to it, and forward.
	first, err := s.CaptureAt(app.Series, 1, true)
	mustOK(t, err)
	gen := uint64(0)
	for _, x := range first.Members {
		if x.Name == "orders" {
			gen = x.Generation
		}
	}
	df247Agree(t, "the first capture", s, id, gen, m0, byStatus, byItem)
	last := got.Capture.Generation
	back := func(to uint64) {
		t.Helper()
		_, err := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: app.Series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: to}}, 0)
		mustOK(t, err)
	}
	back(1)
	df247Agree(t, "gone back", s, id, 0, m0, byStatus, byItem)
	back(last)
	after("gone forward")
	commit(id, want, edit(want, 5), byStatus, byItem) // and the indexes still go on
	back(last)

	// What does not know collections refuses them by name, and a kept capture holds its generations against retention.
	if _, err := s.ExportChanges(work.Series, 0, 0, true, archLZMA, 1, &bytes.Buffer{}, func() {}); err == nil || !strings.Contains(err.Error(), "record collection") {
		t.Fatalf("workspace export: %v", err)
	}
	keep, err := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "kept", Of: app.Series + "@1"}, nil)
	mustOK(t, err)
	_, err = s.CapturePrune(app.Series, 1)
	mustOK(t, err)
	for _, x := range []string{id, byStatus, byItem} {
		_, err := s.RecordsRetain(x, 1)
		mustOK(t, err)
	}
	df247Agree(t, "the kept capture", s, id, gen, m0, byStatus, byItem)
	if k := df211Members(t, s, keep.Series)["orders"]; k.Generation != gen {
		t.Fatalf("kept %+v", k)
	}

	// The workspace goes with its collections and indexes; the application stays.
	before, err := s.Records()
	mustOK(t, err)
	gone, err := s.WorkspaceDelete(work.Series)
	mustOK(t, err)
	left, err := s.Records()
	mustOK(t, err)
	if gone.Roots != 5 || len(left) != len(before)-4 {
		t.Fatalf("%+v: %d collections left of %d", gone, len(left), len(before))
	}
	after("without the workspace")

	// Elsewhere: everything in one archive.
	file := filepath.Join(t.TempDir(), "all.zs3a")
	f, err := os.Create(file)
	mustOK(t, err)
	roots, err := s.archiveSelect(true, nil, nil)
	mustOK(t, err)
	_, err = writeArchive(s, nil, roots, f, archiveOptions{codec: archLZMA})
	mustOK(t, errors.Join(err, f.Close()))
	from, err := openBundles([]string{file}, false)
	mustOK(t, err)
	defer closeBundles(from)
	e := df163Open(t, t.TempDir())
	_, err = e.importArchives(from, roots)
	mustOK(t, err)
	df247Agree(t, "elsewhere", e, id, 0, want, byStatus, byItem)
	df247Agree(t, "elsewhere, the first capture", e, id, gen, m0, byStatus, byItem)
	if c, err := e.TypedCheck(id, 0); err != nil {
		t.Fatalf("%+v %v", c, err)
	}
	for _, x := range []*Store{s, e} {
		if v, err := x.Verify(true); err != nil || !v.OK() {
			t.Fatalf("%+v %v", v, err)
		}
	}
}

// Below an owner's prefix: queries, merges, typed batches with indexes and workspaces over the owner's collections; nothing of another's
// can be named, in any place of a request.
func TestDF247Owners(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(c, "team"), df231At(c, "rival")
	make := func(at syncClientConfig) (id, index string) {
		t.Helper()
		var r df239Recs
		_, err := df239Call(at, "POST", zeros3RecordsPrefix+"typed/create", nil, []byte(df247Schema), &r)
		mustOK(t, err)
		var x IndexResult
		_, err = df239Call(at, "POST", zeros3RecordsPrefix+"index-create", map[string][]string{"id": {r.ID}}, []byte(`{"source":"`+r.ID+`","fields":[{"path":"status"}]}`), &x)
		mustOK(t, err)
		return r.ID, x.ID
	}
	a, ai := make(team)
	b, bi := make(rival)
	txn := func(at syncClientConfig, body string) error {
		_, err := df239Call(at, "POST", zeros3TransactionPath, nil, []byte(body), nil)
		return err
	}
	row := `"typed":{"ops":[{"op":"insert","row":{"region":"eu","id":1,"item":"nut","serial":1,"price":"1.00","status":"open"}}]}`
	mustOK(t, txn(team, `{"transaction_version":3,"roots":[{"records":"`+a+`",`+row+`,"indexes":["`+ai+`"]}]}`))
	// The rival has the very same rows, so its index would answer for the team's: it is still not the team's to use.
	mustOK(t, txn(rival, `{"transaction_version":3,"roots":[{"records":"`+b+`",`+row+`,"indexes":["`+bi+`"]}]}`))
	for what, body := range map[string]string{
		"another's collection": `{"transaction_version":3,"roots":[{"records":"` + b + `",` + row + `}]}`,
		"another's index":      `{"transaction_version":3,"roots":[{"records":"` + a + `",` + strings.Replace(row, `"id":1`, `"id":2`, 1) + `,"indexes":["` + bi + `"]}]}`,
		"a merge of another's": `{"transaction_version":3,"roots":[{"records":"` + a + `","bring":{"from":{"id":"` + b + `"}}}]}`,
		"a base of another's":  `{"transaction_version":3,"roots":[{"records":"` + a + `","bring":{"from":{"id":"` + a + `","generation":1},"base":{"id":"` + b + `","generation":1}}}]}`,
	} {
		if err := txn(team, body); err == nil {
			t.Fatalf("team took %s", what)
		}
	}
	for what, body := range map[string]string{ // text that JSON's decoder would repair into another
		"a row":        `"typed":{"ops":[{"op":"insert","row":{"region":"eu","id":3,"item":"\ud800","serial":3,"price":"1.00"}}]}`,
		"a field":      `"typed":{"evolve":[{"op":"add","field":{"name":"x\ud800","type":"int32","nullable":true}}]}`,
		"a resolution": `"bring":{"from":{"id":"` + a + `","generation":1},"resolve":[{"key":["eu",1],"take":"row","row":{"item":"\udc00"}}]}`,
		"no such word": `"typed":{"opps":[]}`,
	} {
		if err := txn(team, `{"transaction_version":3,"roots":[{"records":"`+a+`",`+body+`}]}`); err == nil || !strings.Contains(err.Error(), "InvalidArgument") {
			t.Fatalf("%s: %v", what, err)
		}
	}
	ask := func(at syncClientConfig, id, index string) (string, error) {
		out, err := df239Call(at, "POST", zeros3RecordsPrefix+"query", nil, []byte(`{"version":1,"from":{"id":"`+id+`"},"where":{"field":"status","op":"eq","value":"open"},"select":["id"],"index":"`+index+`"}`), nil)
		return string(out), err
	}
	out, err := ask(team, a, ai)
	mustOK(t, err)
	if !strings.Contains(out, `"rows":[{"id":1}]`) || !strings.Contains(out, `"path":"index"`) {
		t.Fatalf("%s", out)
	}
	for _, x := range [][2]string{{b, ""}, {a, bi}} {
		if out, err := ask(team, x[0], x[1]); err == nil {
			t.Fatalf("team read the rival's: %s", out)
		}
	}
	for _, body := range []string{`{"from":{"id":"` + b + `"}}`, `{"from":{"id":"` + a + `","generation":1},"base":{"id":"` + b + `","generation":1}}`} {
		if _, err := df239Call(team, "POST", zeros3RecordsPrefix+"merge", map[string][]string{"id": {a}}, []byte(body), nil); err == nil {
			t.Fatal("team merged the rival's")
		}
	}
	// A workspace of the owner's has its own collections, and they are the owner's.
	series := newUUIDv7()
	mustOK(t, captureCall(team, "POST", map[string][]string{}, CaptureRequest{Version: captureVersion, Series: series, New: true, Operation: newUUIDv7(), Name: "app",
		Members: []CaptureMember{{Name: "orders", Kind: "records", ID: a}, {Name: "ix", Kind: "records", ID: ai}}}, &CaptureResult{}))
	var w CaptureResult
	mustOK(t, captureCall(team, "POST", map[string][]string{}, CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "work", Fork: &CaptureForkRequest{Of: series}}, &w))
	for _, m := range w.Members {
		if o := s.ownerOf("records", m.ID); o == nil || o.rec.Name != "team" {
			t.Fatalf("member %s of the workspace is not the owner's", m.Name)
		}
		if _, err := ask(rival, m.ID, ""); err == nil {
			t.Fatal("the rival read the workspace")
		}
	}
	if out, err = ask(team, w.Members[0].ID, w.Members[1].ID); err != nil || !strings.Contains(out, `"rows":[{"id":1}]`) {
		t.Fatalf("%s %v", out, err)
	}
}

// The commands: a query page after page from a file or standard input, a merge that exits saying what is in conflict, a plan that writes
// nothing, a transaction with typed rows and an index, a workspace whose conflicts a file decides.
func TestDF247CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "st")
	file := func(text string) string {
		f, err := os.CreateTemp(tmp, "")
		mustOK(t, err)
		_, err = f.WriteString(text)
		mustOK(t, errors.Join(err, f.Close()))
		return f.Name()
	}
	run := func(want int, args ...string) string {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, args...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out
	}
	id := func(out string) string {
		t.Helper()
		var r struct{ ID string }
		mustOK(t, json.Unmarshal([]byte(out), &r))
		return r.ID
	}
	mustOK(t, os.Mkdir(dir, 0o755))
	a := id(run(0, "typed", "create", file(df247Schema), "-store", dir))
	ix := id(run(0, "records", "index", "create", a, "-field", "item", "-field", "serial:desc", "-store", dir))
	m := df247Orders{}
	r := rand.New(rand.NewPCG(5, 5))
	for i := range int64(40) {
		o := df247Random(r, i)
		m[o.key()] = o
	}
	ops, err := json.Marshal(df247Ops(df247Orders{}, m).Raw)
	mustOK(t, err)
	out := run(0, "transaction", "-store", dir, file(`{"transaction_version":3,"roots":[{"records":"`+a+`","typed":{"ops":`+string(ops)+`},"indexes":["`+ix+`"]}]}`))
	if !strings.Contains(out, fmt.Sprintf(`"inserted": %d`, len(m))) {
		t.Fatal(out)
	}
	want := m.rows(false, func(o df247Order) bool { return o.Item == "nut" })
	q := file(`{"where":{"field":"item","op":"eq","value":"nut"}}`)
	lines := func(out string) (l []string) {
		for _, x := range strings.Split(strings.TrimSpace(out), "\n") {
			var v map[string]any
			mustOK(t, json.Unmarshal([]byte(x), &v))
			b, _ := json.Marshal(v)
			l = append(l, string(b))
		}
		return l
	}
	if got := lines(run(0, "records", "query", a, q, "-store", dir)); !slices.Equal(got, want) {
		t.Fatalf("%s, want %s", got, want)
	}
	if out := run(0, "records", "query", a, file(`{"where":{"field":"item","op":"eq","value":"nut"},"explain":true,"index":"`+ix+`"}`), "-store", dir); !strings.Contains(out, `"path":"index"`) {
		t.Fatal(out)
	}
	if out := run(0, "records", "query", a, file(`{"aggregate":[{"op":"count"}]}`), "-store", dir); strings.TrimSpace(out) != fmt.Sprintf("[%d]", len(m)) {
		t.Fatal(out)
	}
	run(1, "records", "query", a, file(`{"where":{"field":"none","op":"eq","value":1}}`), "-store", dir)
	series := strings.Fields(run(0, "capture", "create", "-store", dir, "-name", "app", "orders=records:"+a, "ix=records:"+ix))[0]
	if strings.HasPrefix(series, "{") {
		var c CaptureResult
		mustOK(t, json.Unmarshal([]byte(run(0, "capture", "list", "-store", dir)), &[]*CaptureResult{&c}))
		series = c.Series
	}
	var w struct {
		Series string            `json:"series"`
		At     map[string]string `json:"at"`
	}
	mustOK(t, json.Unmarshal([]byte(run(0, "workspace", "create", "-store", dir, series)), &w))
	b := strings.TrimPrefix(w.At["orders"], "records:")
	var k df247Order
	for _, o := range m {
		k = o
	}
	put := func(id, status string) {
		o := k
		o.Status = status
		run(0, "typed", "batch", id, file(`{"op":"put","row":`+o.json(false)+`}`), "-store", dir)
	}
	put(a, "ours")
	put(b, "theirs")
	out = run(3, "workspace", "apply", "-store", dir, w.Series)
	if !strings.Contains(out, `"status": "theirs"`) || !strings.Contains(out, `"status": "ours"`) {
		t.Fatal(out)
	}
	key, _ := json.Marshal([]any{k.Region, k.ID})
	res := file(`{"key":` + string(key) + `,"take":"theirs"}`)
	before := run(0, "records", "show", a, "-store", dir)
	if out := run(0, "records", "merge", a, b, "-plan", "-resolve", res, "-store", dir); !strings.Contains(out, `"resolved": 1`) || run(0, "records", "show", a, "-store", dir) != before {
		t.Fatal(out)
	}
	run(0, "workspace", "apply", "-store", dir, "-resolve", "orders="+res, w.Series)
	if out := run(0, "typed", "get", a, string(key), "-store", dir); !strings.Contains(out, `"theirs"`) {
		t.Fatal(out)
	}
}

// An index that is not finished answers nothing, and one whose postings are not those of the rows is found out by the first row that it
// gives: a wrong answer comes from neither.
func TestDF247IndexDoubted(t *testing.T) {
	s := newTestStore(t)
	id := df247Collection(t, s)
	r := rand.New(rand.NewPCG(3, 247))
	m := df247Orders{}
	for i := range int64(120) {
		o := df247Random(r, i)
		m[o.key()] = o
	}
	_, err := s.TypedCommit(id, df247Ops(df247Orders{}, m))
	mustOK(t, err)
	rows := idxStepRows
	idxStepRows = 20
	part, err := s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: "status"}}}, IndexRefreshOptions{Steps: 1})
	idxStepRows = rows
	if !errors.Is(err, errIndexPaused) || part.State.Complete {
		t.Fatalf("%+v %v", part, err)
	}
	q := RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Where: &QueryExpr{Field: "status", Op: "eq", Value: json.RawMessage(`"open"`)}}
	want := m.rows(false, func(o df247Order) bool { return o.Status == "open" })
	got, res := df247Rows(t, s, q)
	if !slices.Equal(got, want) || res.Stats.Path == "index" || len(res.Stats.Why) != 1 {
		t.Fatalf("%d rows, want %d; %+v", len(got), len(want), res.Stats)
	}
	q.Index = part.ID
	none := func(*QueryResult, *QueryRow) (bool, error) { return false, nil }
	if _, err := s.RecordsQuery(t.Context(), &q, none); !errors.Is(err, errIndexStale) {
		t.Fatalf("a partial index answered: %v", err)
	}
	_, err = s.IndexRefresh(part.ID, IndexRefreshOptions{})
	mustOK(t, err)
	if got, _ = df247Rows(t, s, q); !slices.Equal(got, want) {
		t.Fatalf("%d rows, want %d", len(got), len(want))
	}
	// An index made after the store was last looked through is known to the next query; one of another collection is none of this one's.
	df247Index(t, s, id, false, IndexField{Path: "status"}, IndexField{Path: "serial"})
	other := df247Collection(t, s)
	df247Index(t, s, other, false, IndexField{Path: "status"})
	q.Index = ""
	if _, res := df247Rows(t, s, q); len(res.Stats.Why)+b2i(res.Stats.Path == "index") != 2 {
		t.Fatalf("two indexes: %+v", res.Stats)
	}
	q.Index = part.ID
	// A posting under another value, in an index that says all is well.
	rd, err := s.RecordsOpen(part.ID, 0)
	mustOK(t, err)
	var ops []RecordOp
	_, err = rd.Scan(RecordsScan{Prefix: idxBase + string(IndexText("paid")), Limit: 1, Values: true}, func(x Record) error {
		ops = []RecordOp{{Op: "delete", Key: x.Key}, {Op: "put", Key: strings.Replace(x.Key, "paid", "open", 1), Value: x.Value}}
		return nil
	})
	mustOK(t, err)
	note := rd.root.Note
	rd.Close()
	_, err = s.RecordsCommit(part.ID, &RecordBatch{Ops: ops, Note: note, index: true})
	mustOK(t, err)
	if _, err := s.RecordsQuery(t.Context(), &q, none); !errors.Is(err, errIndexCorrupt) {
		t.Fatalf("a posting that is not its row's was believed: %v", err)
	}
}

// Money moves between rows, and is in every generation the same sum. Queries of whatever head there is, by index, by scan, and page after
// page over one generation while others are made, and a workspace's fork, never see another, while retention and online collection run.
func TestDF247Beside(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"cents","type":"int64"},{"name":"kind","type":"text"}]}`)))
	root, err := s.TypedCreate(x, "")
	mustOK(t, err)
	id := root.ID
	const rows, each = 400, 1000
	b := &TypedBatch{}
	for i := range rows {
		b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"cents":%d,"kind":"k%d"}}`, i, each, i%8)))
	}
	_, err = s.TypedCommit(id, b)
	mustOK(t, err)
	byKind := df247Index(t, s, id, false, IndexField{Path: "kind"}).ID
	byCents := df247Index(t, s, id, false, IndexField{Path: "cents", Desc: true}).ID
	ctx := t.Context()
	stop := make(chan struct{})
	fail := make(chan error, 8)
	var readers, writers sync.WaitGroup
	stopped := func() bool {
		select {
		case <-stop:
			return true
		default:
			return false
		}
	}
	sum := func(q RecordsQuery) (int, error) {
		q.Version, q.Aggregate = 1, []QueryAggregate{{"sum", "cents"}}
		res, err := s.RecordsQuery(ctx, &q, nil)
		if err != nil {
			return 0, err
		}
		var n int
		return n, json.Unmarshal(res.Aggregates[0], &n)
	}
	for w := range 2 {
		readers.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 77))
			for !stopped() {
				if n, err := sum(RecordsQuery{From: RecordsAt{ID: id}}); err != nil || n != rows*each {
					fail <- fmt.Errorf("the head: %d %v", n, err)
					return
				}
				// One generation, held, in pages by an index of its contents.
				h, err := s.RecordsOpen(id, 0)
				if err != nil {
					fail <- err
					return
				}
				n, last := 0, int64(math.MaxInt64)
				q := RecordsQuery{Version: 1, From: RecordsAt{ID: id, Generation: h.root.Gen}, Order: []QueryOrder{{"cents", true}}, Limit: 1 + r.IntN(150), Index: []string{"", "none"}[r.IntN(2)]}
				for more := true; more && err == nil; more = q.After != "" {
					var res *QueryResult
					res, err = s.RecordsQuery(ctx, &q, func(_ *QueryResult, row *QueryRow) (bool, error) {
						v := row.vals[1].Int()
						if n += int(v); v > last {
							return true, fmt.Errorf("%d after %d", v, last)
						}
						last = v
						return false, nil
					})
					if err == nil {
						q.After = res.Next
					}
				}
				h.Close()
				if err != nil || n != rows*each {
					fail <- fmt.Errorf("pages of generation %d (%q): %d %v", q.From.Generation, q.Index, n, err)
					return
				}
			}
		})
	}
	readers.Go(func() {
		for !stopped() {
			if rep, err := s.maintainOnline(ctx, b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
				fail <- fmt.Errorf("maintenance: %w %+v", err, rep.Issues)
				return
			}
			s.purgeReadCaches()
		}
	})
	series := df179Take(t, s, "", CaptureMember{Name: "rows", Kind: "records", ID: id}, CaptureMember{Name: "kind", Kind: "records", ID: byKind}).Series
	for w := range 2 {
		writers.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 78))
			for step := range 40 {
				for try := 0; ; try++ {
					rd, err := s.TypedOpen(id, 0)
					if err != nil {
						fail <- err
						return
					}
					a, b, k := r.Int64N(rows), r.Int64N(rows), r.Int64N(50)
					var was [2]int64
					for i, key := range []int64{a, b} {
						row, _, gerr := rd.Get([]TypedValue{TypedInt(key)}, []string{"cents"}, false)
						if err = errors.Join(err, gerr); err == nil {
							was[i] = row.Values[0].Int()
						}
					}
					gen := rd.Root().Gen
					rd.Close()
					if a == b || err != nil {
						if err != nil {
							fail <- err
							return
						}
						continue
					}
					ops := []json.RawMessage{json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"id":%d,"cents":%d}}`, a, was[0]-k)), json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"id":%d,"cents":%d}}`, b, was[1]+k))}
					_, err = s.Transact(ctx, TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Expect: gen, Typed: &TypedBatch{Raw: ops}, Indexes: []string{byKind, byCents}}}})
					if errors.Is(err, errRecordsConflict) && try < 1000 {
						continue
					}
					if err != nil {
						fail <- fmt.Errorf("writer: %w", err)
						return
					}
					break
				}
				if step%10 == 9 {
					_, err := s.RecordsRetain(id, 3)
					work, ferr := s.captureFork(ctx, &CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "w", Fork: &CaptureForkRequest{Of: series}})
					if err = errors.Join(err, ferr); err == nil {
						m := work.Members[slices.IndexFunc(work.Members, func(m CaptureMember) bool { return m.Name == "rows" })]
						var n int
						if n, err = sum(RecordsQuery{From: RecordsAt{ID: m.ID}}); err == nil && n != rows*each {
							err = fmt.Errorf("a fork: %d", n)
						}
						_, derr := s.WorkspaceDelete(work.Series)
						err = errors.Join(err, derr)
					}
					if err != nil {
						fail <- fmt.Errorf("fork: %w", err)
						return
					}
				}
			}
		})
	}
	writers.Wait()
	close(stop)
	readers.Wait()
	select {
	case err := <-fail:
		t.Fatal(err)
	default:
	}
	for _, ix := range []string{byKind, byCents} {
		if _, err := s.IndexVerify(ctx, ix, 0); err != nil {
			t.Fatal(err)
		}
	}
	if h, err := s.RecordsRootAt(id, 0); err != nil || h.Gen != 2+80 {
		t.Fatalf("generation %d %v", h.Gen, err)
	}
}
