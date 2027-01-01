package main

// DF204: transactions that publish generations of trees and volumes (section 16zx). The oracle is a state machine that this file
// keeps itself, written from the documentation: which generations every root has, what is in each, byte for byte, and what objects hold.
// It knows nothing of intents, frames or renames.

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const df204Size = 64 << 10 // of a volume, unless resized

// df204State is what one generation holds: files, or a volume's bytes.
type df204State struct {
	files map[string]string
	bytes []byte
}

func (a df204State) equal(b df204State) bool {
	return maps.Equal(a.files, b.files) && bytes.Equal(a.bytes, b.bytes)
}

// df204Model: roots by "tree/ID" or "volume/ID", with their retained generations.
type df204Model struct {
	roots map[string]map[uint64]df204State
	objs  map[string]string
}

func newDF204Model() *df204Model {
	return &df204Model{map[string]map[uint64]df204State{}, map[string]string{}}
}

func (m *df204Model) clone() *df204Model {
	c := newDF204Model()
	c.objs = maps.Clone(m.objs)
	for k, g := range m.roots {
		c.roots[k] = maps.Clone(g)
	}
	return c
}

func (m *df204Model) head(k string) uint64 {
	h := uint64(0)
	for g := range m.roots[k] {
		h = max(h, g)
	}
	return h
}

func df204Name(tree, volume string) string {
	if tree != "" {
		return "tree/" + tree
	}
	return "volume/" + volume
}

// transact is the meaning of a transaction: nothing, or every reason to refuse it, and then nothing changed.
func (m *df204Model) transact(q TransactionRequest) (why []string) {
	n := m.clone()
	no := func(r string) { why = append(why, r) }
	for _, c := range q.If {
		if c.Tree+c.Volume != "" {
			k := df204Name(c.Tree, c.Volume)
			if len(m.roots[k]) == 0 {
				no("none")
			} else if m.head(k) != c.Generation {
				no("condition")
			}
		} else if _, ok := m.objs[strings.TrimPrefix(c.Object, "s3://b/")]; ok != *c.Exists {
			no("condition")
		}
	}
	for _, r := range q.Roots {
		k := df204Name(r.Tree, r.Volume)
		var st df204State
		switch head := m.head(k); {
		case r.Create && head != 0:
			no("conflict")
			continue
		case r.Create:
			st = df204State{files: map[string]string{}, bytes: make([]byte, r.Size)}
			if r.Tree != "" {
				st.bytes = nil
			} else {
				st.files = nil
			}
		case head == 0:
			no("none")
			continue
		case head != r.Expect:
			no("conflict")
			continue
		default:
			st = df204State{maps.Clone(m.roots[k][head].files), bytes.Clone(m.roots[k][head].bytes)}
		}
		if r.From != nil {
			src := df204Name(r.From.ID, "")
			if r.Volume != "" {
				src = df204Name("", r.From.ID)
			}
			x, ok := m.roots[src][r.From.Generation]
			if !ok {
				no("none")
				continue
			}
			st = x
		}
		for _, op := range r.Do {
			switch op.Op {
			case "put":
				st.files[op.Path] = *op.Text
			case "remove":
				if _, ok := st.files[op.Path]; !ok {
					no("path")
				}
				delete(st.files, op.Path)
			}
		}
		if r.Size > 0 {
			st.bytes = append(st.bytes[:min(len(st.bytes), int(r.Size))], make([]byte, max(0, int(r.Size)-len(st.bytes)))...)
		}
		for _, w := range r.Write {
			at := w.Offset
			for _, x := range w.Ranges {
				at += int64(copy(st.bytes[at:], x.Data))
			}
		}
		if n.roots[k] == nil {
			n.roots[k] = map[uint64]df204State{}
		}
		n.roots[k][m.head(k)+1] = st
	}
	for _, c := range q.Do {
		if c.Put != "" {
			n.objs[strings.TrimPrefix(c.Put, "s3://b/")] = *c.Text
		} else {
			delete(n.objs, strings.TrimPrefix(c.Delete, "s3://b/"))
		}
	}
	if len(why) == 0 {
		*m = *n
	}
	return why
}

func df204Tree(s *Store, id string, gen uint64) (st df204State, err error) {
	r, err := s.FileTreeOpenReader(id, gen)
	if err != nil {
		return st, err
	}
	defer r.Close()
	st.files = map[string]string{}
	err = r.Walk("", func(i FileTreeInfo) error {
		if i.IsDir() {
			return nil
		}
		f, err := r.Open(i.Path)
		if err != nil {
			return err
		}
		b := make([]byte, i.Size)
		if _, err := f.ReadAt(b, 0); err != nil && i.Size > 0 && err.Error() != "EOF" {
			return err
		}
		st.files[i.Path] = string(b)
		return nil
	})
	return st, err
}

func df204Volume(s *Store, id string, gen uint64) (st df204State, err error) {
	r, err := s.VolumeOpenReader(id, gen)
	if err != nil {
		return st, err
	}
	defer r.Close()
	st.bytes = make([]byte, r.Size())
	_, err = r.ReadAt(st.bytes, 0)
	return st, err
}

func df204Read(s *Store, name string, gen uint64) (df204State, error) {
	if id, ok := strings.CutPrefix(name, "tree/"); ok {
		return df204Tree(s, id, gen)
	}
	return df204Volume(s, strings.TrimPrefix(name, "volume/"), gen)
}

// df204Diff compares the store with the model: every generation of every root, no others, and every object.
func df204Diff(s *Store, m *df204Model) string {
	have := map[string][]uint64{}
	for _, k := range []*rootKind{fileTreeKind, volumeKind} {
		ids, err := s.rootIDs(k)
		if err != nil {
			return err.Error()
		}
		for _, id := range ids {
			if have[k.name()+"/"+id], err = s.rootGenerations(k, id); err != nil {
				return err.Error()
			}
		}
	}
	for n, gens := range have {
		if m.roots[n] == nil {
			return n + " should not be there"
		}
		if want := slices.Sorted(maps.Keys(m.roots[n])); !slices.Equal(gens, want) {
			return fmt.Sprintf("%s has generations %d, want %d", n, gens, want)
		}
		for _, g := range gens {
			if st, err := df204Read(s, n, g); err != nil || !st.equal(m.roots[n][g]) {
				return fmt.Sprintf("%s generation %d holds something else (%v)", n, g, err)
			}
		}
	}
	for n := range m.roots {
		if len(m.roots[n]) > 0 && have[n] == nil {
			return n + " is missing"
		}
	}
	page, err := s.ListObjectsV2("b", "", "", "", 1000)
	if err != nil {
		return err.Error()
	}
	if len(page.contents) != len(m.objs) {
		return fmt.Sprintf("%d objects, want %d", len(page.contents), len(m.objs))
	}
	for k, v := range m.objs {
		if b, err := df204Object(s, k); err != nil || b != v {
			return fmt.Sprintf("object %s is %q (%v), want %q", k, b, err, v)
		}
	}
	return ""
}

func df204Object(s *Store, key string) (string, error) {
	_, man, err := s.HeadObject("b", key)
	if err != nil {
		return "", err
	}
	b, err := s.manifestBytes(man)
	return string(b), err
}

func df204Check(t *testing.T, what string, s *Store, m *df204Model) {
	t.Helper()
	if why := df204Diff(s, m); why != "" {
		t.Fatalf("%s: %s", what, why)
	}
	if left, _ := filepath.Glob(filepath.Join(s.root, "journal", "roots-*")); len(left) != 0 || s.vols.txns.open.Load() != 0 || len(s.vols.txns.held) != 0 {
		t.Fatalf("%s: left behind: %v, %d open, %d held", what, left, s.vols.txns.open.Load(), len(s.vols.txns.held))
	}
}

