package main

// DF246: generations of record collections in transactions (section 16zx). The oracle is a state machine of this file, written from the
// documentation: for every collection, tree and volume which generations there are and what is in each, and what the objects hold. It
// knows nothing of maps, intents, frames or locks.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df246Model is a df204Model for objects, trees and volumes, and the collections beside it: ID, generation, key, value.
type df246Model struct {
	*df204Model
	recs map[string]map[uint64]map[string]string
}

func newDF246Model() *df246Model {
	return &df246Model{newDF204Model(), map[string]map[uint64]map[string]string{}}
}

func (m *df246Model) clone() *df246Model {
	c := &df246Model{m.df204Model.clone(), map[string]map[uint64]map[string]string{}}
	for id, g := range m.recs {
		c.recs[id] = maps.Clone(g)
	}
	return c
}

func (m *df246Model) rec(id string) (head uint64) {
	for g := range m.recs[id] {
		head = max(head, g)
	}
	return head
}

// batch carries out ops on recs; false: a condition does not hold.
func df246Batch(recs map[string]string, ops []RecordOp) (map[string]string, bool) {
	out := maps.Clone(recs)
	if out == nil {
		out = map[string]string{}
	}
	for _, o := range ops {
		v, had := recs[o.Key]
		if o.If == "absent" && had || (o.If == "present" || o.SHA256 != "") && !had || o.SHA256 != "" && fmt.Sprintf("%x", sha256.Sum256([]byte(v))) != o.SHA256 {
			return nil, false
		}
		switch o.Op {
		case "put":
			out[o.Key] = string(o.Value)
		case "delete":
			delete(out, o.Key)
		}
	}
	return out, true
}

// transact is the meaning of a transaction: nothing, or the reasons to refuse it.
func (m *df246Model) transact(q TransactionRequest) (why []string) {
	n := m.clone()
	rest := q
	rest.If, rest.Roots = nil, nil
	for _, c := range q.If {
		if c.Records == "" {
			rest.If = append(rest.If, c)
			continue
		}
		head := m.recs[c.Records][m.rec(c.Records)]
		switch {
		case m.rec(c.Records) == 0, c.Since != 0 && m.recs[c.Records][c.Since] == nil:
			why = append(why, "none")
		case c.Generation != 0 && c.Generation != m.rec(c.Records):
			why = append(why, "condition")
		default:
			if _, ok := df246Batch(head, c.Check); !ok {
				why = append(why, "condition")
			}
			old := m.recs[c.Records][c.Since]
			for _, r := range c.Ranges {
				in := func(k string) bool { return k >= r.From && (r.To == "" || k < r.To) && strings.HasPrefix(k, r.Prefix) }
				for k, v := range head {
					if w, had := old[k]; in(k) && (!had || v != w) {
						why = append(why, "condition")
					}
				}
				for k := range old {
					if _, has := head[k]; in(k) && !has {
						why = append(why, "condition")
					}
				}
			}
		}
	}
	for _, r := range q.Roots {
		if r.Records == "" {
			rest.Roots = append(rest.Roots, r)
			continue
		}
		h := m.rec(r.Records)
		if r.Create != (h == 0) {
			why = append(why, map[bool]string{true: "conflict", false: "none"}[r.Create])
			continue
		}
		if r.Expect != 0 && r.Expect != h {
			why = append(why, "conflict")
			continue
		}
		recs := m.recs[r.Records][h]
		if r.From != nil {
			if recs = m.recs[r.From.ID][r.From.Generation]; recs == nil {
				why = append(why, "none")
				continue
			}
		}
		recs, ok := df246Batch(recs, r.Batch)
		if !ok {
			why = append(why, "check")
			continue
		}
		if n.recs[r.Records] == nil {
			n.recs[r.Records] = map[uint64]map[string]string{}
		}
		n.recs[r.Records][h+1] = recs
	}
	if len(rest.If)+len(rest.Do)+len(rest.Roots) > 0 {
		why = append(why, n.df204Model.transact(rest)...)
	}
	if len(why) == 0 && !q.DryRun {
		*m = *n
	}
	return why
}

// df246Diff compares every generation of everything with the model, each record by a scan and its counts.
func df246Diff(s *Store, m *df246Model) string {
	if why := df204Diff(s, m.df204Model); why != "" {
		return why
	}
	ids, err := s.Records()
	if err != nil {
		return err.Error()
	}
	if want := slices.Sorted(maps.Keys(m.recs)); !slices.Equal(ids, want) {
		return fmt.Sprintf("collections %v, want %v", ids, want)
	}
	for id, gens := range m.recs {
		have, err := s.RecordsGenerations(id)
		if want := slices.Sorted(maps.Keys(gens)); err != nil || !slices.Equal(have, want) {
			return fmt.Sprintf("%s has generations %d (%v), want %d", id, have, err, want)
		}
		for g, recs := range gens {
			rd, err := s.RecordsOpen(id, g)
			if err != nil {
				return err.Error()
			}
			got := map[string]string{}
			_, err = rd.Scan(RecordsScan{Values: true}, func(r Record) error { got[r.Key] = string(r.Value); return nil })
			rd.Close()
			var kb, vb int64
			for k, v := range recs {
				kb, vb = kb+int64(len(k)), vb+int64(len(v))
			}
			if r := rd.root; err != nil || !maps.Equal(got, recs) || r.Records != int64(len(recs)) || r.KeyBytes != kb || r.ValueBytes != vb {
				return fmt.Sprintf("%s@%d has %d records, want %d; counts %d %d %d (%v)", id, g, len(got), len(recs), r.Records, r.KeyBytes, r.ValueBytes, err)
			}
		}
	}
	return ""
}

func df246Check(t *testing.T, what string, s *Store, m *df246Model) {
	t.Helper()
	if why := df246Diff(s, m); why != "" {
		t.Fatalf("%s: %s", what, why)
	}
	if left, _ := filepath.Glob(filepath.Join(s.root, "journal", "roots-*")); len(left) != 0 || s.vols.txns.open.Load() != 0 || len(s.vols.txns.held) != 0 || len(s.vols.readers) != 0 {
		t.Fatalf("%s: left behind: %v, %d open, %d held, readers %v", what, left, s.vols.txns.open.Load(), len(s.vols.txns.held), s.vols.readers)
	}
	for id, l := range s.vols.recLocks {
		if len(l) != 0 {
			t.Fatalf("%s: %s is locked", what, id)
		}
	}
}

var df246Errors = map[string][]error{"condition": {errTransactionCond}, "conflict": {errVolumeConflict, errRecordsConflict}, "none": {errNoSuchFileTree, errNoSuchVolume, errNoSuchRecords}, "check": {errRecordsCheck}}

func df246Do(t *testing.T, s *Store, m *df246Model, q TransactionRequest) TransactionResult {
	t.Helper()
	why := m.transact(q)
	res, err := s.Transact(context.Background(), q)
	ok := (err == nil) == (len(why) == 0)
	if ok && err != nil {
		ok = slices.ContainsFunc(why, func(w string) bool {
			return slices.ContainsFunc(df246Errors[w], func(e error) bool { return errors.Is(err, e) })
		})
	}
	if !ok {
		b, _ := json.Marshal(q)
		t.Fatalf("%.900s: %v, the model says %q", b, err, why)
	}
	return res
}

func df246Put(k, v string) RecordOp { return RecordOp{Op: "put", Key: k, Value: []byte(v)} }

func df246Sum(v string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(v))) }

func df246Open(t *testing.T, dir string) (*Store, *df246Model) {
	t.Helper()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	return s, newDF246Model()
}

// df246Set makes two collections, a tree, a volume and an object that names them, in one transaction.
func df246Set(t *testing.T, s *Store, m *df246Model) (a, b, tree, vol string) {
	t.Helper()
	a, b, tree, vol = newUUIDv7(), newUUIDv7(), newUUIDv7(), newUUIDv7()
	var ops []RecordOp
	for i := range 300 {
		ops = append(ops, df246Put(fmt.Sprintf("k%04d", i), strings.Repeat(fmt.Sprint(i, " "), 1+i%40)))
	}
	df246Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "1")}, Roots: []TransactionRoot{
		{Records: a, Create: true, Batch: ops}, {Tree: tree, Create: true, Do: []FileTreeOp{df204Put("n", "1")}},
		{Volume: vol, Create: true, Size: df204Size, Write: []TransactionWrite{df204Write(0, "1")}}, {Records: b, Create: true}}})
	return a, b, tree, vol
}