var df204Errors = map[string][]error{"condition": {errPreconditionFailed}, "conflict": {errVolumeConflict}, "none": {errNoSuchFileTree, errNoSuchVolume}, "path": {fs.ErrNotExist}}

func df204Do(t *testing.T, s *Store, m *df204Model, q TransactionRequest) TransactionResult {
	t.Helper()
	why := m.transact(q)
	res, err := s.Transact(context.Background(), q)
	ok := (err == nil) == (len(why) == 0)
	if ok && err != nil {
		ok = slices.ContainsFunc(why, func(w string) bool {
			return slices.ContainsFunc(df204Errors[w], func(e error) bool { return errors.Is(err, e) })
		})
	}
	if !ok {
		b, _ := json.Marshal(q)
		t.Fatalf("%.600s: %v, the model says %q", b, err, why)
	}
	return res
}

func df204Put(path, text string) FileTreeOp { return FileTreeOp{Op: "put", Path: path, Text: &text} }
func df204Obj(key, text string) TransactionChange {
	return TransactionChange{Put: "s3://b/" + key, Text: &text}
}
func df204Write(at int64, b string) TransactionWrite {
	return TransactionWrite{Offset: at, Ranges: []RootRange{{Data: []byte(b)}}}
}

func df204Open(t *testing.T, dir string) (*Store, *df204Model) {
	t.Helper()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	return s, newDF204Model()
}

// df204Pair makes a tree and a volume in one transaction, with an object that names both.
func df204Pair(t *testing.T, s *Store, m *df204Model) (tree, vol string) {
	t.Helper()
	tree, vol = newUUIDv7(), newUUIDv7()
	df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "1")},
		Roots: []TransactionRoot{{Tree: tree, Create: true, Do: []FileTreeOp{df204Put("n", "1"), df204Put("keep", strings.Repeat("k", 9000))}},
			{Volume: vol, Create: true, Size: df204Size, Write: []TransactionWrite{df204Write(0, "1"), df204Write(20000, strings.Repeat("v", 5000))}}}})
	return tree, vol
}