func TestDF246Meaning(t *testing.T) {
	s, m := df246Open(t, t.TempDir())
	a, b, tree, vol := df246Set(t, s, m)
	df246Check(t, "made", s, m)
	if !s.hasFeature(recTxnFeature) || (storeFormat{Features: []string{recTxnFeature}}).unknownFeature() != "" {
		t.Fatal("not fenced, or this build refuses its own feature")
	}
	big := strings.Repeat("0123456789abcdef", 9000)
	// All kinds at once; the numbers are known before, and the answer has them, the commitments and the counts.
	res := df246Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{
		{Records: a, Batch: []RecordOp{df246Put("k0001", "x"), df246Put("big", big), {Op: "delete", Key: "k0299"}, {Op: "delete", Key: "none"}, df246Put("k0000", "0 "),
			{Op: "check", Key: "k0002", If: "present"}, {Op: "delete", Key: "k0007", SHA256: df246Sum(m.recs[a][1]["k0007"])}}, Note: json.RawMessage(`"second"`)},
		{Tree: tree, Expect: 1}, {Volume: vol, Expect: 1}, {Records: b, Expect: 1, Batch: []RecordOp{{Op: "put", Key: "\xff\x00", Value: []byte{0, 1}, If: "absent"}}}}})
	df246Check(t, "mixed", s, m)
	r, err := s.RecordsRootAt(a, 0)
	mustOK(t, err)
	first, err := s.RecordsRootAt(a, 1)
	mustOK(t, err)
	x := res.Roots[0]
	if x.Records != a || x.Generation != 2 || x.Commitment != hex.EncodeToString(r.commit[:]) || *x.Batch != (RecordsChanged{Put: 2, New: 1, Unchanged: 1, Deleted: 2, Absent: 1}) ||
		r.Note != "second" || r.ParentGen != 1 || r.Parent != first.commit || res.Roots[3].Records != b || res.Roots[1].Batch != nil {
		t.Fatalf("%+v %+v", x, r)
	}
	// A generation is the one that a batch alone would have made: the records decide the contents, whatever the way.
	f, err := s.RecordsFork(a, 1, "")
	mustOK(t, err)
	_, err = s.RecordsCommit(f.ID, &RecordBatch{Ops: []RecordOp{df246Put("k0001", "x"), df246Put("big", big), {Op: "delete", Key: "k0299"}, {Op: "delete", Key: "k0007"}}})
	mustOK(t, err)
	if y, err := s.RecordsRootAt(f.ID, 0); err != nil || y.Contents() != r.Contents() {
		t.Fatal("contents differ", err)
	}
	m.recs[f.ID] = map[uint64]map[string]string{1: m.recs[a][1], 2: m.recs[a][2]}
	// From: another collection, by commitment, also as a new one and with a batch over it; an older state of its own keeps the lineage.
	c := newUUIDv7()
	from := func(id string, g uint64) *TransactionFrom {
		r, err := s.RecordsRootAt(id, g)
		mustOK(t, err)
		return &TransactionFrom{ID: id, Generation: g, Commitment: hex.EncodeToString(r.commit[:])}
	}
	df246Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Records: c, Create: true, From: from(a, 1), Batch: []RecordOp{df246Put("own", "1")}}, {Records: b, Expect: 2, From: from(a, 2)}, {Records: a, Expect: 2, From: from(a, 1)}}})
	df246Check(t, "from", s, m)
	rc, _ := s.RecordsRootAt(c, 0)
	rb, _ := s.RecordsRootAt(b, 0)
	ra, _ := s.RecordsRootAt(a, 0)
	if rc.OriginID != a || rc.OriginGen != 1 || rc.Origin != first.commit || rc.ParentGen != 0 || rb.OriginID != a || rb.OriginGen != 2 || rb.Origin != r.commit || rb.ParentGen != 2 ||
		ra.OriginID != "" || ra.ParentGen != 2 || ra.Contents() != first.Contents() || rb.Contents() != r.Contents() {
		t.Fatalf("%+v %+v %+v", ra, rb, rc)
	}
	// Refused as a whole, with nothing left, whichever part is the reason.
	wrong := from(a, 1)
	wrong.Generation = 2
	ok := TransactionRoot{Records: a, Expect: 3, Batch: []RecordOp{df246Put("k", "not to be seen")}}
	obj := []TransactionChange{df204Obj("now", "not to be seen")}
	for i, q := range []TransactionRequest{
		{Roots: []TransactionRoot{ok, {Records: b, Expect: 2}}},
		{Roots: []TransactionRoot{ok, {Records: b, Expect: 7}}},
		{Roots: []TransactionRoot{ok, {Records: b, Create: true}}},
		{Roots: []TransactionRoot{ok, {Records: newUUIDv7(), Expect: 1}}},
		{Roots: []TransactionRoot{ok, {Records: b, Batch: []RecordOp{{Op: "check", Key: "k0001", If: "absent"}}}}},
		{Roots: []TransactionRoot{ok, {Records: b, Batch: []RecordOp{df246Put("z", "1"), {Op: "put", Key: "k0001", Value: []byte{}, SHA256: df246Sum("y")}}}}},
		{Roots: []TransactionRoot{ok, {Tree: tree, Expect: 1}}},
		{Roots: []TransactionRoot{ok, {Records: b, Expect: 3, From: &TransactionFrom{ID: a, Generation: 9}}}},
		{Roots: []TransactionRoot{ok}, If: []TransactionCondition{{Records: b, Generation: 2}}},
		{Roots: []TransactionRoot{ok}, If: []TransactionCondition{{Object: "s3://b/none", Exists: df246Bool(true)}}},
	} {
		q.Do = obj
		if why := m.transact(q); len(why) == 0 {
			t.Fatal(i, "the model takes it")
		}
		if _, err := s.Transact(context.Background(), q); err == nil {
			t.Fatal(i, "taken")
		}
		df246Check(t, fmt.Sprint("refused ", i), s, m)
	}
	for _, q := range []TransactionRequest{
		{Roots: []TransactionRoot{{Records: a, Expect: 3, Commitment: wrong.Commitment}}},
		{Roots: []TransactionRoot{{Records: a, Expect: 3, From: wrong}}},
	} {
		if _, err := s.Transact(context.Background(), q); !errors.Is(err, errRecordsConflict) {
			t.Fatal("another commitment:", err)
		}
	}
	// Forms that mean nothing.
	for i, q := range []TransactionRequest{
		{Roots: []TransactionRoot{{Records: a}, {Records: a}}},
		{Roots: []TransactionRoot{{Records: a, Tree: tree, Expect: 1}}},
		{Roots: []TransactionRoot{{Records: a, Do: []FileTreeOp{df204Put("n", "1")}}}},
		{Roots: []TransactionRoot{{Records: a, Size: 5}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 2, Batch: []RecordOp{df246Put("k", "")}}}},
		{Roots: []TransactionRoot{{Records: a, From: from(b, 1)}}},
		{Roots: []TransactionRoot{{Records: a, Create: true, Expect: 3}}},
		{Roots: []TransactionRoot{{Records: a, Note: json.RawMessage(`{"a":1}`)}}},
		{Roots: []TransactionRoot{{Records: a, Expect: 3, From: from(b, 1), Merge: &TransactionMerge{}}}},
		{Roots: []TransactionRoot{{Records: "x"}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b, Since: 1}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b, Ranges: []RecordsRange{{}}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b, Generation: 3, Check: []RecordOp{{Op: "check", Key: "k", If: "absent"}}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Tree: tree, Generation: 2, Check: []RecordOp{{Op: "check", Key: "k", If: "absent"}}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Object: "s3://b/now", Exists: df246Bool(true), Since: 1}}},
	} {
		if _, err := s.Transact(context.Background(), q); !errors.Is(err, errTransaction) {
			t.Fatalf("form %d: %v", i, err)
		}
	}
	for i, q := range []TransactionRequest{
		{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("k", "1"), df246Put("k", "2")}}}},
		{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{{Op: "add", Key: "k"}}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b, Check: []RecordOp{df246Put("k", "")}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: b, Since: 1, Ranges: []RecordsRange{{From: "b", To: "a"}}}}},
	} {
		if _, err := s.Transact(context.Background(), q); !errors.Is(err, errRecords) {
			t.Fatalf("form of records %d: %v", i, err)
		}
	}
	// A dry run says what would be, and nothing of it is.
	dry, err := s.Transact(context.Background(), TransactionRequest{DryRun: true, Do: obj, Roots: []TransactionRoot{ok}})
	if err != nil || dry.Roots[0].Generation != 4 || dry.Roots[0].Batch.New != 1 {
		t.Fatal(dry, err)
	}
	df246Check(t, "dry run", s, m)
	// What a reader holds stays through retention, with its values.
	old, err := s.RecordsOpen(a, 2)
	mustOK(t, err)
	df246Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("k0003", "3")}}}})
	if n, err := s.RecordsRetain(a, 1); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	delete(m.recs[a], 1)
	delete(m.recs[a], 3)
	df199Settle(t, s)
	if v, ok, err := old.Get("big"); err != nil || !ok || string(v) != big {
		t.Fatal("a held generation lost a value:", err)
	}
	mustOK(t, old.Close())
	df246Check(t, "retained", s, m)
	mustOK(t, s.RecordsDelete(a))
	delete(m.recs, a)
	df199Settle(t, s)
	df246Check(t, "the source is gone, what came from it stays", s, m)
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(err, v.Issues)
	}
}

func df246Bool(b bool) *bool { return &b }

// next makes generations by code: an index follows the generation that its source gets in the same transaction, which has no name yet.
func TestDF246Next(t *testing.T) {
	s, m := df246Open(t, t.TempDir())
	a, b, _, _ := df246Set(t, s, m)
	index := func(at int) func(head *RecordsReader, made []TransactionRooted, sink *volSink) (*RecordsRoot, error) {
		return func(head *RecordsReader, made []TransactionRooted, sink *volSink) (*RecordsRoot, error) {
			src := made[at].reader(s)
			defer src.Close()
			ops := []RecordOp{df246Put("source", fmt.Sprintf("%s@%d %s", made[at].Records, made[at].Generation, made[at].Commitment))}
			_, err := src.Scan(RecordsScan{Values: true}, func(r Record) error {
				ops = append(ops, df246Put("by length/"+fmt.Sprintf("%06d/", len(r.Value))+r.Key, ""))
				return nil
			})
			if err != nil {
				return nil, err
			}
			r := &RecordsRoot{}
			if head == nil || head.root.ID != b {
				return nil, errors.New("not the head")
			}
			p, err := s.recPlan(r.tree, ops)
			if err == nil {
				err = p.apply(s, sink, r)
			}
			return r, err
		}
	}
	for step := range 3 {
		res, err := s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{
			{Records: b, Expect: uint64(1 + step), next: index(1)},
			{Records: a, Batch: []RecordOp{df246Put(fmt.Sprint("new", step), strings.Repeat("n", 2000*step))}}}})
		mustOK(t, err)
		rd, err := s.RecordsOpen(b, 0)
		mustOK(t, err)
		v, ok, err := rd.Get("source")
		if want := fmt.Sprintf("%s@%d %s", a, 2+step, res.Roots[1].Commitment); err != nil || !ok || string(v) != want {
			t.Fatalf("%q %v, want %q", v, err, want)
		}
		if r := rd.Root(); r.Gen != uint64(2+step) || r.ID != b || r.ParentGen != r.Gen-1 || r.Records != int64(302+step) {
			t.Fatalf("%+v", r)
		}
		mustOK(t, rd.Close())
	}
	// The same by a batch over what the index has, of what the source's generation changed; its counts are in the answer.
	head := must2(s.RecordsOpen(a, 0))
	defer head.Close()
	res := must2(s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{
		{Records: b, lastBatch: func(ix *RecordsReader, made []TransactionRooted) (ops []RecordOp, err error) {
			if _, ok, err := ix.Get("source"); err != nil || !ok || ix.root.ID != b {
				return nil, errors.Join(err, errors.New("not the index"))
			}
			ops = []RecordOp{df246Put("source", fmt.Sprintf("%s@%d %s", made[1].Records, made[1].Generation, made[1].Commitment))}
			err = s.recDiffTrees(head.root.tree, made[1].reader(s).root.tree, &RecordsDiffResult{}, func(k string, x, y []byte) error {
				for i, raw := range [][]byte{x, y} {
					if raw != nil {
						v, err := recDecode(raw)
						if err != nil {
							return err
						}
						ops = append(ops, RecordOp{Op: []string{"delete", "put"}[i], Key: fmt.Sprintf("by length/%06d/%s", v.length(), k), If: []string{"present", "absent"}[i]})
					}
				}
				return nil
			})
			return ops, err
		}},
		{Records: a, Expect: 4, Batch: []RecordOp{df246Put("k0000", "another length"), {Op: "delete", Key: "new0"}}}}}))
	if x := res.Roots[0]; x.Generation != 5 || *x.Batch != (RecordsChanged{Put: 2, New: 1, Deleted: 2}) {
		t.Fatalf("%+v", x.Batch)
	}
	whole, _ := df246Batch(nil, nil)
	for k, v := range df243Scan(t, s, a, 5) {
		whole[fmt.Sprintf("by length/%06d/%s", len(v), k)] = ""
	}
	whole["source"] = fmt.Sprintf("%s@5 %s", a, res.Roots[1].Commitment)
	if !maps.Equal(whole, df243Scan(t, s, b, 5)) {
		t.Fatal("the index kept up by changes is not the one of all records")
	}
	// Its error refuses all of the transaction.
	no := errors.New("no")
	_, err := s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("k", "1")}},
		{Records: b, Expect: 5, next: func(*RecordsReader, []TransactionRooted, *volSink) (*RecordsRoot, error) { return nil, no }}}})
	if r, rerr := s.RecordsRootAt(a, 0); !errors.Is(err, no) || rerr != nil || r.Gen != 5 {
		t.Fatal(err, rerr)
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(err, v.Issues)
	}
}