func TestDF204Meaning(t *testing.T) {
	s, m := df204Open(t, t.TempDir())
	tree, vol := df204Pair(t, s, m)
	df204Check(t, "made", s, m)
	// A generation follows also where nothing changes, so that its number is known before.
	res := df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")},
		Roots: []TransactionRoot{{Volume: vol, Expect: 1, Note: json.RawMessage(`{"for": "2"}`)}, {Tree: tree, Expect: 1}}})
	df204Check(t, "unchanged content", s, m)
	if len(res.Roots) != 2 || res.Roots[0].Volume != vol || res.Roots[0].Generation != 2 || res.Roots[1].Tree != tree {
		t.Fatalf("%+v", res.Roots)
	}
	v, err := s.VolumeRootAt(vol, 0)
	mustOK(t, err)
	r, err := s.FileTreeRootAt(tree, 0)
	mustOK(t, err)
	if string(v.Note) != `{"for":"2"}` || hex.EncodeToString(v.commit[:]) != res.Roots[0].Commitment || hex.EncodeToString(r.commit[:]) != res.Roots[1].Commitment || r.ParentGen != 1 {
		t.Fatalf("%+v %+v", v, r)
	}

	// Next generations are prepared under IDs of their own, looked at there, and published.
	fork, err := s.VolumeFork(vol, 0)
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(fork.Volume, 0)
	mustOK(t, err)
	mustOK2(w.WriteAt([]byte("staged"), 40000))
	staged, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	tfork, err := s.FileTreeFork(tree, 0)
	mustOK(t, err)
	_, _, err = df199Batch(s, tfork.Tree, df204Put("staged", "too"), df204Put("n", "3"))
	mustOK(t, err)
	image := bytes.Clone(m.roots["volume/"+vol][2].bytes)
	m.roots["volume/"+fork.Volume] = map[uint64]df204State{1: {bytes: bytes.Clone(image)}}
	copy(image[40000:], "staged")
	m.roots["volume/"+fork.Volume][2] = df204State{bytes: image}
	files := maps.Clone(m.roots["tree/"+tree][2].files)
	m.roots["tree/"+tfork.Tree] = map[uint64]df204State{1: {files: maps.Clone(files)}}
	files["staged"], files["n"] = "too", "3"
	m.roots["tree/"+tfork.Tree][2] = df204State{files: files}
	df204Check(t, "staged", s, m)
	publish := TransactionRequest{Do: []TransactionChange{df204Obj("now", "3")}, If: []TransactionCondition{{Tree: tfork.Tree, Generation: 2}},
		Roots: []TransactionRoot{{Tree: tree, Expect: 2, Commitment: hex.EncodeToString(r.commit[:]), From: &TransactionFrom{ID: tfork.Tree, Generation: 2}},
			{Volume: vol, Expect: 2, From: &TransactionFrom{ID: fork.Volume, Generation: 2, Commitment: hex.EncodeToString(staged.commit[:])}}}}
	size := func() (n int64) {
		c := s.captureVolumes(nil)
		return int64(len(c.roots))
	}
	at := size()
	df204Do(t, s, m, publish)
	df204Check(t, "published", s, m)
	if v, err = s.VolumeRootAt(vol, 0); err != nil || v.OriginVol != fork.Volume || v.tree != staged.tree || v.ParentGen != 2 || size() != at+2 {
		t.Fatalf("%+v %v", v, err)
	}
	// What it was made from may go, and an older state can come back.
	mustOK(t, s.VolumeDelete(fork.Volume))
	mustOK(t, s.FileTreeDelete(tfork.Tree))
	delete(m.roots, "volume/"+fork.Volume)
	delete(m.roots, "tree/"+tfork.Tree)
	df199Settle(t, s)
	df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "1")},
		Roots: []TransactionRoot{{Tree: tree, Expect: 3, From: &TransactionFrom{ID: tree, Generation: 1}}, {Volume: vol, Expect: 3, From: &TransactionFrom{ID: vol, Generation: 1}}}})
	df204Check(t, "back", s, m)
	again := newUUIDv7()
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Volume: again, Create: true, From: &TransactionFrom{ID: vol, Generation: 3}}, {Volume: vol, Expect: 4, Size: 2 * df204Size}}})
	df204Check(t, "a copy, and a larger volume", s, m)

	// Refusals change nothing at all, whichever participant they are about.
	good := []TransactionRoot{{Tree: tree, Expect: 4, Do: []FileTreeOp{df204Put("n", "bad")}}, {Volume: vol, Expect: 5, Write: []TransactionWrite{df204Write(0, "bad")}}}
	change := func(fn func(q *TransactionRequest)) TransactionRequest {
		q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "bad")}, Roots: slices.Clone(good)}
		fn(&q)
		return q
	}
	yes := true
	for i, q := range []TransactionRequest{
		change(func(q *TransactionRequest) { q.Roots[0].Expect = 3 }),
		change(func(q *TransactionRequest) { q.Roots[1].Expect = 6 }),
		change(func(q *TransactionRequest) { q.If = []TransactionCondition{{Volume: again, Generation: 2}} }),
		change(func(q *TransactionRequest) { q.If = []TransactionCondition{{Object: "s3://b/none", Exists: &yes}} }),
		change(func(q *TransactionRequest) {
			q.Roots = append(q.Roots, TransactionRoot{Volume: again, Create: true, Size: 1})
		}),
		change(func(q *TransactionRequest) { q.Roots = append(q.Roots, TransactionRoot{Tree: newUUIDv7(), Expect: 1}) }),
		change(func(q *TransactionRequest) {
			q.Roots[0].Do = append(q.Roots[0].Do, FileTreeOp{Op: "remove", Path: "none"})
		}),
		change(func(q *TransactionRequest) {
			q.Roots = append(q.Roots, TransactionRoot{Tree: newUUIDv7(), Create: true, From: &TransactionFrom{ID: tree, Generation: 9}})
		}),
	} {
		end := s.journal.end.Load()
		df204Do(t, s, m, q)
		df204Check(t, fmt.Sprint("refusal ", i), s, m)
		if s.journal.end.Load() != end {
			t.Fatal("a refused transaction is in the journal")
		}
	}
	q := change(func(*TransactionRequest) {})
	q.DryRun = true
	if res, err := s.Transact(context.Background(), q); err != nil || res.Transaction != "" || res.Written != 1 || len(res.Roots) != 2 {
		t.Fatal(res, err)
	}
	df204Check(t, "dry run", s, m)
	for i, bad := range []func(q *TransactionRequest){
		func(q *TransactionRequest) { q.Roots[1] = q.Roots[0] },
		func(q *TransactionRequest) { q.Roots[0].Create = true },
		func(q *TransactionRequest) { q.Roots[0].Expect = 0 },
		func(q *TransactionRequest) { q.Roots[0].Volume = vol },
		func(q *TransactionRequest) { q.Roots[0].Size = 5 },
		func(q *TransactionRequest) { q.Roots[1].Do = []FileTreeOp{{}} },
		func(q *TransactionRequest) { q.Roots[0].From = &TransactionFrom{ID: tree, Generation: 1} },
		func(q *TransactionRequest) {
			q.Roots[0].Do = []FileTreeOp{{Op: "write", Path: "x", File: "/etc/passwd"}}
		},
		func(q *TransactionRequest) { q.Roots[0].Commitment = "beef" },
		func(q *TransactionRequest) { q.Roots[1].Write[0].Offset = -1 },
		func(q *TransactionRequest) { q.Roots[0].Tree = newOwnerID() },
		func(q *TransactionRequest) { q.If = []TransactionCondition{{Tree: tree}} },
		func(q *TransactionRequest) { q.If = []TransactionCondition{{Tree: tree, Generation: 4, Exists: &yes}} },
		func(q *TransactionRequest) {
			q.If = []TransactionCondition{{Object: "s3://b/now", Exists: &yes, Generation: 4}}
		},
		func(q *TransactionRequest) { q.Roots = make([]TransactionRoot, rootTxnMax+1) },
	} {
		q := change(func(q *TransactionRequest) { q.Roots[1].Write = slices.Clone(q.Roots[1].Write) })
		bad(&q)
		if _, err := s.Transact(context.Background(), q); !errors.Is(err, errTransaction) {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	for i, x := range []struct {
		q    TransactionRequest
		want error
	}{
		{change(func(q *TransactionRequest) { q.Roots[1].Commitment = strings.Repeat("ab", 32) }), errVolumeConflict},
		{change(func(q *TransactionRequest) {
			q.Roots[1].Write, q.Roots[1].From = nil, &TransactionFrom{ID: again, Generation: 1, Commitment: strings.Repeat("ab", 32)}
		}), errVolumeConflict},
		{change(func(q *TransactionRequest) { q.Roots[1].Write = []TransactionWrite{df204Write(2*df204Size-1, "xx")} }), errVolumeRange},
		{change(func(q *TransactionRequest) {
			q.Roots[0].Do = []FileTreeOp{{Op: "write", Path: "x", Chunks: []FileTreePiece{{SHA256: strings.Repeat("ab", 32), Length: 9}}}}
		}), errFileTreeChunk},
		{change(func(q *TransactionRequest) { q.Do = []TransactionChange{{Move: "s3://b/none", To: "s3://b/x"}} }), errNoSuchKey},
	} {
		x.q.Roots = append(x.q.Roots, TransactionRoot{Tree: newUUIDv7(), Create: true})
		if _, err := s.Transact(context.Background(), x.q); !errors.Is(err, x.want) {
			t.Fatalf("%d: %v, want %v", i, err, x.want)
		}
		if left := mustGlob(t, filepath.Join(s.root, "tmp", "*")); len(left) > 0 {
			t.Fatal("staged files are left:", left)
		}
		df204Check(t, fmt.Sprint("refused ", i), s, m)
	}
	// What a generation is made from stays until that is published, and an ID with any generation is not new.
	source := newUUIDv7()
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Tree: source, Create: true}}})
	testHook = func(p string) {
		if p == hookTransactionPlanned {
			if err := s.FileTreeDelete(source); !errors.Is(err, errVolumeBusy) {
				t.Error("the source went:", err)
			}
		}
	}
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Tree: newUUIDv7(), Create: true, From: &TransactionFrom{ID: source, Generation: 1}}}})
	testHook = nil
	mustOK(t, s.VolumeDeleteGeneration(vol, 1))
	delete(m.roots["volume/"+vol], 1)
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1}}})
	df204Check(t, "not new", s, m)
	// A volume in use by a session takes part since DF228 (TestDF228Session); refused there as anywhere, it changes nothing.
	// Then flushed edits that nobody published, which from would lose.
	h := df179Session(t, s, vol)
	if _, err := s.Transact(context.Background(), change(func(q *TransactionRequest) { q.Roots[1].Expect = 4 })); !errors.Is(err, errVolumeConflict) {
		t.Fatal("a volume in use:", err)
	}
	_, _, err = s.volHandles.close(h)
	mustOK(t, err)
	df204Check(t, "a session closed", s, m)
	img := t.TempDir()
	sess, err := s.VolumeOpenSession(vol, 0, [16]byte{1})
	mustOK(t, err)
	mustOK2(sess.WriteAt([]byte("flushed"), 0))
	mustOK(t, sess.Flush())
	mustOK(t, os.CopyFS(filepath.Join(img, "s"), os.DirFS(s.root)))
	mustOK(t, sess.Close())
	c, err := OpenStore(filepath.Join(img, "s"))
	mustOK(t, err)
	defer c.Close()
	_, err = c.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Volume: vol, Expect: 5, From: &TransactionFrom{ID: vol, Generation: 2}}}})
	if !errors.Is(err, errVolumeConflict) || !strings.Contains(err.Error(), "flushed") {
		t.Fatal("flushed edits:", err)
	}
	more := TransactionRequest{Do: []TransactionChange{df204Obj("x", "y")}, Roots: []TransactionRoot{{Volume: vol, Expect: 5, Write: []TransactionWrite{df204Write(100, "more")}}}}
	more.If = []TransactionCondition{{Object: "s3://b/none", Exists: &yes}}
	if _, err := c.Transact(context.Background(), more); !errors.Is(err, errPreconditionFailed) { // after all was staged: the edits are still in the log
		t.Fatal(err)
	}
	more.If = nil
	mustOK2(c.Transact(context.Background(), more))
	st, err := df204Volume(c, vol, 0)
	if err != nil || string(st.bytes[:7]) != "flushed" || string(st.bytes[100:104]) != "more" {
		t.Fatal("flushed edits are part of the next generation", err)
	}
	if logs := mustGlob(t, filepath.Join(c.volDir(vol), "00*"+volLogExt)); len(logs) > 0 {
		t.Fatal("the log is still there", logs)
	}
}

// Random transactions, single publications, deletions, collections, seals, folds and reopens against the model.
func TestDF204Model(t *testing.T) {
	df144Small(t, 1<<20)
	for _, mode := range []string{"txn", "split"} {
		for seed := range uint64(3) {
			t.Run(fmt.Sprint(mode, seed), func(t *testing.T) {
				t.Setenv("ZEROS3_PUBLICATION", mode)
				rng := rand.New(rand.NewPCG(204, seed))
				dir := filepath.Join(t.TempDir(), "s")
				s, m := df204Open(t, dir)
				names := func() []string { return slices.Sorted(maps.Keys(m.roots)) }
				word := func() string { return strings.Repeat(string(rune('a'+rng.IntN(26))), 1+rng.IntN(6000)) }
				root := func(k string) (r TransactionRoot) {
					kind, id, _ := strings.Cut(k, "/")
					if r.Expect = m.head(k); rng.IntN(12) == 0 {
						r.Expect += uint64(rng.IntN(2))*2 - 1
						r.Expect = max(r.Expect, 1)
					}
					var from []string
					for _, n := range names() {
						if strings.HasPrefix(n, kind) {
							from = append(from, n)
						}
					}
					if kind == "tree" {
						r.Tree = id
						for range 1 + rng.IntN(3) {
							r.Do = append(r.Do, df204Put(fmt.Sprint("f", rng.IntN(9)), word()))
						}
						if rng.IntN(6) == 0 {
							r.Do = append(r.Do, FileTreeOp{Op: "remove", Path: fmt.Sprint("f", rng.IntN(9))})
						}
					} else {
						r.Volume = id
						for range rng.IntN(3) {
							r.Write = append(r.Write, df204Write(int64(rng.IntN(df204Size-6000)), word()))
						}
					}
					if src := from[rng.IntN(len(from))]; rng.IntN(4) == 0 {
						r.Do, r.Write = nil, nil
						g := slices.Sorted(maps.Keys(m.roots[src]))
						r.From = &TransactionFrom{ID: src[len(kind)+1:], Generation: g[rng.IntN(len(g))]}
					}
					return r
				}
				for step := range 90 {
					switch n := rng.IntN(20); {
					case n < 2 || len(m.roots) < 3:
						r := TransactionRoot{Create: true}
						if rng.IntN(2) == 0 {
							r.Tree = newUUIDv7()
						} else {
							r.Volume, r.Size = newUUIDv7(), df204Size
						}
						df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{r}})
					case n < 13:
						all := names()
						rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
						q := TransactionRequest{}
						for _, k := range all[:rng.IntN(min(len(all), 4)+1)] {
							q.Roots = append(q.Roots, root(k))
						}
						for range rng.IntN(3) {
							q.Do = append(q.Do, df204Obj(fmt.Sprint("k", rng.IntN(6), "-", len(q.Do)), word()))
						}
						if k := fmt.Sprint("k", rng.IntN(6), "-9"); rng.IntN(3) == 0 || len(q.Do)+len(q.Roots) == 0 {
							q.Do = append(q.Do, TransactionChange{Delete: "s3://b/" + k})
						}
						if k := all[len(all)-1]; rng.IntN(4) == 0 {
							c := TransactionCondition{Generation: max(1, m.head(k)-uint64(rng.IntN(2)))}
							if kind, id, _ := strings.Cut(k, "/"); kind == "tree" {
								c.Tree = id
							} else {
								c.Volume = id
							}
							q.If = append(q.If, c)
						}
						df204Do(t, s, m, q)
					case n < 15: // one root by itself, as ever
						k := names()[rng.IntN(len(m.roots))]
						h, text := m.head(k), word()
						if id, ok := strings.CutPrefix(k, "tree/"); ok {
							_, _, err := df199Batch(s, id, df204Put("alone", text))
							mustOK(t, err)
							st := df204State{files: maps.Clone(m.roots[k][h].files)}
							if st.files["alone"] = text; m.roots[k][h].files["alone"] != text {
								m.roots[k][h+1] = st
							} else {
								m.roots[k][s.mustHead(t, fileTreeKind, id)] = st
							}
						} else {
							w, err := s.VolumeOpenWriter(k[7:], h)
							mustOK(t, err)
							mustOK2(w.WriteAt([]byte(text), 100))
							mustOK2(w.CommitNote(nil))
							mustOK(t, w.Close())
							st := df204State{bytes: bytes.Clone(m.roots[k][h].bytes)}
							copy(st.bytes[100:], text)
							m.roots[k][h+1] = st
						}
					case n < 17: // removals
						k := names()[rng.IntN(len(m.roots))]
						kind, id := fileTreeKind, k[5:]
						if k[0] == 'v' {
							kind, id = volumeKind, k[7:]
						}
						if gens := slices.Sorted(maps.Keys(m.roots[k])); rng.IntN(3) == 0 {
							mustOK(t, s.removeRoots(kind, id, gens, true))
							delete(m.roots, k)
						} else {
							for _, g := range gens[:len(gens)-1] {
								mustOK(t, s.removeRoots(kind, id, []uint64{g}, false))
								delete(m.roots[k], g)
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
						df204Check(t, fmt.Sprint("reopened at ", step), s, m)
					}
				}
				df204Check(t, "at the end", s, m)
				df199Settle(t, s)
				res, err := s.Verify(true)
				if err != nil || !res.OK() {
					t.Fatal(err, res.Issues)
				}
				mustOK(t, s.Close())
				shared, err := OpenStoreShared(dir)
				mustOK(t, err)
				df204Check(t, "read-only", shared, m)
				mustOK(t, shared.Close())
				_, err = unsealJournalStore(dir)
				mustOK(t, err)
				s = df163Open(t, dir)
				df204Check(t, "a journal of single changes", s, m)
				if s.hasFeature(rootTxnFeature) {
					t.Fatal("still fenced")
				}
			})
		}
	}
}

func (s *Store) mustHead(t *testing.T, k *rootKind, id string) uint64 {
	r, err := s.typedRoot(k, id, 0)
	mustOK(t, err)
	return r.gen
}

const df204KillEnv = "ZEROS3_DF204_KILL"

// SIGKILL at every step: afterwards there is all of the transaction or nothing, whoever opens first, and work goes on.
func TestDF204Killed(t *testing.T) {
	df144Small(t, 1<<20)
	request := func(tree, vol, fresh string) TransactionRequest {
		return TransactionRequest{Do: []TransactionChange{df204Obj("now", "2"), {Delete: "s3://b/old"}},
			Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}},
				{Tree: fresh, Create: true, Do: []FileTreeOp{df204Put("n", "2")}}}}
	}
	if v := os.Getenv(df204KillEnv); v != "" {
		x := strings.Fields(v)
		s, err := OpenStore(x[0])
		mustOK(t, err)
		testHook = func(p string) {
			if p == x[1] {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		_, err = s.Transact(context.Background(), request(x[2], x[3], x[4]))
		t.Fatalf("missed the cut: %v", err)
	}
	type cut struct {
		point, mode string
		applied     bool
	}
	var cuts []cut
	for _, mode := range []string{"txn", "split"} {
		for _, p := range []string{hookVolumeBlocksStored, hookRootTxnStaged, hookTransactionPlanned} {
			cuts = append(cuts, cut{p, mode, false})
		}
		for _, p := range []string{hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced, hookAfterJournalSync} {
			cuts = append(cuts, cut{p, mode, true})
		}
	}
	cuts = append(cuts, cut{hookTxnUnitDurable, "txn", true})
	for _, c := range cuts {
		t.Run(c.mode+"-"+c.point, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "s")
			s, m := df204Open(t, dir)
			df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("old", "1")}})
			tree, vol := df204Pair(t, s, m)
			fresh := newUUIDv7()
			mustOK(t, s.Close())
			child := exec.Command(os.Args[0], "-test.run=^TestDF204Killed$")
			child.Env = append(os.Environ(), fmt.Sprintf("%s=%s %s %s %s %s", df204KillEnv, dir, c.point, tree, vol, fresh), "ZEROS3_PUBLICATION="+c.mode)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL: %v\n%s", err, out)
			}
			before := m.clone()
			before.roots["tree/"+fresh] = map[uint64]df204State{} // its directory
			if c.applied {
				m.transact(request(tree, vol, fresh))
			}
			// A read-only open shows a whole state or says that it cannot.
			if ro, err := OpenStoreShared(dir); err == nil && c.point == hookTxnUnitDurable {
				if why := df204Diff(ro, before); why != "" { // the frames are in a unit only, and were not acknowledged
					t.Fatal("read-only:", why)
				}
				ro.Close()
			} else if err == nil {
				if fresh := filepath.Join(ro.rootDir(fileTreeKind, fresh)); !c.applied { // an empty directory is no tree
					if g, _ := os.ReadDir(fresh); len(g) == 0 {
						m := m.clone()
						m.roots["tree/"+filepath.Base(fresh)] = map[uint64]df204State{}
						if _, err := os.Stat(fresh); err != nil {
							delete(m.roots, "tree/"+filepath.Base(fresh))
						}
						if why := df204Diff(ro, m); why != "" {
							t.Fatal("read-only:", why)
						}
					}
				} else if why := df204Diff(ro, m); why != "" {
					t.Fatal("read-only:", why)
				}
				ro.Close()
			} else if !errors.Is(err, errStoreDegraded) || !c.applied {
				t.Fatal(err)
			} else if c.point != hookTxnUnitDurable && c.point != hookRootTxnDecided && c.point != hookAfterJournalSync {
				t.Fatal("degraded, although all is in place:", err)
			}
			for i := range 2 {
				s = df163Open(t, dir)
				df204Check(t, fmt.Sprint("opened ", i), s, m)
				mustOK(t, s.Close())
			}
			s = df163Open(t, dir)
			h := m.head("tree/" + tree)
			df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "on")}, Roots: []TransactionRoot{{Tree: tree, Expect: h, Do: []FileTreeOp{df204Put("n", "on")}}, {Volume: vol, Expect: h}}})
			df199Settle(t, s)
			df204Check(t, "going on", s, m)
		})
	}
}