// Random steps against the model: transactions over two kinds of roots and objects, conditions on heads, keys and ranges, batches and
// publications by themselves, removals, maintenance, folds, reopens.
func TestDF246Model(t *testing.T) {
	df144Small(t, 1<<20)
	for _, mode := range []string{"txn", "split"} {
		for seed := range uint64(3) {
			t.Run(fmt.Sprint(mode, seed), func(t *testing.T) {
				t.Setenv("ZEROS3_PUBLICATION", mode)
				rng := rand.New(rand.NewPCG(246, seed))
				dir := filepath.Join(t.TempDir(), "s")
				s, m := df246Open(t, dir)
				_, _, tree, vol := df246Set(t, s, m)
				key := func() string {
					if rng.IntN(9) == 0 {
						return string([]byte{0xff, 0, byte(rng.IntN(5))})
					}
					return fmt.Sprintf("k%04d", rng.IntN(330))
				}
				value := func() string {
					n := []int{0, rng.IntN(60), recInlineMax + rng.IntN(2), rng.IntN(90000)}[rng.IntN(4)]
					return strings.Repeat(fmt.Sprintf("%07d ", rng.IntN(50)), n/8+1)[:n]
				}
				ids := func() []string { return slices.Sorted(maps.Keys(m.recs)) }
				gen := func(id string) uint64 { g := slices.Sorted(maps.Keys(m.recs[id])); return g[rng.IntN(len(g))] }
				ops := func(recs map[string]string, n int, checks bool) (l []RecordOp) {
					seen := map[string]bool{}
					for range n {
						o := RecordOp{Op: []string{"put", "put", "delete", "check"}[rng.IntN(4)], Key: key()}
						if checks {
							o.Op = "check"
						}
						if seen[o.Key] {
							continue
						}
						seen[o.Key] = true
						v, had := recs[o.Key]
						if o.Op == "put" {
							o.Value = []byte(value())
						}
						if o.Op == "check" || rng.IntN(5) == 0 { // nearly always true
							if lie := rng.IntN(60) == 0; had != lie {
								if o.If = "present"; had && rng.IntN(2) == 0 {
									o.If, o.SHA256 = "", df246Sum(v)
								}
							} else {
								o.If = "absent"
							}
						}
						l = append(l, o)
					}
					return l
				}
				for step := range 80 {
					switch n := rng.IntN(20); {
					case n < 12:
						var q TransactionRequest
						l := ids()
						rng.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
						cut := rng.IntN(min(len(l), 3) + 1)
						for _, id := range l[:cut] {
							r := TransactionRoot{Records: id, Expect: m.rec(id)}
							if rng.IntN(15) == 0 {
								r.Expect++
							}
							base := m.recs[id][m.rec(id)]
							if rng.IntN(5) == 0 {
								src := l[rng.IntN(len(l))]
								r.From = &TransactionFrom{ID: src, Generation: gen(src)}
								base = m.recs[src][r.From.Generation]
							} else if rng.IntN(2) == 0 {
								r.Expect = 0
							}
							r.Batch = ops(base, rng.IntN(12), false)
							q.Roots = append(q.Roots, r)
						}
						if rng.IntN(6) == 0 && len(l) < 6 {
							src := l[rng.IntN(len(l))]
							q.Roots = append(q.Roots, TransactionRoot{Records: newUUIDv7(), Create: true, From: &TransactionFrom{ID: src, Generation: gen(src)}})
						}
						for _, id := range l[max(0, cut-1):] { // also on one that changes
							if rng.IntN(3) != 0 {
								continue
							}
							c := TransactionCondition{Records: id}
							switch rng.IntN(3) {
							case 0:
								c.Generation = m.rec(id)
							case 1:
								c.Check = ops(m.recs[id][m.rec(id)], 1+rng.IntN(4), true)
							default:
								c.Since = gen(id)
								for range 1 + rng.IntN(2) {
									a, b := key(), key()
									r := RecordsRange{From: min(a, b), To: max(a, b) + "\x00"}
									if rng.IntN(3) == 0 {
										r = RecordsRange{Prefix: fmt.Sprintf("k%03d", rng.IntN(35))}
									}
									c.Ranges = append(c.Ranges, r)
								}
							}
							q.If = append(q.If, c)
						}
						if rng.IntN(3) == 0 {
							q.Roots = append(q.Roots, TransactionRoot{Tree: tree, Expect: m.head("tree/" + tree), Do: []FileTreeOp{df204Put("n", value())}})
						}
						if rng.IntN(3) == 0 {
							q.Roots = append(q.Roots, TransactionRoot{Volume: vol, Expect: m.head("volume/" + vol), Write: []TransactionWrite{df204Write(int64(rng.IntN(5000)), fmt.Sprint("v", step))}})
						}
						if rng.IntN(2) == 0 || len(q.Roots) == 0 {
							q.Do = append(q.Do, df204Obj(fmt.Sprint("k", rng.IntN(4)), value()))
						}
						rng.Shuffle(len(q.Roots), func(i, j int) { q.Roots[i], q.Roots[j] = q.Roots[j], q.Roots[i] })
						df246Do(t, s, m, q)
					case n < 15: // a batch by itself, as ever
						id := ids()[rng.IntN(len(m.recs))]
						h := m.rec(id)
						l := ops(m.recs[id][h], 1+rng.IntN(9), false)
						want, ok := df246Batch(m.recs[id][h], l)
						res, err := s.RecordsCommit(id, &RecordBatch{Ops: l})
						if (err == nil) != ok || err != nil && !errors.Is(err, errRecordsCheck) {
							t.Fatal(err, ok)
						}
						if ok && res.Committed {
							m.recs[id][h+1] = want
						} else if ok && !maps.Equal(want, m.recs[id][h]) {
							t.Fatal("not committed")
						}
					case n < 17: // removals
						id := ids()[rng.IntN(len(m.recs))]
						if h := m.rec(id); rng.IntN(4) == 0 && len(m.recs) > 2 {
							mustOK(t, s.RecordsDelete(id))
							delete(m.recs, id)
						} else {
							keep := 1 + rng.IntN(3)
							mustOK2(s.RecordsRetain(id, keep))
							g := slices.Sorted(maps.Keys(m.recs[id]))
							for _, x := range g[:max(0, len(g)-keep)] {
								delete(m.recs[id], x)
							}
							if m.rec(id) != h {
								t.Fatal("the head went")
							}
						}
					case n < 18:
						df199Settle(t, s)
					case n < 19:
						s.maintPruneHistory(0)
						mustOK(t, s.nsConsolidate(true))
						rep, err := s.maintainJournalSeal(1)
						if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
							t.Fatal(err, rep.Fold)
						}
					default:
						mustOK(t, s.Close())
						s = df163Open(t, dir)
						df246Check(t, fmt.Sprint("reopened at ", step), s, m)
					}
				}
				df246Check(t, "at the end", s, m)
				df199Settle(t, s)
				res, err := s.Verify(true)
				if err != nil || !res.OK() {
					t.Fatal(err, res.Issues)
				}
				mustOK(t, s.Close())
				shared, err := OpenStoreShared(dir)
				mustOK(t, err)
				df246Check(t, "read-only", shared, m)
				if _, err := shared.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: ids()[0]}}}); err == nil {
					t.Fatal("a read-only store took a transaction")
				}
				mustOK(t, shared.Close())
				mustOK2(unsealJournalStore(dir))
				s = df163Open(t, dir)
				df246Check(t, "a journal of single changes", s, m)
				if s.hasFeature(recTxnFeature) {
					t.Fatal("still fenced")
				}
			})
		}
	}
}

const df246KillEnv = "ZEROS3_DF246_KILL"

// SIGKILL at every step: afterwards there is all of the transaction or nothing, whoever opens first, and work goes on.
func TestDF246Killed(t *testing.T) {
	df144Small(t, 1<<20)
	big := strings.Repeat("a value that is cut into chunks ", 4000)
	request := func(a, b, tree, vol, fresh string) TransactionRequest {
		return TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, If: []TransactionCondition{{Records: a, Check: []RecordOp{{Op: "check", Key: "k0100", If: "present"}}}},
			Roots: []TransactionRoot{{Records: a, Expect: 1, Batch: []RecordOp{df246Put("k0005", "2"), df246Put("big", big), {Op: "delete", Key: "k0006"}}},
				{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}},
				{Records: b, Expect: 1, Batch: []RecordOp{df246Put("2", "")}}, {Records: fresh, Create: true, From: &TransactionFrom{ID: a, Generation: 1}}}}
	}
	if v := os.Getenv(df246KillEnv); v != "" {
		x := strings.Fields(v)
		s, err := OpenStore(x[0])
		mustOK(t, err)
		testHook = func(p string) {
			if p == x[1] {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		_, err = s.Transact(context.Background(), request(x[2], x[3], x[4], x[5], x[6]))
		t.Fatalf("missed the cut: %v", err)
	}
	type cut struct {
		point, mode string
		applied     bool
	}
	var cuts []cut
	for _, mode := range []string{"txn", "split"} {
		for _, p := range []string{hookRootTxnStaged, hookTransactionPlanned} {
			cuts = append(cuts, cut{p, mode, false})
		}
		for _, p := range []string{hookAfterJournalSync, hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced} {
			cuts = append(cuts, cut{p, mode, true})
		}
	}
	cuts = append(cuts, cut{hookTxnUnitDurable, "txn", true}, cut{hookAfterApplyBeforeResponse, "txn", true})
	for _, c := range cuts {
		t.Run(c.mode+"-"+c.point, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "s")
			s, m := df246Open(t, dir)
			a, b, tree, vol := df246Set(t, s, m)
			fresh := newUUIDv7()
			mustOK(t, s.Close())
			child := exec.Command(os.Args[0], "-test.run=^TestDF246Killed$")
			child.Env = append(os.Environ(), fmt.Sprintf("%s=%s %s %s %s %s %s %s", df246KillEnv, dir, c.point, a, b, tree, vol, fresh), "ZEROS3_PUBLICATION="+c.mode)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL: %v\n%s", err, out)
			}
			before := m.clone()
			if c.applied {
				if why := m.transact(request(a, b, tree, vol, fresh)); len(why) > 0 {
					t.Fatal(why)
				}
			}
			// A read-only open shows a whole state, or says that it cannot.
			if ro, err := OpenStoreShared(dir); err == nil {
				want := m
				if c.point == hookTxnUnitDurable { // in a unit only, and not acknowledged
					want = before
				}
				if left, _ := os.ReadDir(ro.rootDir(recordKind, fresh)); want.recs[fresh] == nil && len(left) == 0 {
					want = want.clone() // the directory of a collection that never was
					if _, err := os.Stat(ro.rootDir(recordKind, fresh)); err == nil {
						if _, err := ro.RecordsGenerations(fresh); !errors.Is(err, errNoSuchRecords) {
							t.Fatal(err)
						}
						os.Remove(ro.rootDir(recordKind, fresh))
					}
				}
				if why := df246Diff(ro, want); why != "" {
					t.Fatal("read-only:", why)
				}
				mustOK(t, ro.Close())
			} else if !errors.Is(err, errStoreDegraded) || !c.applied || c.point == hookRootTxnInstalled || c.point == hookRootTxnSynced {
				t.Fatal(err)
			}
			for i := range 2 {
				s = df163Open(t, dir)
				df246Check(t, fmt.Sprint("opened ", i), s, m)
				mustOK(t, s.Close())
			}
			s = df163Open(t, dir)
			df246Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "on")}, Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("on", "1")}}, {Records: b}, {Tree: tree, Expect: m.head("tree/" + tree)}}})
			df199Settle(t, s)
			df246Check(t, "going on", s, m)
			v, err := s.Verify(true)
			if err != nil || !v.OK() {
				t.Fatal(err, v.Issues)
			}
		})
	}
}