// What recovery must tell apart when an intent is found, which a crash of the machine can also bring back later.
func TestDF204Recovery(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df204Open(t, dir)
	tree, vol := df204Pair(t, s, m)
	fresh := newUUIDv7()
	var intent string
	var kept []byte
	testHook = func(p string) {
		if p == hookRootTxnSynced {
			l, _ := filepath.Glob(filepath.Join(dir, "journal", "roots-*"))
			intent = l[0]
			kept, _ = os.ReadFile(intent)
		}
	}
	defer func() { testHook = nil }()
	before := m.clone()
	end := s.journal.end.Load()
	df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}},
		{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}}, {Volume: fresh, Create: true, Size: df204Size}}})
	testHook = nil
	mustOK(t, s.Close())
	from, roots, err := parseRootIntent(kept)
	if err != nil || from != end || len(roots) != 3 || !bytes.Equal(encodeRootIntent(from, roots), kept) {
		t.Fatal(from, end, len(roots), err)
	}
	image := func(fn func(root string)) string {
		c := filepath.Join(t.TempDir(), "s")
		mustOK(t, os.CopyFS(c, os.DirFS(dir)))
		mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), kept, 0o644))
		fn(c)
		return c
	}
	root := func(c string, k *rootKind, id string, gen uint64) string {
		return (&Store{root: c}).rootPath(k, id, gen)
	}
	// Any of the files missing or torn: all three come back, and a read-only open does not show less.
	for i := range 8 {
		c := image(func(c string) {
			for j, r := range roots {
				if i>>j&1 == 1 {
					mustOK(t, os.Remove(root(c, r.kind, r.id, r.gen)))
				}
			}
			if i == 0 {
				mustOK(t, os.Truncate(root(c, roots[0].kind, roots[0].id, roots[0].gen), 40))
			}
		})
		if _, err := OpenStoreShared(c); !errors.Is(err, errStoreDegraded) {
			t.Fatal("a read-only open of a part:", i, err)
		}
		s := df163Open(t, c)
		df204Check(t, fmt.Sprint("files ", i), s, m)
		mustOK(t, s.Close())
	}
	// The journal lost its end: it was not decided, and the staged roots are not shown.
	c := image(func(c string) {
		for _, r := range roots {
			mustOK(t, os.Remove(root(c, r.kind, r.id, r.gen)))
		}
		mustOK(t, os.Truncate(filepath.Join(c, "journal", "visibility.log"), end))
		for _, n := range []string{journalWatermarkName, nsGenName} {
			os.Remove(filepath.Join(c, "journal", n))
		}
		for _, p := range mustGlob(t, filepath.Join(c, segDirName, "*")) {
			mustOK(t, os.Truncate(p, 0))
		}
	})
	if s, err := OpenStore(c); err == nil { // with units, the segment has the frames; without it the store is another one
		if why := df204Diff(s, before); why != "" {
			t.Log("not a comparable store:", why)
		}
		if g, err := s.VolumeGenerations(vol); err != nil || len(g) != 1 {
			t.Fatal("an undecided generation", g, err)
		}
		s.Close()
	}
	// Gone since, by hand: an intent that a crash brings back must not bring back what was removed.
	c = image(func(c string) {
		intent := filepath.Join(c, "journal", filepath.Base(intent))
		mustOK(t, os.Remove(intent))
		s := df163Open(t, c)
		mustOK2(s.Transact(context.Background(), TransactionRequest{Roots: []TransactionRoot{{Tree: tree, Expect: 2}}}))
		mustOK(t, s.FileTreeDeleteGeneration(tree, 2))
		mustOK(t, s.VolumeDelete(vol))
		mustOK(t, s.Close())
		mustOK(t, os.WriteFile(intent, kept, 0o644))
	})
	s = df163Open(t, c)
	if g, err := s.FileTreeGenerations(tree); err != nil || !slices.Equal(g, []uint64{1, 3}) {
		t.Fatal(g, err)
	}
	if _, err := s.VolumeGenerations(vol); !errors.Is(err, errNoSuchVolume) {
		t.Fatal("a removed volume is back:", err)
	}
	mustOK(t, s.Close())
	// Damage is not guessed about.
	for name, fn := range map[string]func(c string){
		"damaged": func(c string) {
			b := bytes.Clone(kept)
			b[len(b)/2] ^= 1
			mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), b, 0o644))
		},
		"another generation": func(c string) {
			x := *roots[slices.IndexFunc(roots, func(r *bundleRoot) bool { return r.vol != nil })].vol
			x.Created = x.Created.Add(time.Second)
			x.seal()
			mustOK(t, os.WriteFile(root(c, volumeKind, x.Volume, x.Gen), x.raw, 0o644))
		},
		"some of": func(c string) {
			mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), encodeRootIntent(from, roots[:2]), 0o644))
		},
		"no frame": func(c string) {
			mustOK(t, os.WriteFile(filepath.Join(c, "journal", filepath.Base(intent)), encodeRootIntent(from+1, roots), 0o644))
		},
	} {
		if _, err := OpenStore(image(fn)); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if (storeFormat{Features: []string{rootTxnFeature}}).unknownFeature() != "" {
		t.Fatal("this build refuses its own feature")
	}
}

func mustGlob(t *testing.T, p string) []string {
	l, err := filepath.Glob(p)
	mustOK(t, err)
	return l
}