// What recovery finds of collections beside an intent that is there again: any of the files missing or torn, a generation or a
// collection removed since, another root in the place.
func TestDF246Recovery(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df246Open(t, dir)
	a, b, tree, _ := df246Set(t, s, m)
	fresh := newUUIDv7()
	var intent string
	var kept []byte
	testHook = func(p string) {
		if p == hookRootTxnSynced {
			intent = mustGlob(t, filepath.Join(dir, "journal", "roots-*"))[0]
			kept, _ = os.ReadFile(intent)
		}
	}
	defer func() { testHook = nil }()
	df246Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("k0001", "2")}},
		{Records: b, Batch: []RecordOp{df246Put("2", "2")}}, {Records: fresh, Create: true}, {Tree: tree, Expect: 1}}})
	testHook = nil
	mustOK(t, s.Close())
	from, roots, err := parseRootIntent(kept)
	if err != nil || len(roots) != 4 || !bytes.Equal(encodeRootIntent(from, roots), kept) {
		t.Fatal(len(roots), err)
	}
	uuid := func(id string) []byte { b, _ := hex.DecodeString(strings.ReplaceAll(id, "-", "")); return b }
	for _, r := range roots { // the journal's row, byte for byte: a format
		x := r.txnRow()
		if want := append(append(append([]byte{3}, uuid(r.id)...), byte(r.gen)), r.commit[:]...); r.kind == recordKind && !bytes.Equal(x.append(nil), want) {
			t.Fatalf("row %x, want %x", x.append(nil), want)
		}
	}
	image := func(fn func(root string)) string {
		c := filepath.Join(t.TempDir(), "s")
		mustOK(t, os.CopyFS(c, os.DirFS(dir)))
		mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), kept, 0o644))
		fn(c)
		return c
	}
	file := func(c string, r *bundleRoot) string { return (&Store{root: c}).rootPath(r.kind, r.id, r.gen) }
	for i := range 16 {
		c := image(func(c string) {
			for j, r := range roots {
				if i>>j&1 == 1 {
					mustOK(t, os.Remove(file(c, r)))
				}
			}
			if i == 0 {
				mustOK(t, os.Truncate(file(c, roots[0]), 40))
			}
		})
		if _, err := OpenStoreShared(c); !errors.Is(err, errStoreDegraded) {
			t.Fatal("a read-only open of a part:", i, err)
		}
		s := df163Open(t, c)
		df246Check(t, fmt.Sprint("files ", i), s, m)
		mustOK(t, s.Close())
	}
	c := image(func(c string) {
		intent := filepath.Join(c, "journal", filepath.Base(intent))
		mustOK(t, os.Remove(intent))
		s := df163Open(t, c)
		mustOK2(s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: a}}}))
		mustOK(t, s.RecordsDeleteGeneration(a, 2))
		mustOK(t, s.RecordsDelete(b))
		mustOK(t, s.Close())
		mustOK(t, os.WriteFile(intent, kept, 0o644))
	})
	s = df163Open(t, c)
	if g, err := s.RecordsGenerations(a); err != nil || !slices.Equal(g, []uint64{1, 3}) {
		t.Fatal(g, err)
	}
	if _, err := s.RecordsGenerations(b); !errors.Is(err, errNoSuchRecords) {
		t.Fatal("a removed collection is back:", err)
	}
	mustOK(t, s.Close())
	for name, fn := range map[string]func(c string){
		"another generation": func(c string) {
			r := roots[slices.IndexFunc(roots, func(r *bundleRoot) bool { return r.id == a })]
			x := *r.rec
			x.Note = "another"
			x.seal()
			mustOK(t, os.WriteFile(file(c, r), x.raw, 0o644))
		},
		"some of": func(c string) {
			mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), encodeRootIntent(from, roots[:2]), 0o644))
		},
		"damaged": func(c string) {
			b := bytes.Clone(kept)
			b[len(b)/2] ^= 1
			mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), b, 0o644))
		},
	} {
		if _, err := OpenStore(image(fn)); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	// A failure of the decision's write that leaves the outcome open stops the collections until the next open.
	s = df163Open(t, dir)
	testHook = func(p string) {
		if p == hookTransactionPlanned {
			s.journal.poison(errors.New("the disk went away"))
		}
	}
	_, err = s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("x", "")}}}})
	testHook = nil
	if err == nil {
		t.Fatal("no error")
	}
	if _, err := s.RecordsCommit(a, &RecordBatch{Ops: []RecordOp{df246Put("x", "")}}); err == nil {
		t.Fatal("a collection in doubt took a batch")
	}
	s.Close()
	s = df163Open(t, dir)
	df246Check(t, "opened again", s, m)
}

// Conditions on keys and ranges are asked again in the queue if another batch came between: they hold or fail by the head there. The
// condition's collection stays writable until then, and waits only for the decision.
func TestDF246Conditions(t *testing.T) {
	s, m := df246Open(t, t.TempDir())
	a, b, _, _ := df246Set(t, s, m)
	commit := func(ops ...RecordOp) {
		h := m.rec(a)
		mustOK2(s.RecordsCommit(a, &RecordBatch{Ops: ops}))
		m.recs[a][h+1], _ = df246Batch(m.recs[a][h], ops)
	}
	for i, x := range []struct {
		cond    TransactionCondition
		between RecordOp
		holds   bool
	}{
		{TransactionCondition{Check: []RecordOp{{Op: "check", Key: "k0010", If: "present"}}}, df246Put("k0011", "x"), true},
		{TransactionCondition{Check: []RecordOp{{Op: "check", Key: "k0010", If: "present"}}}, RecordOp{Op: "delete", Key: "k0010"}, false},
		{TransactionCondition{Since: 1, Ranges: []RecordsRange{{From: "k0100", To: "k0200"}}}, df246Put("k0200", "x"), true},
		{TransactionCondition{Since: 1, Ranges: []RecordsRange{{From: "k0100", To: "k0200"}}}, df246Put("k01000", "a phantom"), false},
		{TransactionCondition{Since: 5, Ranges: []RecordsRange{{Prefix: "k02"}, {Prefix: "q"}}}, df246Put("r", "x"), true},
		{TransactionCondition{Since: 5, Ranges: []RecordsRange{{Prefix: "k02"}, {Prefix: "q"}}}, df246Put("q", "x"), false},
		{TransactionCondition{Since: 7, Ranges: []RecordsRange{{}}}, df246Put("zz", "x"), false},
		{TransactionCondition{Generation: 8}, df246Put("zz", "y"), false},
	} {
		x.cond.Records = a
		done := false
		testHook = func(p string) {
			if p == hookRootTxnStaged && !done { // after the first look, before the queue
				done = true
				commit(x.between)
			}
		}
		h := m.rec(b)
		_, err := s.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{x.cond}, Roots: []TransactionRoot{{Records: b, Expect: h, Batch: []RecordOp{df246Put(fmt.Sprint(i), "1")}}}})
		testHook = nil
		if x.holds != (err == nil) || err != nil && !errors.Is(err, errTransactionCond) || !done {
			t.Fatalf("%d: %v", i, err)
		}
		if err == nil {
			m.recs[b][h+1], _ = df246Batch(m.recs[b][h], []RecordOp{df246Put(fmt.Sprint(i), "1")})
		}
		df246Check(t, fmt.Sprint("condition ", i), s, m)
	}
	// In the queue the head stays: a batch of the condition's collection waits for the decision.
	var wg sync.WaitGroup
	var over, early atomic.Bool
	testHook = func(p string) {
		if p == hookTransactionPlanned {
			wg.Go(func() {
				mustOK2(s.RecordsCommit(a, &RecordBatch{Ops: []RecordOp{df246Put("k0000", "later")}}))
				early.Store(!over.Load())
			})
			time.Sleep(50 * time.Millisecond)
		}
		if p == hookRootTxnDecided {
			over.Store(true)
		}
	}
	mustOK2(s.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{{Records: a, Check: []RecordOp{{Op: "check", Key: "k0000", SHA256: df246Sum(m.recs[a][m.rec(a)]["k0000"])}}}}, Roots: []TransactionRoot{{Records: b}}}))
	wg.Wait()
	testHook = nil
	if early.Load() {
		t.Fatal("the condition's collection changed before the decision")
	}
	// The generation that since names stays readable while the transaction runs.
	testHook = func(p string) {
		if p == hookRootTxnStaged {
			if err := s.RecordsDeleteGeneration(a, 2); !errors.Is(err, errVolumeBusy) {
				t.Errorf("removed under a condition: %v", err)
			}
		}
	}
	_, err := s.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{{Records: a, Since: 2, Ranges: []RecordsRange{{Prefix: "nothing"}}}}, Roots: []TransactionRoot{{Records: b}}})
	testHook = nil
	mustOK(t, err)
	// A request that waits for a collection's lock ends with its context.
	unlock := s.recLock(b)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	_, err = s.Transact(ctx, TransactionRequest{Roots: []TransactionRoot{{Records: b}}})
	cancel()
	unlock()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

// recChangedIn against a comparison of all records, on maps of several levels and with ranges of every size.
func TestDF246ChangedIn(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(246, 9))
	r, err := s.RecordsCreate("")
	mustOK(t, err)
	gens := []map[string]string{nil, {}}
	for g := range 14 {
		n := []int{3000, 1, 5, 400, 1, 2, 2999, 1, 30, 2, 1, 1, 600, 3}[g]
		var ops []RecordOp
		seen := map[string]bool{}
		for range n {
			k := fmt.Sprintf("%05d", rng.IntN(20000))
			if seen[k] {
				continue
			}
			seen[k] = true
			if g%3 == 2 {
				ops = append(ops, RecordOp{Op: "delete", Key: k})
			} else {
				ops = append(ops, df246Put(k, strings.Repeat("v", rng.IntN(70))))
			}
		}
		res, err := s.RecordsCommit(r.ID, &RecordBatch{Ops: ops})
		mustOK(t, err)
		next, _ := df246Batch(gens[len(gens)-1], ops)
		if gens = append(gens, next); !res.Committed {
			t.Fatal("no generation")
		}
	}
	root := make([]volRef, len(gens))
	for g := 1; g < len(gens); g++ {
		x, err := s.RecordsRootAt(r.ID, uint64(g))
		mustOK(t, err)
		root[g] = x.tree
	}
	yes := 0
	for range 1500 {
		a, b := 1+rng.IntN(len(gens)-1), 1+rng.IntN(len(gens)-1)
		var l []RecordsRange
		for range 1 + rng.IntN(3) {
			x := rng.IntN(20000)
			q := RecordsRange{From: fmt.Sprintf("%05d", x), To: fmt.Sprintf("%05d", x+1+rng.IntN([]int{2, 50, 3000}[rng.IntN(3)]))}
			switch rng.IntN(8) {
			case 0:
				q.To = ""
			case 1:
				q = RecordsRange{Prefix: strconv.Itoa(rng.IntN(20))}
			}
			l = append(l, q)
		}
		want := ""
		for _, k := range append(slices.Collect(maps.Keys(gens[a])), slices.Collect(maps.Keys(gens[b]))...) {
			v, x := gens[a][k]
			w, y := gens[b][k]
			if (x != y || v != w) && (want == "" || k < want) && slices.ContainsFunc(l, func(r RecordsRange) bool {
				return k >= r.From && (r.To == "" || k < r.To) && strings.HasPrefix(k, r.Prefix)
			}) {
				want = k
			}
		}
		got, changed, err := s.recChangedIn(root[a], root[b], l)
		if err != nil || changed != (want != "") || got != want {
			t.Fatalf("%d to %d in %v: %q %v %v, want %q", a, b, l, got, changed, err, want)
		}
		yes += b2i(changed)
	}
	if yes < 200 || yes > 1400 {
		t.Fatal(yes, "of 1500 changed: the cases do not tell")
	}
}

// Two collections, a tree and an object always say the same round, whoever looks at one instant, beside batches by themselves,
// retention and maintenance; a counter that transactions from many clients add to by a condition on its value loses no addition.
func TestDF246Beside(t *testing.T) {
	s, m := df246Open(t, t.TempDir())
	a, b, tree, _ := df246Set(t, s, m)
	side, err := s.RecordsCreate("")
	mustOK(t, err)
	mustOK2(s.RecordsCommit(b, &RecordBatch{Ops: []RecordOp{df246Put("sum", "0")}}))
	const rounds, clients, adds = 40, 3, 12
	errs := make(chan error, 99)
	stop := make(chan bool)
	var work, bg sync.WaitGroup
	get := func(id, key string, gen uint64) (string, uint64, error) {
		rd, err := s.RecordsOpen(id, gen)
		if err != nil {
			return "", 0, err
		}
		defer rd.Close()
		v, _, err := rd.Get(key)
		return string(v), rd.root.Gen, err
	}
	work.Go(func() {
		for i := range rounds {
			r := fmt.Sprint(i + 1)
			h, err := s.FileTreeRootAt(tree, 0)
			if err == nil {
				_, err = s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("round", r)}},
					{Tree: tree, Expect: h.Gen, Do: []FileTreeOp{df204Put("round", r)}}, {Records: side.ID, Batch: []RecordOp{df246Put("round", r)}}}})
			}
			if err != nil {
				errs <- err
				return
			}
		}
	})
	for c := range clients {
		work.Go(func() {
			for i := 0; i < adds; {
				v, g, err := get(b, "sum", 0)
				n, _ := strconv.Atoi(v)
				if err == nil {
					_, err = s.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{{Records: b, Since: g, Ranges: []RecordsRange{{From: "sum", To: "sum\x00"}}}},
						Roots: []TransactionRoot{{Records: b, Batch: []RecordOp{df246Put("sum", fmt.Sprint(n+1)), df246Put(fmt.Sprint("log", c, "/", i), "")}}}})
				}
				if err == nil {
					i++
				} else if !errors.Is(err, errTransactionCond) && !errors.Is(err, errNoSuchRecords) { // the generation read was retained away
					errs <- err
					return
				}
			}
		})
	}
	bg.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			_, err := s.RecordsCommit(side.ID, &RecordBatch{Ops: []RecordOp{df246Put("alone", fmt.Sprint(i))}})
			_, err2 := s.RecordsRetain(b, 3)
			if _, err3 := s.maintainOnline(context.Background(), b4Opts()); errors.Join(err, err2, err3) != nil {
				errs <- errors.Join(err, err2, err3)
				return
			}
		}
	})
	looks := 0
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			s.vols.mu.Lock() // one instant of all names
			x, err1 := s.RecordsRootAt(a, 0)
			y, err2 := s.RecordsRootAt(side.ID, 0)
			z, err3 := s.FileTreeRootAt(tree, 0)
			s.vols.mu.Unlock()
			if err := errors.Join(err1, err2, err3); err != nil {
				errs <- err
				return
			}
			v, _, err1 := get(a, "round", x.Gen)
			w, _, err2 := get(side.ID, "round", y.Gen)
			st, err3 := df204Tree(s, tree, z.Gen)
			if err := errors.Join(err1, err2, err3); err != nil || v != w || st.files["round"] != v {
				errs <- fmt.Errorf("round %q, %q and %q: %v", v, w, st.files["round"], err)
				return
			}
			looks++
		}
	})
	work.Wait()
	close(stop)
	bg.Wait()
	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
	if v, _, err := get(b, "sum", 0); err != nil || v != fmt.Sprint(clients*adds) || looks < 10 {
		t.Fatal(v, err, looks)
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(err, v.Issues)
	}
}