// Whoever looks at several roots, by one consistent look or one after the other, never sees a part; other writers go on, and a pass of
// maintenance, a seal and a copy of the metadata run beside it.
func TestDF204Readers(t *testing.T) {
	df144Small(t, 1<<20)
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df204Open(t, dir)
	tree, vol := df204Pair(t, s, m)
	tree2, vol2 := df204Pair(t, s, m)
	alone, err := s.VolumeCreate(df204Size, VolumeGeometry{})
	mustOK(t, err)
	var stop atomic.Bool
	var wg sync.WaitGroup
	fail := make(chan error, 16)
	loop := func(fn func(i int) error) {
		wg.Go(func() {
			for i := 0; !stop.Load(); i++ {
				if err := fn(i); err != nil {
					stop.Store(true)
					fail <- err
					return
				}
			}
		})
	}
	value := func(name string, gen uint64) (string, error) {
		st, err := df204Read(s, name, gen)
		if err != nil {
			return "", err
		}
		if st.files != nil {
			return st.files["n"], nil
		}
		return strings.TrimRight(string(st.bytes[:16]), "\x00"), nil
	}
	num := func(x string) (n int) { fmt.Sscan(x, &n); return n }
	var looks, captures atomic.Int64
	look := []func() (string, error){
		func() (string, error) { return value("tree/"+tree, 0) },
		func() (string, error) { return value("volume/"+vol, 0) },
		func() (string, error) { return value("tree/"+tree2, 0) },
		func() (string, error) { return df204Object(s, "now") },
		func() (string, error) { g, err := s.VolumeGenerations(vol2); return fmt.Sprint(g[len(g)-1]), err },
		func() (string, error) { g, err := s.FileTreeGenerations(tree); return fmt.Sprint(g[len(g)-1]), err },
	}
	for w := range 3 { // whatever was looked at later is not older
		rng := rand.New(rand.NewPCG(204, uint64(w)))
		last := 0
		loop(func(int) error {
			i := rng.IntN(len(look))
			x, err := look[i]()
			if n := num(x); err != nil || n < last {
				return fmt.Errorf("look %d: %q after %d: %v", i, x, last, err)
			} else {
				last = n
			}
			looks.Add(1)
			return nil
		})
	}
	series := newUUIDv7()
	loop(func(i int) error { // one instant
		r, err := s.CaptureTake(CaptureRequest{Version: 1, Series: series, New: i == 0, Name: "x", Operation: newUUIDv7(), Members: []CaptureMember{
			{Name: "o", Kind: "snapshot", Bucket: "b"}, {Name: "t", Kind: "tree", ID: tree}, {Name: "v", Kind: "volume", ID: vol}, {Name: "v2", Kind: "volume", ID: vol2}, {Name: "t2", Kind: "tree", ID: tree2}}}, nil)
		if err != nil {
			return err
		}
		g := r.Members[1].Generation
		for _, x := range r.Members[2:] {
			if x.Generation != g {
				return fmt.Errorf("a capture of generations %d and %d", g, x.Generation)
			}
		}
		f, err := s.SnapshotOpenFile(r.Members[0].ID, "now")
		if err != nil {
			return err
		}
		b := make([]byte, f.Size)
		if _, err := f.ReadAt(b, 0); err != nil && err != io.EOF || num(string(b)) != int(g) {
			return fmt.Errorf("a capture of generation %d and %q: %v", g, b, err)
		}
		captures.Add(1)
		return nil
	})
	loop(func(i int) error { // ordinary publications keep their contract
		w, err := s.VolumeOpenWriter(alone.Volume, uint64(i+1))
		if err != nil {
			return err
		}
		defer w.Close()
		if _, err := w.WriteAt([]byte(fmt.Sprint(i)), 0); err != nil {
			return err
		}
		if _, err = w.CommitNote(nil); err != nil {
			return err
		}
		_, err = s.PutObject("b", "alone", []byte(fmt.Sprint(i)), "", nil)
		return err
	})
	loop(func(i int) error {
		time.Sleep(20 * time.Millisecond)
		if _, err := s.maintainOnline(context.Background(), b4Opts()); err != nil {
			return err
		}
		_, err := s.maintainJournalSeal(1)
		return err
	})
	loop(func(i int) error {
		time.Sleep(5 * time.Millisecond)
		ro, err := OpenStoreShared(dir)
		if errors.Is(err, errStoreDegraded) {
			return nil
		} else if err != nil {
			return err
		}
		defer ro.Close()
		now, err := df204Object(ro, "now")
		x, err2 := df204Tree(ro, tree, 0)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err2, fs.ErrNotExist) {
			return nil // it reads live heads with the packs of its open, and a pass has moved a chunk since: as for any generation
		}
		if err != nil || err2 != nil || num(x.files["n"]) < num(now) {
			return fmt.Errorf("a read-only open: %q and %q: %v %v", now, x.files["n"], err, err2)
		}
		return nil
	})
	n := 1
	for until := time.Now().Add(1500 * time.Millisecond); !stop.Load() && (time.Now().Before(until) || captures.Load() < 5) && n < 3000; n++ {
		v := fmt.Sprint(m.head("tree/"+tree) + 1)
		q := TransactionRequest{Do: []TransactionChange{df204Obj("now", v)}, If: []TransactionCondition{{Volume: alone.Volume, Generation: 1 << 40}}}
		if n%5 == 0 { // refused at the last moment: nobody ever sees it
			q.Do[0] = df204Obj("now", "1000000")
		} else {
			q.If = nil
		}
		for i, id := range []string{tree2, tree} {
			q.Roots = append(q.Roots, TransactionRoot{Tree: id, Expect: uint64(m.head("tree/" + id)), Do: []FileTreeOp{df204Put("n", v)}},
				TransactionRoot{Volume: []string{vol2, vol}[i], Expect: m.head("tree/" + id), Write: []TransactionWrite{df204Write(0, v)}})
		}
		_, err := s.Transact(context.Background(), q)
		if q.If != nil {
			if !errors.Is(err, errPreconditionFailed) {
				t.Error(err)
				break
			}
			continue
		}
		if err != nil {
			t.Error(err)
			break
		}
		for _, id := range []string{"tree/" + tree, "tree/" + tree2} {
			m.roots[id][m.head(id)+1] = df204State{}
		}
	}
	stop.Store(true)
	wg.Wait()
	select {
	case err := <-fail:
		t.Fatal(err)
	default:
	}
	if looks.Load() < 100 || captures.Load() < 5 {
		t.Fatalf("%d looks, %d captures", looks.Load(), captures.Load())
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatal(err, res.Issues)
	}
}