// Over HTTP: repeated requests, lost answers, refusals, versions, owners, going back; and the command on an offline store.
func TestDF246Requests(t *testing.T) {
	l := newDF146Lab(t)
	a, tree := newUUIDv7(), newUUIDv7()
	make1 := fmt.Sprintf(`{"transaction_version":3,"do":[{"put":"s3://b/now","text":"1"}],"roots":[{"records":%q,"create":true,"note":"one","batch":[{"op":"put","key":"k","value":"1"},{"op":"put","key_base64":"/wA=","value_base64":"AAE="}]},{"tree":%q,"create":true}]}`, a, tree)
	next := fmt.Sprintf(`{"transaction_version":3,"if":[{"records":%q,"check":[{"op":"check","key":"k","if_sha256":%q}]},{"records":%q,"since":1,"ranges":[{"prefix":"k"},{"from_base64":"/w=="}]}],"roots":[{"records":%q,"batch":[{"op":"put","key":"k","value":"2","if":"present"}]}]}`, a, df246Sum("1"), a, a)
	id, id2 := newUUIDv7(), newUUIDv7()
	first := l.txn(id, make1)
	l.want("first", first, 200, operationApplied)
	second := l.txn(id2, next)
	l.want("second", second, 200, operationApplied)
	again := func(what string) {
		t.Helper()
		for id, x := range map[string][2]string{id: {make1, first.body}, id2: {next, second.body}} {
			r := l.txn(id, x[0])
			l.want(what, r, 200, operationReplayed)
			if r.body != strings.Replace(x[1], `"applied"`, `"replayed"`, 1) {
				t.Fatalf("%s: %s, want %s", what, r.body, x[1])
			}
		}
		if g, err := l.srv.store.RecordsGenerations(a); err != nil || len(g) != 2 {
			t.Fatal(g, err)
		}
	}
	again("at once")
	l.reopen()
	again("reopened")
	l.checkpointed()
	again("read from the journal")
	for i, x := range []struct {
		body, code string
		status     int
	}{
		{next, "PreconditionFailed", 412},
		{fmt.Sprintf(`{"transaction_version":3,"roots":[{"records":%q,"expect":1}]}`, a), "RecordsConflict", 409},
		{fmt.Sprintf(`{"transaction_version":3,"roots":[{"records":%q,"batch":[{"op":"put","key":"k","value":"2","if":"absent"}]}]}`, a), "RecordsConditionFailed", 412},
		{fmt.Sprintf(`{"transaction_version":3,"roots":[{"records":%q}]}`, newUUIDv7()), "NoSuchRecords", 404},
		{fmt.Sprintf(`{"transaction_version":2,"roots":[{"records":%q}]}`, a), "InvalidArgument", 400},
		{fmt.Sprintf(`{"transaction_version":3,"roots":[{"records":%q,"batch":[{"op":"put","key":"","value":"2"}]}]}`, a), "InvalidArgument", 400},
		{fmt.Sprintf(`{"transaction_version":3,"roots":[{"records":%q,"batch":[{"op":"put","key":"k","value":"2","unless":"y"}]}]}`, a), "InvalidArgument", 400},
	} {
		r := l.txn(newUUIDv7(), x.body)
		if r.code != x.status || !strings.Contains(r.body, `"`+x.code+`"`) {
			t.Fatalf("%d: %d %s, want %d %s", i, r.code, r.body, x.status, x.code)
		}
	}
	// The answer is lost twice: the client asks again, and the batch is carried out once.
	f := &df146Lossy{h: l.srv}
	f.set(func(r *http.Request) bool { return r.URL.Path == zeros3TransactionPath && f.sent[r.URL.Path] < 3 })
	l.ts.Config.Handler = f
	old := peerRetryDelay
	peerRetryDelay = time.Millisecond
	defer func() { peerRetryDelay = old }()
	cfg := syncClientConfig{Endpoint: l.ts.URL, Region: l.signer.region, Creds: Credentials{AccessKeyID: l.signer.accessKey, SecretAccessKey: l.signer.secretKey}}
	res, err := postTransaction(cfg, &TransactionRequest{Roots: []TransactionRoot{{Records: a, Batch: []RecordOp{df246Put("k", "3")}}}}, "")
	if err != nil || res.Operation != operationReplayed || res.Roots[0].Generation != 3 || res.Roots[0].Batch.Put != 1 {
		t.Fatal(res, err)
	}
	s := l.srv.store
	resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, zeros3RecordsPrefix+"revert?gen=1&id="+a, nil, nil)
	r, err := s.RecordsRootAt(a, 0)
	one, err1 := s.RecordsRootAt(a, 1)
	if resp.StatusCode != 200 || err != nil || err1 != nil || r.Gen != 4 || r.Contents() != one.Contents() {
		t.Fatal(resp.StatusCode, err, err1, r)
	}
	// An owner's address reaches the owner's collections only, and what is made there is the owner's.
	other, err := s.RecordsCreate("")
	mustOK(t, err)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"records:" + a}})
	cfg.Endpoint += zeros3OwnerPrefix + "o"
	for x, want := range map[string]int{a: 200, other.ID: 404} {
		if _, err := df239Call(cfg, http.MethodPost, zeros3RecordsPrefix+"revert", url.Values{"id": {x}, "gen": {"1"}}, nil, nil); (err == nil) != (want == 200) {
			t.Fatal("going back below an owner's prefix:", x == a, err)
		}
	}
	made := newUUIDv7()
	_, err = postTransaction(cfg, &TransactionRequest{If: []TransactionCondition{{Records: a, Check: []RecordOp{{Op: "check", Key: "k", If: "present"}}}},
		Roots: []TransactionRoot{{Records: made, Create: true, From: &TransactionFrom{ID: a, Generation: 1}}, {Records: a}}}, "")
	if err != nil || s.ownerOf("records", made) == nil {
		t.Fatal("an owner's transaction:", err)
	}
	for i, q := range []TransactionRequest{
		{Roots: []TransactionRoot{{Records: other.ID}}},
		{Roots: []TransactionRoot{{Records: other.ID, Create: true}}},
		{Roots: []TransactionRoot{{Records: a, Expect: 6, From: &TransactionFrom{ID: other.ID, Generation: 1}}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: other.ID, Generation: 1}}},
		{Roots: []TransactionRoot{{Records: a}}, If: []TransactionCondition{{Records: other.ID, Check: []RecordOp{{Op: "check", Key: "k", If: "absent"}}}}},
	} {
		_, err := postTransaction(cfg, &q, "")
		var no *peerRefusal
		if !errors.As(err, &no) || no.code != "NoSuchRecords" {
			t.Fatalf("owner, request %d: %v", i, err)
		}
	}
	if g, err := s.RecordsGenerations(other.ID); err != nil || len(g) != 1 {
		t.Fatal(g, err)
	}
	// Made by a transaction for the owner, of a source that the store alone gives: the owner of the source.
	local := newUUIDv7()
	mustOK2(s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Records: local, Create: true, From: &TransactionFrom{ID: a, Generation: 1}}}}))
	if s.ownerOf("records", local) == nil {
		t.Fatal("a collection made from an owner's has none")
	}
	mustOK(t, s.RecordsDelete(local))
	if !s.owners.gone[ownKey{"records", local}] {
		t.Fatal("the owner's row of a removed collection stays")
	}
}

// A release of objects, a tree and two collections is prepared in a stage (section 16zx3) and decided at once; it is refused if somebody else
// changed a target meanwhile, checked down to the values, and leaves nothing of its own.
func TestDF246Stage(t *testing.T) {
	l := newDF206Lab(t, "b")
	s := l.s
	tree := must2(s.FileTreeCreate()).Tree
	var ids [2]string
	for i := range ids {
		ids[i] = must2(s.RecordsCreate("")).ID
		must2(s.RecordsCommit(ids[i], &RecordBatch{Ops: []RecordOp{df246Put("k", "old"), df246Put("big", strings.Repeat("old ", 20000))}}))
	}
	value := func(id string) string {
		rd := must2(s.RecordsOpen(id, 0))
		defer rd.Close()
		v, _, err := rd.Get("k")
		mustOK(t, err)
		return string(v)
	}
	prepare := func(text string) (id string, forks [2]string) {
		id = l.create("s3://b")
		for i := range ids {
			r := l.do(StageRequest{Op: "root", Stage: id, Root: &StageRoot{Kind: "records", Target: ids[i]}})
			forks[i] = r.Roots[len(r.Roots)-1].Staged
			if again := l.do(StageRequest{Op: "root", Stage: id, Root: &StageRoot{Kind: "records", Target: ids[i]}}); again.Roots[len(again.Roots)-1].Staged != forks[i] {
				t.Fatal("forked twice")
			}
			for _, v := range []string{"on the way", text} { // as many batches as it takes
				must2(s.RecordsCommit(forks[i], &RecordBatch{Ops: []RecordOp{df246Put("k", v)}}))
			}
		}
		fork := l.do(StageRequest{Op: "root", Stage: id, Root: &StageRoot{Kind: "tree", Target: tree}}).Roots[2].Staged
		_, _, err := df199Batch(s, fork, df204Put("n", text))
		mustOK(t, err)
		l.put(stagePrefix+id, "b/now", text)
		return id, forks
	}
	id, _ := prepare("new")
	if value(ids[0]) != "old" {
		t.Fatal("seen before the commit")
	}
	c := l.do(StageRequest{Op: "check", Stage: id})
	if !c.Ready || c.Verified < 80000 {
		t.Fatalf("%+v", c)
	}
	done := l.do(StageRequest{Op: "commit", Stage: id, Prepared: c.Prepared})
	if len(done.Commit.Roots) != 3 || value(ids[0]) != "new" || value(ids[1]) != "new" || must2(s.RecordsRootAt(ids[0], 0)).Gen != 3 || must2(df204Tree(s, tree, 0)).files["n"] != "new" {
		t.Fatalf("%+v", done.Commit)
	}
	id, forks := prepare("lost")
	must2(s.RecordsCommit(ids[1], &RecordBatch{Ops: []RecordOp{df246Put("k", "somebody else")}}))
	if r := l.do(StageRequest{Op: "check", Stage: id}); r.Ready || len(r.Conflicts) != 1 {
		t.Fatalf("%+v", r)
	}
	l.refused(StageRequest{Op: "commit", Stage: id}, "PreconditionFailed")
	if value(ids[0]) != "new" || value(ids[1]) != "somebody else" {
		t.Fatal("a refused release changed a collection")
	}
	l.do(StageRequest{Op: "discard", Stage: id})
	if all := must2(s.Records()); len(all) != 2 || slices.Contains(all, forks[0]) || slices.Contains(all, forks[1]) {
		t.Fatal("left:", all)
	}
	l.reopen()
	v, err := l.s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(err, v.Issues)
	}
}