// Over the wire: receipts, versions of requests, errors, and an owner's view.
func TestDF204Requests(t *testing.T) {
	l := newDF146Lab(t)
	tree, vol := newUUIDv7(), newUUIDv7()
	make1 := fmt.Sprintf(`{"transaction_version":2,"do":[{"put":"s3://b/now","text":"{\"generation\": 1}"}],"roots":[{"tree":%q,"create":true,"do":[{"op":"put","path":"a/b","text":"x","all":true}]},{"volume":%q,"create":true,"size":65536}]}`, tree, vol)
	make1 = strings.Replace(make1, `{"op":"put","path":"a/b","text":"x","all":true}`, `{"op":"mkdir","path":"a"},{"op":"put","path":"a/b","text":"x"}`, 1)
	id := newUUIDv7()
	first := l.txn(id, make1)
	l.want("first", first, 200, operationApplied)
	next := fmt.Sprintf(`{"transaction_version":2,"if":[{"tree":%q,"generation":1}],"do":[{"put":"s3://b/now","text":"2"}],"roots":[{"volume":%q,"expect":1,"write":[{"offset":4096,"ranges":[{"from":{"tree":%q,"path":"a/b"}},{"from":{"bucket":"b","key":"now"}},{"zeros":10}]}]}]}`, tree, vol, tree)
	id2 := newUUIDv7()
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
		if g, err := l.srv.store.VolumeGenerations(vol); err != nil || len(g) != 2 {
			t.Fatal(g, err)
		}
	}
	again("at once")
	l.reopen()
	again("reopened")
	l.checkpointed()
	again("read from the journal")
	st, err := df204Volume(l.srv.store, vol, 2)
	if want := `x{"generation": 1}`; err != nil || string(st.bytes[4096:4096+len(want)]) != want {
		t.Fatalf("%q %v: sources are read in the state before", st.bytes[4096:4120], err)
	}
	for i, x := range []struct {
		body, code string
		status     int
	}{
		{next, "VolumeConflict", 409},
		{strings.Replace(next, `"expect":1`, `"expect":3`, 1), "VolumeConflict", 409},
		{strings.Replace(strings.Replace(next, `"expect":1`, `"expect":2`, 1), `"generation":1`, `"generation":7`, 1), "PreconditionFailed", 412},
		{strings.Replace(next, `"transaction_version":2`, `"transaction_version":1`, 1), "InvalidArgument", 400},
		{strings.Replace(next, `"expect":1`, `"expect":2,"path":"x"`, 1), "InvalidArgument", 400},
		{strings.Replace(strings.Replace(next, `"expect":1`, `"expect":2`, 1), `"path":"a/b"`, `"path":"none"`, 1), "NoSuchPath", 404},
		{strings.Replace(strings.Replace(next, `"expect":1`, `"expect":2`, 1), `"offset":4096`, `"offset":65530`, 1), "InvalidRange", 416},
		{fmt.Sprintf(`{"transaction_version":2,"roots":[{"tree":%q,"expect":1,"do":[{"op":"write","path":"c","chunks":[{"sha256":%q,"length":5}]}]}]}`, tree, strings.Repeat("ab", 32)), "MissingChunk", 409},
		{fmt.Sprintf(`{"transaction_version":2,"roots":[{"tree":%q,"expect":1}]}`, newUUIDv7()), "NoSuchTree", 404},
	} {
		r := l.txn(newUUIDv7(), x.body)
		if r.code != x.status || !strings.Contains(r.body, `"`+x.code+`"`) || r.outcome != operationNotApplied && x.code != "InvalidArgument" {
			t.Fatalf("%d: %d %s %s, want %d %s", i, r.code, r.outcome, r.body, x.status, x.code)
		}
	}
	cfg := df145Serve(t, l.srv.store)
	d, err := discoverZeroS3(cfg)
	if err != nil || d.Transaction != 3 {
		t.Fatal(d.Transaction, err)
	}
	res, err := postTransaction(cfg, &TransactionRequest{Roots: []TransactionRoot{{Tree: tree, Expect: 1}}}, "")
	if err != nil || res.Roots[0].Generation != 2 {
		t.Fatal(res, err)
	}

	// An owner's address reaches the owner's roots only, and what is made there is the owner's.
	s := l.srv.store
	other, err := s.FileTreeCreate()
	mustOK(t, err)
	mustOK(t, s.CreateBucket("mine"))
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:mine", "tree:" + tree}})
	cfg.Endpoint += zeros3OwnerPrefix + "o"
	made := newUUIDv7()
	_, err = postTransaction(cfg, &TransactionRequest{Do: []TransactionChange{{Put: "s3://mine/k", Text: df188Text("1")}}, If: []TransactionCondition{{Tree: tree, Generation: 2}},
		Roots: []TransactionRoot{{Tree: made, Create: true, From: &TransactionFrom{ID: tree, Generation: 1}}, {Tree: tree, Expect: 2}}}, "")
	if err != nil || s.ownerOf("tree", made) == nil {
		t.Fatal("an owner's transaction:", err)
	}
	theirs := ComposeSource{Tree: other.Tree, Path: "x"}
	for i, q := range []TransactionRequest{
		{Roots: []TransactionRoot{{Tree: other.Tree, Expect: 1}}},
		{Roots: []TransactionRoot{{Tree: other.Tree, Create: true}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 3, From: &TransactionFrom{ID: other.Tree, Generation: 1}}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 3, Do: []FileTreeOp{{Op: "compose", Path: "x", From: &theirs}}}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 3, Do: []FileTreeOp{{Op: "compose", Path: "x", Ranges: []RootRange{{From: &theirs}}}}}}},
		{Do: []TransactionChange{{Delete: "s3://mine/k"}}, If: []TransactionCondition{{Tree: other.Tree, Generation: 1}}},
	} {
		_, err := postTransaction(cfg, &q, "")
		var no *peerRefusal
		if !errors.As(err, &no) || no.code != "NoSuchTree" {
			t.Fatalf("owner, request %d: %v", i, err)
		}
	}
	if resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, zeros3TransactionPath, []byte(`{"transaction_version":2}`), nil); resp.StatusCode != 400 {
		t.Fatal(resp.StatusCode)
	}
}

// A failure of the decision's write that is known to have left nothing lets the store go on; one of unknown outcome stops the
// participants, and the next open finds the truth. So does a generation that cannot get its name.
func TestDF204Failures(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "split")
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df204Open(t, dir)
	tree, vol := df204Pair(t, s, m)
	fresh := newUUIDv7()
	q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}},
		{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}}, {Volume: fresh, Create: true, Size: df204Size}}}
	// The last participant's name is taken by a directory: nothing is shown of the others.
	testHook = func(p string) {
		if p == hookRootTxnDecided {
			mustOK(t, os.MkdirAll(filepath.Join(s.rootPath(volumeKind, max(vol, fresh), map[bool]uint64{true: 2, false: 1}[vol > fresh]), "x"), 0o755))
		}
	}
	_, err := s.Transact(context.Background(), q)
	testHook = nil
	if err == nil || !strings.Contains(err.Error(), "reopened") {
		t.Fatal(err)
	}
	block := s.rootPath(volumeKind, max(vol, fresh), map[bool]uint64{true: 2, false: 1}[vol > fresh])
	mustOK(t, os.RemoveAll(block))
	if x, err := df204Object(s, "now"); err != nil || x != "1" {
		t.Fatal("an object changed:", x, err)
	}
	if g, err := s.FileTreeGenerations(tree); err != nil || len(g) != 1 {
		t.Fatal("a tree changed:", g, err)
	}
	if _, _, err := df199Batch(s, tree, df204Put("n", "other")); err == nil || !strings.Contains(err.Error(), "reopened") {
		t.Fatal("another generation took the place of a decided one:", err)
	}
	if err := s.VolumeDelete(vol); err == nil {
		t.Fatal("a participant in doubt was removed")
	}
	if _, err := s.PutObject("b", "x", []byte("x"), "", nil); err == nil {
		t.Fatal("the journal goes on")
	}
	if _, err := s.maintainOnline(context.Background(), b4Opts()); err == nil { // it would collect what the decided generations need
		t.Fatal("a collection beside a transaction in doubt")
	}
	mustOK(t, s.Close())
	m.transact(q)
	s = df163Open(t, dir)
	df204Check(t, "completed by the next open", s, m)

	// Out of space, durably undone: the store goes on.
	q = TransactionRequest{Do: []TransactionChange{df204Obj("now", "3")}, Roots: []TransactionRoot{{Tree: tree, Expect: 2}, {Tree: newUUIDv7(), Create: true}}}
	s.journal.mu.Lock()
	real := s.journal.f
	small, err := os.Create(filepath.Join(t.TempDir(), "other"))
	mustOK(t, err)
	small.Close() // writes fail, and so does the rollback: the outcome is unknown
	s.journal.f = small
	s.journal.mu.Unlock()
	if _, err := s.Transact(context.Background(), q); err == nil {
		t.Fatal("a write to a closed file")
	}
	s.journal.mu.Lock()
	s.journal.f = real
	s.journal.mu.Unlock()
	if _, _, err := df199Batch(s, tree, df204Put("n", "other")); err == nil {
		t.Fatal("a tree in doubt changed")
	}
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	df204Check(t, "it was never decided", s, m)
}

// A generation of the store's metadata has either all of a transaction or nothing, whenever it is taken.
func TestDF204Metadata(t *testing.T) {
	for _, hook := range []string{hookProtMetaOpened, hookProtMetaCut} {
		dir := filepath.Join(t.TempDir(), "s")
		s, m := df204Open(t, dir)
		tree, vol := df204Pair(t, s, m)
		doms := df156Init(t, dir, 3, 2, 1)
		old := m.clone()
		fired := false
		testHook = func(p string) {
			if p == hook && !fired {
				fired = true
				df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")},
					Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}}}})
			}
		}
		rep, err := s.protectSync(context.Background(), 0, nil, nil)
		testHook = nil
		if err != nil || !rep.Meta.Published || !fired {
			t.Fatalf("%s: %v %+v", hook, err, rep.Meta)
		}
		mustOK(t, s.Close())
		dest, _ := df156Restore(t, doms[1:])
		c := df163Open(t, dest)
		if a, b := df204Diff(c, old), df204Diff(c, m); a != "" && b != "" {
			t.Fatalf("%s: neither the state before (%s) nor after (%s)", hook, a, b)
		}
	}
}