func TestDF246CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "s")
	run := func(want int, args ...string) string {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, args...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out
	}
	var root struct{ ID string }
	mustOK(t, json.Unmarshal([]byte(run(0, "records", "create", "-store", dir)), &root))
	ix := newUUIDv7()
	file := filepath.Join(t.TempDir(), "q.json")
	mustOK(t, os.WriteFile(file, fmt.Appendf(nil, `{"transaction_version":3,"roots":[{"records":%q,"expect":1,"batch":[{"op":"put","key":"k","value":"v"}]},{"records":%q,"create":true,"batch":[{"op":"put","key":"v","value":"k"}]}]}`, root.ID, ix), 0o644))
	run(0, "transaction", "-store", dir, "-dry-run", file)
	var res TransactionResult
	mustOK(t, json.Unmarshal([]byte(run(0, "transaction", "-store", dir, file)), &res))
	run(1, "transaction", "-store", dir, file) // the head is 2
	run(1, "transaction", "-store", dir, "-operation-id", newUUIDv7(), file)
	run(1, "transaction", "-store", filepath.Join(dir, "none"), file)
	if got := run(0, "records", "get", "-store", dir, ix, "v"); got != "k" || len(res.Roots) != 2 || res.Roots[1].Records != ix {
		t.Fatal(got, res)
	}
	run(0, "records", "put", "-store", dir, root.ID, "k", "w")
	run(1, "records", "revert", "-store", dir, root.ID, "-gen", "9")
	run(1, "records", "revert", "-store", dir, root.ID, "-gen", "2", "-expect", "2")
	run(0, "records", "revert", "-store", dir, root.ID, "-gen", "2", "-note", "back")
	if got := run(0, "records", "get", "-store", dir, root.ID, "k"); got != "v" {
		t.Fatal(got)
	}
	run(0, "verify", "-deep", dir)
}

// FuzzDF246Decode: an intent and a part of the journal with collections are refused or come back the same.
func FuzzDF246Decode(f *testing.F) {
	r := &RecordsRoot{ID: "0190a0a0-0000-7000-8000-000000000001", Gen: 1, Created: time.Unix(1, 0).UTC(), Note: "n"}
	r.seal()
	b := &bundleRoot{recordKind, r.ID, 1, r.commit, nil, nil, r}
	f.Add(encodeRootIntent(77, []*bundleRoot{b}))
	w := transactionWriter{}
	w.addRoot(b.txnRow())
	f.Add(w.bodies[0])
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 32 { // with a digest that fits, so that what is behind it is read
			sum := sha256.Sum256(b[:len(b)-32])
			b = append(b[:len(b)-32:len(b)-32], sum[:]...)
		}
		if end, roots, err := parseRootIntent(b); err == nil && !bytes.Equal(encodeRootIntent(end, roots), b) {
			if x := encodeRootIntent(end, roots); len(x) > len(b) { // a longer form of a number may have been read
				t.Fatal("another intent")
			}
		}
		rows := transactionRows{r: binaryManifestReader{rest: b}}
		var row transactionRow
		for {
			ok, err := rows.next(&row)
			if err != nil || !ok {
				break
			}
			if row.op == transactionRowRoot && (row.root.kind < 1 || row.root.kind > 3 || row.root.gen == 0) {
				t.Fatal("an impossible root")
			}
		}
	})
}

// An application over the kinds: measurements and an index by value as collections, the files that they were read from as a tree, a
// pointer as an object, a disk image with the run's number. Each run is one transaction. Captures taken meanwhile are always of one run; an archive of
// all carries every run to another store, where the same transactions go on.
func TestDF246Workflow(t *testing.T) {
	s, m := df246Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(246, 3))
	rows, index, tree, vol := newUUIDv7(), newUUIDv7(), newUUIDv7(), newUUIDv7()
	data := map[string]int{} // station/day: value
	run := func(s *Store, n int) {
		t.Helper()
		var ops, ix []RecordOp
		var file strings.Builder
		for range 40 {
			k := fmt.Sprintf("st%02d/day%03d", rng.IntN(12), rng.IntN(60))
			if slices.ContainsFunc(ops, func(o RecordOp) bool { return o.Key == k }) {
				continue
			}
			v := rng.IntN(1000)
			fmt.Fprintf(&file, "%s,%d\n", k, v)
			ops = append(ops, df246Put(k, fmt.Sprintf(`{"value":%d,"run":%d}`, v, n)))
			if old, had := data[k]; had && old == v {
				continue
			} else if had {
				ix = append(ix, RecordOp{Op: "delete", Key: fmt.Sprintf("%04d/%s", old, k), If: "present"})
			}
			ix = append(ix, RecordOp{Op: "put", Key: fmt.Sprintf("%04d/%s", v, k), Value: []byte{}, If: "absent"})
			data[k] = v
		}
		q := TransactionRequest{Do: []TransactionChange{df204Obj("current", fmt.Sprintf(`{"rows":"%s@%d","run":%d}`, rows, n, n))}, Roots: []TransactionRoot{
			{Records: rows, Batch: ops}, {Records: index, Batch: ix}, {Tree: tree, Expect: uint64(n - 1), Do: []FileTreeOp{df204Put(fmt.Sprintf("run%03d.csv", n), file.String())}},
			{Volume: vol, Expect: uint64(n - 1), Write: []TransactionWrite{df204Write(0, fmt.Sprintf("%08d", n))}}}}
		if n == 1 {
			for i := range q.Roots {
				q.Roots[i].Create, q.Roots[i].Expect = true, 0
			}
			q.Roots[3].Size = df204Size
		} else {
			q.Roots[1].Expect = uint64(n - 1)
		}
		df246Do(t, s, m, q)
	}
	run(s, 1)
	series := newUUIDv7()
	take := func(first bool) (*CaptureResult, error) {
		r := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7()}
		if first {
			r.New, r.Name, r.Members = true, "study", []CaptureMember{{Name: "rows", Kind: "records", ID: rows}, {Name: "index", Kind: "records", ID: index},
				{Name: "files", Kind: "tree", ID: tree}, {Name: "disk", Kind: "volume", ID: vol}, {Name: "objects", Kind: "snapshot", Bucket: "b"}}
		}
		return s.CaptureTake(r, nil)
	}
	caps := []*CaptureResult{must2(take(true))}
	stop, done := make(chan bool), make(chan error, 1)
	go func() {
		for {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			c, err := take(false)
			if err != nil {
				done <- err
				return
			}
			caps = append(caps, c)
		}
	}()
	for n := range 24 {
		run(s, n+2)
	}
	close(stop)
	mustOK(t, <-done)
	seen := map[uint64]bool{}
	for _, c := range caps {
		n := c.Members[0].Generation
		seen[n] = true
		for _, x := range c.Members[:4] {
			if x.Generation != n {
				t.Fatalf("capture %d is of more than one run: %+v", c.Generation, c.Members)
			}
		}
	}
	t.Logf("%d captures of %d runs", len(caps), len(seen))
	// The index says what the rows say, at every run.
	for g := range m.recs[rows] {
		want := map[string]string{}
		for k, v := range m.recs[rows][g] {
			var x struct{ Value int }
			mustOK(t, json.Unmarshal([]byte(v), &x))
			want[fmt.Sprintf("%04d/%s", x.Value, k)] = ""
		}
		if !maps.Equal(want, m.recs[index][g]) {
			t.Fatal("the index of run", g)
		}
	}
	file := filepath.Join(t.TempDir(), "all.zsa")
	f := must2(os.Create(file))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, []string{"s3://b"})), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	dest := filepath.Join(t.TempDir(), "d")
	must2(importArchiveFiles(dest, []string{file}, nil))
	d := df163Open(t, dest)
	for g, recs := range m.recs[rows] {
		if must2(d.RecordsRootAt(rows, g)).commit != must2(s.RecordsRootAt(rows, g)).commit || !maps.Equal(df243Scan(t, d, rows, g), recs) ||
			!maps.Equal(df243Scan(t, d, index, g), m.recs[index][g]) {
			t.Fatal("run", g, "in the other store")
		}
	}
	for _, c := range caps {
		if v := must2(d.CaptureVerify(series, c.Generation)); len(v.Missing) > 0 {
			t.Fatalf("%+v", v)
		}
	}
	h := uint64(25)
	res := must2(d.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{{Records: rows, Since: 3, Ranges: []RecordsRange{{Prefix: "st99"}}}},
		Roots: []TransactionRoot{{Records: rows, Expect: h, Batch: []RecordOp{df246Put("st99/day000", "1")}}, {Records: index, Expect: h, From: &TransactionFrom{ID: index, Generation: 1}}}}))
	if res.Roots[0].Generation != h+1 || must2(d.RecordsRootAt(index, 0)).Contents() != must2(s.RecordsRootAt(index, 1)).Contents() {
		t.Fatal(res.Roots)
	}
}