func FuzzDF204Decode(f *testing.F) {
	r := &FileTreeRoot{Tree: newUUIDv7(), Gen: 1, Created: time.Unix(5, 0), nextIno: 2, Counts: FileTreeCounts{}}
	r.seal()
	f.Add(encodeRootIntent(77, []*bundleRoot{{fileTreeKind, r.Tree, 1, r.commit, nil, r, nil}}))
	v := &VolumeRoot{Volume: newUUIDv7(), Gen: 1, Size: 4096, Created: time.Unix(5, 0), geo: volGeo{12, 6}}
	v.seal()
	f.Add(encodeRootIntent(0, []*bundleRoot{{volumeKind, v.Volume, 1, v.commit, v, nil, nil}}))
	w := transactionWriter{head: transactionHead{sec: 5}}
	w.addRoot((&bundleRoot{volumeKind, v.Volume, 1, v.commit, v, nil, nil}).txnRow())
	recs, _ := w.frames()
	f.Add(recs[0].payload)
	f.Fuzz(func(t *testing.T, b []byte) {
		if at, roots, err := parseRootIntent(b); err == nil && !bytes.Equal(encodeRootIntent(at, roots), b) {
			t.Fatal("an intent in two encodings")
		}
		var g transactionParts
		n := 0
		g.root = func(_ [16]byte, r rootTxnRow) {
			if n++; r.kind < 1 || r.kind > 2 || r.gen == 0 {
				t.Fatal("an impossible row")
			}
		}
		g.feed(journalRecord{recType: recordTypeTransaction, payload: b}, func(rec journalRecord) error {
			if rec.recType == recordTypeTransaction {
				_, _, err := parseTransactionPart(rec.payload)
				return err
			}
			return nil
		})
	})
}

// While an intent is there its decision is not folded away: a seal in that moment, and then a crash.
func TestDF204Folded(t *testing.T) {
	df144Small(t, 1<<20)
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df204Open(t, dir)
	tree, vol := df204Pair(t, s, m)
	for i := range 60 {
		df204Do(t, s, m, TransactionRequest{Do: []TransactionChange{df204Obj("busy", fmt.Sprint(i))}})
	}
	seal := func() {
		s.maintPruneHistory(0)
		mustOK(t, s.nsConsolidate(true))
		for i := range 9 {
			mustOK2(s.PutObject("b", "busy", []byte(fmt.Sprint(i)), "", nil))
		}
		m.objs["busy"] = "8"
		for range 2 {
			rep, err := s.maintainJournalSeal(1)
			if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
				t.Fatal(err, rep.Fold)
			}
		}
	}
	img := filepath.Join(t.TempDir(), "s")
	testHook = func(p string) {
		if p == hookRootTxnSynced {
			testHook = nil
			seal()
			if runs, _ := df144Runs(s); runs != 0 {
				t.Error("folded beside an intent")
			}
			mustOK(t, os.CopyFS(img, os.DirFS(dir)))
			for _, x := range mustGlob(t, filepath.Join(img, "volumes", vol, "*2.zvr")) { // its name was not yet durable
				mustOK(t, os.Remove(x))
			}
		}
	}
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}}}})
	testHook = nil
	df204Check(t, "beside a seal", s, m)
	c := df163Open(t, img)
	df204Check(t, "opened after a crash there", c, m)
	seal()
	if runs, _ := df144Runs(s); runs == 0 {
		t.Fatal("this test folds nothing")
	}
	df204Check(t, "folded", s, m)
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	df204Check(t, "folded and opened", s, m)
}

// A crash cut a checkpoint off, and opening the volume's writer completes it: the head is no longer the expected one.
func TestDF204CheckpointCutOff(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df204Open(t, dir)
	_, vol := df204Pair(t, s, m)
	d, err := s.VolumeOpenSession(vol, 0, [16]byte{1})
	mustOK(t, err)
	mustOK2(d.WriteAt([]byte("first"), 0))
	mustOK(t, d.Flush())
	img := filepath.Join(t.TempDir(), "s")
	var once sync.Once
	testHook = func(p string) {
		if p == hookVolumeRootStaged {
			once.Do(func() {
				mustOK2(d.WriteAt([]byte("second"), 9000))
				mustOK(t, d.Flush())
				mustOK(t, os.CopyFS(img, os.DirFS(dir)))
			})
		}
	}
	_, _, err = d.Publish()
	testHook = nil
	mustOK(t, err)
	mustOK(t, d.Close())
	c := df163Open(t, img)
	q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(20, "x")}}}}
	if _, err := c.Transact(context.Background(), q); !errors.Is(err, errVolumeConflict) {
		t.Fatal(err)
	}
	if x, err := df204Object(c, "now"); err != nil || x != "1" {
		t.Fatal(x, err)
	}
	q.Roots[0].Expect = 2
	mustOK2(c.Transact(context.Background(), q))
	if st, err := df204Volume(c, vol, 3); err != nil || string(st.bytes[:5]) != "first" || string(st.bytes[9000:9006]) != "second" || st.bytes[20] != 'x' {
		t.Fatal("flushed edits are lost", err)
	}
}

// A root that a condition names does not move between the condition's check and the moment the transaction is visible: publications and
// removals wait, and then happen. Listings during the renames wait, too.
func TestDF204Waits(t *testing.T) {
	s, m := df204Open(t, filepath.Join(t.TempDir(), "s"))
	tree, vol := df204Pair(t, s, m)
	tree2, vol2 := df204Pair(t, s, m)
	var wg sync.WaitGroup
	var early atomic.Int64
	var over atomic.Bool
	started := make(chan bool, 2)
	testHook = func(p string) {
		if p != hookTransactionPlanned {
			return
		}
		for _, fn := range []func() error{
			func() error { _, _, err := df199Batch(s, tree2, df204Put("n", "3")); return err },
			func() error { return s.VolumeDelete(vol2) },
		} {
			wg.Go(func() {
				started <- true
				if err := fn(); err != nil {
					t.Error(err)
				}
				if !over.Load() {
					early.Add(1)
				}
			})
		}
		<-started
		<-started
		time.Sleep(60 * time.Millisecond)
	}
	q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, If: []TransactionCondition{{Tree: tree2, Generation: 1}, {Volume: vol2, Generation: 1}},
		Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}}, {Volume: vol, Expect: 1}}}
	h := testHook
	testHook = func(p string) {
		if p == hookRootTxnInstalled {
			over.Store(true)
		}
		h(p)
	}
	df204Do(t, s, m, q)
	wg.Wait()
	testHook = nil
	if early.Load() != 0 {
		t.Fatal("a root moved between its condition and the transaction")
	}
	x := maps.Clone(m.roots["tree/"+tree2][1].files)
	x["n"] = "3"
	m.roots["tree/"+tree2][2] = df204State{files: x}
	delete(m.roots, "volume/"+vol2)
	df204Check(t, "afterwards", s, m)

	// The names appear while the gate is held: a listing that began before is over, one that begins now waits.
	seen := make(chan int, 1)
	testHook = func(p string) {
		if p == hookRootTxnDecided {
			s.vols.txns.gate.RLock() // a listing under way
			go func() {
				time.Sleep(60 * time.Millisecond)
				g, _ := filepath.Glob(filepath.Join(s.root, "*", tree, "*3.z*"))
				seen <- len(g)
				s.vols.txns.gate.RUnlock()
			}()
		}
	}
	df204Do(t, s, m, TransactionRequest{Roots: []TransactionRoot{{Tree: tree, Expect: 2}, {Volume: vol, Expect: 2}}})
	testHook = nil
	if n := <-seen; n != 0 {
		t.Fatal("a name appeared during a listing")
	}
	df204Check(t, "at the end", s, m)
}
