package main

// DF188: transactions (section 16zq). The oracle is a model of the store that this file keeps itself: what every key holds, byte for
// byte, and the contents of its retained versions in order. It knows nothing of journals, parts or manifests.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

type df188Object struct {
	body, contentType, meta string
}

type df188Version struct {
	df188Object
	reason string
}

// df188Model is a store's state; keys are bucket/key.
type df188Model struct {
	cur  map[string]df188Object
	hist map[string][]df188Version
}

func newDF188Model() *df188Model {
	return &df188Model{map[string]df188Object{}, map[string][]df188Version{}}
}

func (m *df188Model) clone() *df188Model {
	c := &df188Model{maps.Clone(m.cur), map[string][]df188Version{}}
	for k, v := range m.hist {
		c.hist[k] = slices.Clone(v)
	}
	return c
}

func (m *df188Model) put(k string, o df188Object) {
	if old, ok := m.cur[k]; ok {
		m.hist[k] = append(m.hist[k], df188Version{old, historyReasonOverwritten})
	}
	m.cur[k] = o
}

func (m *df188Model) del(k string) {
	if old, ok := m.cur[k]; ok {
		m.hist[k] = append(m.hist[k], df188Version{old, historyReasonDeleted})
		delete(m.cur, k)
	}
}

// transact is the meaning of a transaction, written from the documentation. It returns "" or why it is refused.
func (m *df188Model) transact(q TransactionRequest) string {
	name := func(s string) string { return strings.TrimPrefix(s, "s3://") }
	below := func(p string) (l []string) {
		for k := range m.cur {
			if strings.HasPrefix(k, name(p)) {
				l = append(l, k)
			}
		}
		return l
	}
	for _, c := range q.If {
		_, ok := m.cur[name(c.Object)]
		if c.Empty != "" && len(below(c.Empty)) > 0 || c.Exists != nil && *c.Exists != ok {
			return "condition"
		}
	}
	set, gone := map[string]df188Object{}, map[string]bool{}
	write := func(k string, o df188Object) bool {
		_, twice := set[k]
		set[k] = o
		return !twice
	}
	for _, c := range q.Do {
		switch {
		case c.Put != "":
			meta, _ := json.Marshal(c.Metadata)
			if !write(name(c.Put), df188Object{*c.Text, c.ContentType, string(meta)}) {
				return "twice"
			}
		case c.Delete != "":
			gone[name(c.Delete)] = true
		case c.DeletePrefix != "":
			for _, k := range below(c.DeletePrefix) {
				gone[k] = true
			}
		default:
			src := []string{name(c.Copy + c.Move)}
			from := src[0]
			if p := c.CopyPrefix + c.MovePrefix; p != "" {
				src, from = below(p), name(p)
			}
			n := 0
			for _, k := range src {
				o, ok := m.cur[k]
				if !ok {
					break
				}
				n++
				if !write(name(c.To)+k[len(from):], o) {
					return "twice"
				}
				if c.Move+c.MovePrefix != "" {
					gone[k] = true
				}
			}
			if n == 0 {
				return "source"
			}
		}
	}
	for _, c := range q.Do {
		if c.CopyPrefix+c.MovePrefix != "" {
			for _, k := range below(c.To) {
				if !gone[k] && !c.Replace {
					return "occupied"
				}
				gone[k] = true
			}
		}
	}
	next := m.clone()
	for k := range gone {
		if _, ok := set[k]; !ok {
			next.del(k)
		}
	}
	for k, o := range set {
		if old, ok := m.cur[k]; !ok || old != o || o.body == "" { // see the caller: bodies are unique but for these
			next.put(k, o)
		}
	}
	*m = *next
	return ""
}

// df188Check compares the whole namespace with the model: names, contents, metadata, and every retained version.
func df188Check(t *testing.T, what string, s *Store, m *df188Model) {
	t.Helper()
	if why := df188Diff(t, s, m); why != "" {
		t.Fatalf("%s: %s", what, why)
	}
}

func df188Diff(t *testing.T, s *Store, m *df188Model) string {
	t.Helper()
	read := func(uuid string, sum [32]byte) df188Object {
		man, err := s.readVerifiedManifest(uuid, sum)
		mustOK(t, err)
		b, err := s.manifestBytes(man)
		mustOK(t, err)
		var meta map[string]string
		for _, kv := range man.Metadata {
			if meta == nil {
				meta = map[string]string{}
			}
			meta[kv.Key] = kv.Value
		}
		mb, _ := json.Marshal(meta)
		return df188Object{string(b), man.ContentType, string(mb)}
	}
	s.mu.Lock()
	objs, r1, err := s.nsObjectView("")
	mustOK(t, err)
	hist, r2, err := s.nsHistoryView("")
	mustOK(t, err)
	counts := map[string]int{}
	for n, b := range s.buckets {
		counts[n] = b.count
	}
	s.mu.Unlock()
	defer r1()
	defer r2()
	seen := map[string]bool{}
	for objs.next() {
		k := strings.Replace(string(objs.key), "\x00", "/", 1)
		e, err := objs.value()
		mustOK(t, err)
		if o := read(e.manifestUUID, e.manifestSHA256); o != m.cur[k] {
			return fmt.Sprintf("%s holds %+v, want %+v", k, o, m.cur[k])
		}
		seen[k] = true
		b, _, _ := strings.Cut(k, "/")
		counts[b]--
	}
	mustOK(t, objs.err)
	for k := range m.cur {
		if !seen[k] {
			return k + " is missing"
		}
	}
	for b, n := range counts {
		if n != 0 {
			return fmt.Sprintf("bucket %s counts %d objects too many", b, n)
		}
	}
	rows := map[string]bool{}
	for hist.next() {
		k := strings.Replace(string(hist.key), "\x00", "/", 1)
		l, err := hist.value()
		mustOK(t, err)
		rows[k] = true
		if len(l) != len(m.hist[k]) {
			return fmt.Sprintf("%s has %d versions, want %d", k, len(l), len(m.hist[k]))
		}
		for i, v := range l {
			if got := (df188Version{read(v.manifestUUID, v.manifestSHA256), v.reason}); got != m.hist[k][i] {
				return fmt.Sprintf("version %d of %s is %+v, want %+v", i, k, got, m.hist[k][i])
			}
		}
	}
	mustOK(t, hist.err)
	for k, l := range m.hist {
		if len(l) > 0 && !rows[k] {
			return k + " lost its versions"
		}
	}
	return ""
}

func df188Text(s string) *string { return &s }

// df188Do runs a transaction on the store and the model, which must agree on the refusal, too.
func df188Do(t *testing.T, s *Store, m *df188Model, q TransactionRequest) TransactionResult {
	t.Helper()
	before := s.journal.end.Load()
	why := m.transact(q)
	res, err := s.Transact(context.Background(), q)
	want := map[string]error{"condition": errPreconditionFailed, "occupied": errPreconditionFailed, "twice": errTransaction, "source": errNoSuchKey}[why]
	if (err == nil) != (why == "") || want != nil && !errors.Is(err, want) {
		b, _ := json.Marshal(q)
		t.Fatalf("%s: %v, the model says %q", b, err, why)
	}
	if err != nil && s.journal.end.Load() != before {
		t.Fatal("a refused transaction wrote to the journal")
	}
	return res
}

func df188Parts(t *testing.T, n int) {
	old := transactionPartBytes
	transactionPartBytes = n
	t.Cleanup(func() { transactionPartBytes = old })
}

func df188Open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := OpenStore(dir)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestDF188Meaning(t *testing.T) {
	s, m := df188Open(t, t.TempDir()), newDF188Model()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	n := 0
	put := func(k string) TransactionChange {
		n++
		return TransactionChange{Put: "s3://" + k, Text: df188Text(fmt.Sprintf("body %d", n)), ContentType: "text/plain", Metadata: map[string]string{"n": fmt.Sprint(n)}}
	}
	do := func(l ...TransactionChange) TransactionResult {
		t.Helper()
		res := df188Do(t, s, m, TransactionRequest{Do: l})
		df188Check(t, "after", s, m)
		return res
	}
	if r := do(put("b/a"), put("b/b"), put("b/dir/1"), put("b/dir/2"), put("b/dir/sub/3"), put("c/x")); r.Written != 6 || r.Removed != 0 || len(r.Objects) != 6 {
		t.Fatalf("%+v", r)
	}
	e0, man0, err := s.HeadObject("b", "a")
	mustOK(t, err)
	if r := do(TransactionChange{Move: "s3://b/a", To: "s3://b/b"}, TransactionChange{Move: "s3://b/b", To: "s3://b/a"}); r.Written != 2 || r.Removed != 0 {
		t.Fatalf("a trade of names: %+v", r)
	}
	e1, man1, err := s.HeadObject("b", "b")
	mustOK(t, err)
	if e1.manifestUUID != e0.manifestUUID || !man1.CreatedAt.Equal(man0.CreatedAt) || e1.etag != e0.etag {
		t.Fatal("a moved object is not the same version")
	}
	do(TransactionChange{MovePrefix: "s3://b/dir/", To: "s3://b/dir/dir/"})                                                  // below itself
	do(TransactionChange{MovePrefix: "s3://b/di", To: "s3://c/ü"})                                                           // any beginning of a key, another bucket
	do(put("b/new/1"), put("b/new/2"), put("b/cur/1"), put("b/cur/old"))                                                     //
	do(TransactionChange{MovePrefix: "s3://b/new/", To: "s3://b/cur/"})                                                      // refused: occupied
	do(TransactionChange{MovePrefix: "s3://b/new/", To: "s3://b/cur/", Replace: true}, put("b/POINTER"))                     // publication
	do(TransactionChange{CopyPrefix: "s3://b/cur/", To: "s3://b/cur/"})                                                      // refused: it would find itself
	do(TransactionChange{CopyPrefix: "s3://b/cur/", To: "s3://b/cur/", Replace: true})                                       // nothing changes
	do(TransactionChange{CopyPrefix: "s3://b/cur/", To: "s3://b/cur/copy/", Replace: true})                                  // below itself
	do(TransactionChange{MovePrefix: "s3://b/none/", To: "s3://b/x/"})                                                       // refused: no source
	do(TransactionChange{Copy: "s3://b/a", To: "s3://b/z"}, TransactionChange{Copy: "s3://b/b", To: "s3://b/z"})             // refused: twice
	do(TransactionChange{DeletePrefix: "s3://b/cur/"}, put("b/cur/1"), TransactionChange{Delete: "s3://b/absent"})           // written wins
	do(TransactionChange{Copy: "s3://b/a", To: "s3://b/a2"}, TransactionChange{Delete: "s3://b/a"}, put("c/deep/new/place")) // a move in two words
	if r := do(TransactionChange{Copy: "s3://b/a2", To: "s3://b/a2"}, TransactionChange{Delete: "s3://b/absent"}); r.Transaction != "" || r.Unchanged != 1 {
		t.Fatalf("nothing to do: %+v", r)
	}
	no, yes := false, true
	for _, c := range []TransactionCondition{{Object: "s3://b/a2", Exists: &no}, {Object: "s3://b/a", Exists: &yes}, {Empty: "s3://b/a"}} {
		df188Do(t, s, m, TransactionRequest{If: []TransactionCondition{c}, Do: []TransactionChange{{DeletePrefix: "s3://b/"}, put("b/a")}})
		df188Check(t, "refused", s, m)
	}
	df188Do(t, s, m, TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a", Exists: &no}, {Object: "s3://b/a2", Exists: &yes}, {Empty: "s3://b/none"}},
		Do: []TransactionChange{put("b/a")}})
	df188Check(t, "conditions met", s, m)

	// ETags and versions, which the model does not know.
	e, _, err := s.HeadObject("b", "a")
	mustOK(t, err)
	for _, c := range []struct {
		q    TransactionRequest
		want error
	}{
		{TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a", ETag: "beef"}}, Do: []TransactionChange{put("b/q")}}, errPreconditionFailed},
		{TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a", VersionID: e0.manifestUUID}}, Do: []TransactionChange{put("b/q")}}, errPreconditionFailed},
		{TransactionRequest{If: []TransactionCondition{{Object: "s3://b/none", ETag: e.etag}}, Do: []TransactionChange{put("b/q")}}, errPreconditionFailed},
		{TransactionRequest{Do: []TransactionChange{{Delete: "s3://b/a", IfMatch: "beef"}}}, errPreconditionFailed},
		{TransactionRequest{Do: []TransactionChange{{Delete: "s3://b/none", IfMatch: "beef"}}}, errPreconditionFailed},
		{TransactionRequest{Do: []TransactionChange{put("nobucket/a")}}, errNoSuchBucket},
		{TransactionRequest{Do: []TransactionChange{put("b/ok"), {Copy: "s3://nobucket/a", To: "s3://b/x"}}}, errNoSuchBucket},
		{TransactionRequest{Do: []TransactionChange{{Move: "s3://b/a", To: "s3://b/" + strings.Repeat("k", 1025)}}}, errTransaction},
		{TransactionRequest{}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Put: "s3://b/x", Delete: "s3://b/y"}}}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Move: "s3://b/x"}}}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Delete: "s3://b/x", To: "s3://b/y"}}}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Delete: "s3://b/"}}}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Delete: "b/x"}}}, errTransaction},
		{TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a"}}, Do: []TransactionChange{put("b/q")}}, errTransaction},
		{TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a", Exists: &no, ETag: "x"}}, Do: []TransactionChange{put("b/q")}}, errTransaction},
		{TransactionRequest{Do: []TransactionChange{{Put: "s3://b/x", Base64: make([]byte, transactionMaxPut+1)}}}, errTransaction},
	} {
		before := s.journal.end.Load()
		if _, err := s.Transact(context.Background(), c.q); !errors.Is(err, c.want) || s.journal.end.Load() != before {
			b, _ := json.Marshal(c.q)
			t.Fatalf("%.200s: %v, want %v", b, err, c.want)
		}
	}
	df188Check(t, "refusals", s, m)
	dry, err := s.Transact(context.Background(), TransactionRequest{DryRun: true, Do: []TransactionChange{{DeletePrefix: "s3://b/"}, {Put: "s3://b/a", Text: df188Text("four")}}})
	mustOK(t, err)
	left := 0
	for k := range m.cur {
		if strings.HasPrefix(k, "b/") && k != "b/a" {
			left++
		}
	}
	if !dry.DryRun || dry.Written != 1 || dry.Bytes != 4 || dry.Removed != int64(left) || dry.Transaction != "" {
		t.Fatalf("dry run: %+v, %d", dry, left)
	}
	df188Check(t, "a dry run", s, m)
	res, err := s.Transact(context.Background(), TransactionRequest{If: []TransactionCondition{{Object: "s3://b/a", ETag: `"` + e.etag + `"`, VersionID: e.manifestUUID}},
		Do: []TransactionChange{{Move: "s3://b/a", To: "s3://c/a", IfMatch: e.etag}}})
	if err != nil || res.Written != 1 || res.Removed != 1 {
		t.Fatal(res, err)
	}
	rep, err := s.Verify(true)
	if err != nil || !rep.OK() {
		t.Fatal(err, rep)
	}
}

// Random transactions among ordinary changes, prunes, seals, folds, checkpoints and reopens: contents equal the model, and every
// way to open the store gives the state, sequences and version IDs included, that its original frames give.
func TestDF188Model(t *testing.T) {
	df144Small(t, 97)
	for _, x := range []struct {
		part int
		mode string
	}{{60, "txn"}, {700, "txn"}, {200 << 10, "txn"}, {60, "split"}} {
		t.Run(fmt.Sprintf("%d-%s", x.part, x.mode), func(t *testing.T) {
			df188Parts(t, x.part)
			t.Setenv("ZEROS3_PUBLICATION", x.mode)
			l := newDF144Load(t, uint64(x.part))
			t.Cleanup(func() { l.s.Close() })
			mustOK(t, l.s.CreateBucket("c"))
			m, r := newDF188Model(), rand.New(rand.NewPCG(188, uint64(x.part)))
			key := func() string {
				return fmt.Sprintf("%c/%c/%c/k%d", "bc"[r.IntN(2)], 'p'+rune(r.IntN(3)), 'x'+rune(r.IntN(2)), r.IntN(5))
			}
			prefix := func() string { k := key(); return k[:[]int{4, 4, 6}[r.IntN(3)]] }
			note := func(k string) { b, k, _ := strings.Cut(k, "/"); l.keys[[2]string{b, k}] = true }
			applied, refused := 0, 0
			for i := range 700 {
				switch y := r.IntN(20); {
				case y < 7:
					k := key()
					b, kk, _ := strings.Cut(k, "/")
					o := df188Object{fmt.Sprintf("put %d", i), "text/odd", "null"}
					_, err := l.s.PutObject(b, kk, []byte(o.body), o.contentType, nil)
					mustOK(t, err)
					m.put(k, o)
					note(k)
				case y < 8:
					k := key()
					b, kk, _ := strings.Cut(k, "/")
					mustOK(t, l.s.DeleteObject(b, kk))
					m.del(k)
				case y < 17:
					var q TransactionRequest
					for range 1 + r.IntN(3) {
						c := TransactionChange{}
						switch r.IntN(8) {
						case 0, 1:
							c.Put, c.Text, c.ContentType = "s3://"+key(), df188Text(fmt.Sprintf("txn %d %d", i, r.IntN(1e6))), "x/y"
						case 2:
							c.Copy, c.To = "s3://"+key(), "s3://"+key()
						case 3:
							c.Move, c.To = "s3://"+key(), "s3://"+key()
						case 4:
							c.Delete = "s3://" + key()
						case 5:
							c.CopyPrefix, c.To, c.Replace = "s3://"+prefix(), "s3://"+prefix(), r.IntN(3) > 0
						case 6:
							c.MovePrefix, c.To, c.Replace = "s3://"+prefix(), "s3://"+prefix(), r.IntN(3) > 0
						case 7:
							if r.IntN(3) == 0 {
								c.DeletePrefix = "s3://" + prefix()
							} else {
								c.Delete = "s3://" + key()
							}
						}
						q.Do = append(q.Do, c)
					}
					long := false
					next := m.clone()
					next.transact(q)
					for k := range next.cur {
						note(k)
						long = long || len(k) > 60
					}
					if long || len(next.cur) > 200 { // copies below copies
						q.Do = []TransactionChange{{DeletePrefix: "s3://" + prefix()}}
					}
					at := l.s.journal.end.Load()
					if df188Do(t, l.s, m, q); l.s.journal.end.Load() > at {
						applied++
					} else {
						refused++
					}
				case y < 18 && i%5 == 0:
					keep := r.IntN(3)
					l.s.maintPruneHistory(keep)
					for k, h := range m.hist {
						m.hist[k] = h[max(0, len(h)-keep):]
					}
				case y == 18:
					l.seal()
				case i%4 == 0:
					mustOK(t, l.s.nsConsolidate(true))
				}
				if i%175 == 174 {
					df188Check(t, fmt.Sprint("step ", i), l.s, m)
					l.check(fmt.Sprint("step ", i))
					df188Check(t, fmt.Sprint("reopened at step ", i), l.s, m)
				}
			}
			for i := range 400 { // so that a fold has something to take
				mustOK(t, func() error { _, err := l.s.PutObject("b", "busy", fmt.Append(nil, i), "", nil); return err }())
				m.put("b/busy", df188Object{fmt.Sprint(i), "", "null"})
				l.keys[[2]string{"b", "busy"}] = true
			}
			l.s.maintPruneHistory(1)
			for k, h := range m.hist {
				m.hist[k] = h[max(0, len(h)-1):]
			}
			l.seal()
			l.seal()
			l.check("folded")
			runs, _ := df144Runs(l.s)
			if applied < 100 || refused < 20 || runs == 0 {
				t.Fatalf("%d applied, %d refused, %d runs", applied, refused, runs)
			}
			df188Check(t, "folded", l.s, m)
			rep, err := l.s.Verify(true)
			if err != nil || !rep.OK() {
				t.Fatal(err, rep)
			}
			mustOK(t, l.s.Close())
			if _, err := unsealJournalStore(l.dir); err != nil { // a journal without runs or transactions
				t.Fatal(err)
			}
			l.s = df188Open(t, l.dir)
			df188Check(t, "unsealed", l.s, m)
			if l.s.hasFeature(transactionFeature) || l.s.hasFeature(journalFoldFeature) {
				t.Fatal("the plain journal still carries the fences")
			}
			df188Do(t, l.s, m, TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/", To: "s3://c/all/"}}})
			mustOK(t, l.s.Close())
			l.s = df188Open(t, l.dir)
			df188Check(t, "and again", l.s, m)
		})
	}
}

// df188Fill makes n objects below b/from/ in one transaction or more.
func df188Fill(t *testing.T, s *Store, m *df188Model, n int) {
	t.Helper()
	var q TransactionRequest
	for i := range n {
		q.Do = append(q.Do, TransactionChange{Put: fmt.Sprintf("s3://b/from/%05d", i), Text: df188Text(fmt.Sprint("o", i)), ContentType: "text/plain"})
	}
	df188Do(t, s, m, q)
}

const df188KillEnv = "ZEROS3_DF188_KILL"

// A process killed anywhere in a transaction of several parts and several units leaves the state before or the one after, and a store
// that goes on: it writes, seals, folds and opens again.
func TestDF188Killed(t *testing.T) {
	df144Small(t, 1<<20)
	change := TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/from/", To: "s3://b/to/"}, {Put: "s3://b/POINTER", Text: df188Text("to"), ContentType: "x/y"}}}
	if v := os.Getenv(df188KillEnv); v != "" {
		var point string
		var nth, part int
		fmt.Sscanf(v, "%s %d %d", &point, &nth, &part)
		transactionPartBytes = part
		s, err := OpenStore(os.Getenv("ZEROS3_DF188_STORE"))
		mustOK(t, err)
		testHook = func(p string) {
			if p == point {
				if nth--; nth == 0 {
					syscall.Kill(os.Getpid(), syscall.SIGKILL)
				}
			}
		}
		_, err = s.Transact(context.Background(), change)
		t.Fatalf("missed the cut: %v", err)
	}
	type cut struct {
		point string
		nth   int
		mode  string
		part  int
	}
	var cuts []cut
	for _, p := range []string{hookTransactionPlanned, hookSegBeforeWrite, hookSegAfterWrite, hookSegAfterSync, hookTxnUnitDurable, hookAfterJournalWriteBeforeSync, hookAfterJournalSync} {
		cuts = append(cuts, cut{p, 1, "txn", 900})
	}
	for _, p := range []string{hookTransactionPlanned, hookAfterJournalWriteBeforeSync, hookAfterJournalSync} {
		cuts = append(cuts, cut{p, 1, "split", 900})
	}
	for _, c := range cuts {
		t.Run(c.point+"-"+c.mode, func(t *testing.T) {
			t.Setenv("ZEROS3_PUBLICATION", c.mode)
			dir := filepath.Join(t.TempDir(), "s")
			s, before := df188Open(t, dir), newDF188Model()
			mustOK(t, s.CreateBucket("b"))
			df188Fill(t, s, before, 120)
			mustOK(t, s.Close())
			child := exec.Command(os.Args[0], "-test.run=^TestDF188Killed$")
			child.Env = append(os.Environ(), fmt.Sprintf("%s=%s %d %d", df188KillEnv, c.point, c.nth, c.part), "ZEROS3_DF188_STORE="+dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL: %v\n%s", err, out)
			}
			after := before.clone()
			after.transact(change)
			s = df188Open(t, dir)
			m := before
			if df188Diff(t, s, before) != "" {
				df188Check(t, "neither the state before nor after", s, after)
				m = after
			}
			if done := c.point == hookAfterJournalSync || c.point == hookTxnUnitDurable; done != (m == after) && c.point != hookSegAfterWrite && c.point != hookSegAfterSync && c.point != hookAfterJournalWriteBeforeSync {
				t.Fatalf("applied: %v", m == after)
			}
			df188GoOn(t, s, dir, m)
		})
	}
}

// df188GoOn uses a store after a crash.
func df188GoOn(t *testing.T, s *Store, dir string, m *df188Model) {
	t.Helper()
	for i := range 60 {
		df188Do(t, s, m, TransactionRequest{Do: []TransactionChange{{Put: "s3://b/on", Text: df188Text(fmt.Sprint(i))}, {Put: "s3://b/on2", Text: df188Text(fmt.Sprint(-i))}}})
		for _, k := range []string{"b/on", "b/on2"} { // the engine's type for a put without one
			o := m.cur[k]
			o.contentType = "application/octet-stream"
			m.cur[k] = o
		}
	}
	df188Check(t, "going on", s, m)
	for range 2 {
		rep, err := s.maintainJournalSeal(1)
		if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
			t.Fatal(err, rep.Fold)
		}
	}
	mustOK(t, s.Close())
	for _, mode := range []string{"off", ""} {
		t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", mode)
		s = df188Open(t, dir)
		df188Check(t, "opened again", s, m)
		mustOK(t, s.nsConsolidate(true))
		mustOK(t, s.Close())
	}
}

// Every length at which a journal can end inside a transaction, in both ways of publication: what is cut off means nothing.
func TestDF188CutJournal(t *testing.T) {
	df188Parts(t, 90)
	df144Small(t, 1<<20)
	t.Setenv("ZEROS3_PUBLICATION", "split")
	dir := filepath.Join(t.TempDir(), "s")
	s, before := df188Open(t, dir), newDF188Model()
	mustOK(t, s.CreateBucket("b"))
	df188Fill(t, s, before, 6)
	from := s.journal.end.Load()
	after := before.clone()
	df188Do(t, s, after, TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/from/", To: "s3://b/to/"}}})
	to := s.journal.end.Load()
	log, err := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
	mustOK(t, err)
	var ends []int64
	_, _, err = scanJournalFrames(bytes.NewReader(log[:to]), 0, to, 0, false, func(rec journalRecord) error { return nil })
	mustOK(t, err)
	for at := from; at < to; {
		at += journalHeaderSize + int64(log[at+16])<<24 + int64(log[at+17])<<16 + int64(log[at+18])<<8 + int64(log[at+19]) + 4
		ends = append(ends, at)
	}
	if len(ends) < 4 || ends[len(ends)-1] != to {
		t.Fatalf("%d parts", len(ends))
	}
	mustOK(t, s.Close())
	try := func(cut int64) {
		t.Helper()
		c := filepath.Join(t.TempDir(), "c")
		mustOK(t, os.CopyFS(c, os.DirFS(dir)))
		mustOK(t, os.Truncate(filepath.Join(c, "journal", "visibility.log"), cut))
		os.Remove(filepath.Join(c, "journal", journalWatermarkName)) // as if it had not reached the disk
		s := df188Open(t, c)
		if cut == to {
			df188Check(t, "whole", s, after)
		} else {
			df188Check(t, fmt.Sprintf("cut at %d of [%d, %d)", cut, from, to), s, before)
			if s.journal.end.Load() != cut {
				t.Fatalf("the parts were not kept: %d, want %d", s.journal.end.Load(), cut)
			}
			df188GoOn(t, s, c, before.clone())
			return
		}
		mustOK(t, s.Close())
	}
	for _, e := range append([]int64{from}, ends...) {
		try(e)
	}
}

// Publication by units: a transaction larger than one unit, and larger than one segment commit, is several that a crash may cut between.
func TestDF188Units(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "txn")
	dir := filepath.Join(t.TempDir(), "s")
	s := df188Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	const n = 24000
	at := s.journal.end.Load()
	df188Names(t, s, n)
	if got := s.journal.end.Load() - at; got < txnBatchBytes {
		t.Fatalf("the group is only %d bytes", got)
	}
	units, seq := s.txnUnits.Load(), s.journal.nextSeq
	res, err := s.Transact(context.Background(), df188Move("from/", "to/"))
	mustOK(t, err)
	parts, used := s.journal.nextSeq-seq, s.txnUnits.Load()-units
	if a, b := df188Sides(t, s); res.Written != n || res.Removed != n || a != 0 || b != n || parts < 10 || uint64(used) != parts {
		t.Fatalf("%+v: %d and %d keys, %d parts, %d units", res, a, b, parts, used)
	}
	// A crash after the first segment commit: its units are durable, the rest never was.
	count := 0
	testHook = func(p string) {
		if p == hookSegAfterSync {
			if count++; count == 1 {
				panic("cut")
			}
		}
	}
	func() {
		defer func() { recover(); testHook = nil }()
		s.Transact(context.Background(), df188Move("to/", "from/"))
	}()
	if count == 0 {
		t.Fatal("no cut")
	}
	s.Close()
	s = df188Open(t, dir)
	if a, b := df188Sides(t, s); a != 0 || b != n || s.txnRedone == 0 {
		t.Fatalf("after the cut: %d and %d keys, %d units restored", a, b, s.txnRedone)
	}
	_, err = s.Transact(context.Background(), df188Move("to/", "from/"))
	mustOK(t, err)
	mustOK(t, s.Close())
	s = df188Open(t, dir)
	if a, b := df188Sides(t, s); a != n || b != 0 {
		t.Fatalf("after the second try: %d and %d keys", a, b)
	}
	// Without room for the second segment commit the first is durable already: nothing else may take its place in the journal.
	write, writes := segWriteAt, 0
	segWriteAt = func(f *os.File, b []byte, off int64) (int, error) {
		if writes++; writes == 2 {
			return 0, syscall.ENOSPC
		}
		return write(f, b, off)
	}
	_, err = s.Transact(context.Background(), df188Move("from/", "to/"))
	segWriteAt = write
	if err == nil || writes < 2 {
		t.Fatalf("no failure in %d writes", writes)
	}
	if _, err := s.PutObject("b", "next", []byte("x"), "", nil); err == nil {
		t.Fatal("a write took the offset of durable units")
	}
	if a, b := df188Sides(t, s); a != n || b != 0 {
		t.Fatalf("after the failure: %d and %d keys", a, b)
	}
	s.Close()
	s = df188Open(t, dir)
	if a, b := df188Sides(t, s); a != n || b != 0 {
		t.Fatalf("reopened after the failure: %d and %d keys", a, b)
	}
	mustOK2(s.PutObject("b", "next", []byte("x"), "", nil))
	rep, err := s.Verify(false)
	if err != nil || !rep.OK() {
		t.Fatal(err, rep)
	}
}

// df188Names makes n objects with long names below b/from/, in one group.
func df188Names(t *testing.T, s *Store, n int) {
	t.Helper()
	e, err := s.PutObject("b", "one", []byte("v"), "text/plain", nil)
	mustOK(t, err)
	_, man, err := s.HeadObject("b", "one")
	mustOK(t, err)
	reqs := make([]*rootCommitReq, n)
	for i := range reqs {
		reqs[i] = &rootCommitReq{bucket: "b", key: fmt.Sprintf("from/%x%s%d", i*7919%n, strings.Repeat("long/", 18), i), manUUID: e.manifestUUID, manSHA: e.manifestSHA256, man: man}
	}
	s.submitRootCommits(reqs)
	mustOK(t, reqs[0].err)
}

func df188Move(a, b string) TransactionRequest {
	return TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/" + a, To: "s3://b/" + b}}}
}

func df188Sides(t *testing.T, s *Store) (from, to int) {
	t.Helper()
	for _, k := range df184Keys(t, s, "b") {
		if strings.HasPrefix(k, "from/") {
			from++
		} else if strings.HasPrefix(k, "to/") {
			to++
		}
	}
	return from, to
}

// A host crash takes any part of the journal's unsynced end: the units give back every byte of an acknowledged transaction.
func TestDF188Restored(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "txn")
	dir := filepath.Join(t.TempDir(), "s")
	s := df188Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	const n = 6000
	df188Names(t, s, n)
	from, units := s.journal.end.Load(), s.txnUnits.Load()
	mustOK2(s.Transact(context.Background(), df188Move("from/", "to/")))
	to := s.journal.end.Load()
	if used := s.txnUnits.Load() - units; used < 4 {
		t.Fatalf("%d units", used)
	}
	img := df56Image(t, dir, -1)
	df144Small(t, 1<<20)
	foldLag = 300 << 10 // more than a prune frame
	s.maintPruneHistory(0)
	mustOK(t, s.nsConsolidate(true))
	for range 2 { // the first seal must cut where a fold can begin, although a few frames hold all that is superseded
		mustOK2(s.maintainJournalSeal(1))
	}
	if runs, _ := df144Runs(s); runs == 0 || s.journal.log.st.Load().lastRun().Size > 2*(to-from)/3 {
		t.Fatal("the moved names' history did not fold")
	}
	mustOK(t, s.Close())
	for _, at := range []int64{0, 1, 2, 5, 9} {
		c := df56Image(t, img, -1)
		mustOK(t, os.Truncate(filepath.Join(c, "journal", "visibility.log"), from+(to-from)*at/10))
		s := df188Open(t, c)
		if a, b := df188Sides(t, s); a != 0 || b != n || s.txnRedone == 0 || s.journal.end.Load() != to {
			t.Fatalf("cut at %d/10: %d and %d keys, %d units restored", at, a, b, s.txnRedone)
		}
		mustOK(t, s.Close())
	}
}

// Readers see all of a transaction or nothing of it: listings, the live store, and processes that open it beside its owner.
func TestDF188Readers(t *testing.T) {
	df188Parts(t, 200)
	dir := filepath.Join(t.TempDir(), "s")
	s, m := df188Open(t, dir), newDF188Model()
	mustOK(t, s.CreateBucket("b"))
	const n = 40
	df188Fill(t, s, m, n)
	var stop atomic.Bool
	var wg sync.WaitGroup
	var looks atomic.Int64
	look := func(s *Store) error {
		s.mu.Lock()
		v, release, err := s.nsObjectView("b\x00")
		s.mu.Unlock()
		if err != nil {
			return err
		}
		defer release()
		sides := map[string]int{}
		for v.next() {
			side, _, _ := strings.Cut(string(v.key), "/")
			sides[side]++
		}
		looks.Add(1)
		if v.err != nil || len(sides) != 1 || sides["b\x00from"]+sides["b\x00to"] != n {
			return fmt.Errorf("%v %v", sides, v.err)
		}
		return nil
	}
	fail := make(chan error, 4)
	for i := range 3 {
		wg.Go(func() {
			for !stop.Load() {
				var err error
				if i > 0 {
					err = look(s)
				} else if o, oerr := OpenStoreShared(dir); oerr != nil {
					err = oerr
				} else {
					err = look(o)
					o.Close()
				}
				if err != nil {
					select {
					case fail <- err:
					default:
					}
					return
				}
			}
		})
	}
	sides := []string{"from/", "to/"}
	for i := range 150 {
		if _, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/" + sides[i%2], To: "s3://b/" + sides[1-i%2]}}}); err != nil {
			t.Fatal(err)
		}
	}
	stop.Store(true)
	wg.Wait()
	select {
	case err := <-fail:
		t.Fatal(err)
	default:
	}
	if looks.Load() < 100 {
		t.Fatalf("%d looks", looks.Load())
	}
}

// df188Lab is a server with a client's view of transactions.
func (l *df146Lab) txn(id, body string) df146Reply {
	l.t.Helper()
	h := map[string]string{"Content-Type": "application/json"}
	if id != "" {
		h[operationIDHeader] = id
	}
	resp := doSignedRequest(l.t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, zeros3TransactionPath, []byte(body), h)
	defer resp.Body.Close()
	var b bytes.Buffer
	b.ReadFrom(resp.Body)
	return df146Reply{resp.StatusCode, b.String(), resp.Header.Get(operationHeader), resp.Header}
}

// A transaction sent again gets its first reply and changes nothing: at once, after restarts with and without a checkpoint, from
// folded history, and after everything it wrote has changed.
func TestDF188Receipts(t *testing.T) {
	df144Small(t, 1<<20)
	df188Parts(t, 80)
	l := newDF146Lab(t)
	const one = `{"transaction_version":1,"do":[{"put":"s3://b/a","text":"1"},{"put":"s3://b/b","text":"2"},{"move_prefix":"s3://b/in/","to":"s3://b/out/"}]}`
	for i := range 9 {
		l.must("PUT", fmt.Sprint("in/", i), []byte("x"), nil)
	}
	id := newUUIDv7()
	first := l.txn(id, one)
	l.want("first", first, 200, operationApplied)
	again := func(what string) {
		t.Helper()
		at := l.srv.store.journal.end.Load()
		r := l.txn(id, one)
		l.want(what, r, 200, operationReplayed)
		if a, b := strings.Replace(first.body, `"applied"`, `"replayed"`, 1), r.body; a != b || l.srv.store.journal.end.Load() != at {
			t.Fatalf("%s: %s, want %s", what, b, a)
		}
	}
	again("at once")
	l.must("PUT", "a", []byte("later"), nil)
	l.must("DELETE", "out/3", nil, nil)
	l.must("PUT", "in/0", []byte("the source is back"), nil)
	again("after changes")
	l.reopen()
	again("reopened")
	l.checkpointed()
	again("read from the journal")
	l.want("another request", l.txn(id, strings.Replace(one, "1\"", "3\"", 1)), 400, "")
	if r := l.txn(id, strings.Replace(one, "1\"", "3\"", 1)); !strings.Contains(r.body, "IdempotencyParameterMismatch") {
		t.Fatal(r.body)
	}
	for i := range 400 {
		l.must("PUT", "busy", fmt.Append(nil, i), nil)
	}
	l.srv.store.maintPruneHistory(0)
	for range 2 {
		mustOK(t, l.srv.store.nsConsolidate(true))
		l.must("PUT", "busy", nil, nil)
		rep, err := l.srv.store.maintainJournalSeal(1)
		if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
			t.Fatal(err, rep.Fold)
		}
	}
	if runs, _ := df144Runs(l.srv.store); runs == 0 {
		t.Fatal("nothing was folded")
	}
	l.checkpointed()
	again("read from folded history")
	if got := string(l.get("a")); got != "later" {
		t.Fatalf("a repeated transaction wrote: %q", got)
	}
	// A refusal is not remembered, and an ID older than the window is not run.
	id2 := newUUIDv7()
	refused := `{"transaction_version":1,"if":[{"object":"s3://b/gate","exists":true}],"do":[{"put":"s3://b/g","text":"1"}]}`
	l.want("refused", l.txn(id2, refused), 412, operationNotApplied)
	l.must("PUT", "gate", nil, nil)
	l.want("now it holds", l.txn(id2, refused), 200, operationApplied)
	l.want("nothing to do", l.txn(newUUIDv7(), `{"transaction_version":1,"do":[{"delete":"s3://b/none"}]}`), 200, operationNoChange)
	l.want("old", l.txn(df146ID(25*time.Hour), one), 409, operationUnknown)
	for body, code := range map[string]int{
		`{"transaction_version":4,"do":[{"delete":"s3://b/x"}]}`:                  400,
		`{"transaction_version":1,"do":[{"delete":"s3://b/x","unless":"y"}]}`:     400,
		`{"transaction_version":1,"do":[{"copy":"s3://b/none","to":"s3://b/x"}]}`: 404,
		`{"transaction_version":1,"do":[{"delete":"s3://none/x"}]}`:               404,
		`{"transaction_version":1,"dry_run":true,"do":[{"delete":"s3://b/a"}]}`:   200,
	} {
		if r := l.txn("", body); r.code != code {
			t.Fatalf("%s: %d %s, want %d", body, r.code, r.body, code)
		}
	}
	if string(l.get("a")) != "later" {
		t.Fatal("a dry run deleted")
	}
	// The client keeps asking until it knows.
	f := &df146Lossy{h: l.srv}
	f.set(func(r *http.Request) bool { return r.URL.Path == zeros3TransactionPath && f.sent[r.URL.Path] < 3 })
	l.ts.Config.Handler = f
	old := peerRetryDelay
	peerRetryDelay = time.Millisecond
	defer func() { peerRetryDelay = old }()
	cfg := syncClientConfig{Endpoint: l.ts.URL, Region: l.signer.region, Creds: Credentials{AccessKeyID: l.signer.accessKey, SecretAccessKey: l.signer.secretKey}}
	res, err := postTransaction(cfg, &TransactionRequest{Do: []TransactionChange{{Move: "s3://b/b", To: "s3://b/b2"}}}, "")
	if err != nil || res.Operation != operationReplayed || res.Written != 1 {
		t.Fatal(res, err)
	}
}

// Budgets count a transaction as a whole, and an owner's view reaches the owner's buckets.
func TestDF188Scopes(t *testing.T) {
	s, _, _ := df186Store(t, `{"name":"x","members":["b"],"max_objects":4,"max_bytes":"1000"},{"name":"y","members":["c"],"max_bytes":"10"}`, "b", "c", "free")
	do := func(want bool, l ...TransactionChange) {
		t.Helper()
		_, err := s.Transact(context.Background(), TransactionRequest{Do: l})
		var be *budgetError
		if (err == nil) != want || err != nil && !errors.As(err, &be) {
			t.Fatal(err)
		}
		for _, n := range []string{"x", "y"} {
			b := map[string]string{"x": "b", "y": "c"}[n]
			used, held := df186Use(s, n)
			c := df186Count(t, s, func(bucket, _ string) bool { return bucket == b })
			for _, k := range []int{budBytes, budObjects, budRetained} {
				if used[k] != c[k] || held[k] != 0 {
					t.Fatalf("scope %s: %v held %v, the namespace has %v", n, used, held, c)
				}
			}
		}
	}
	put := func(k string) TransactionChange {
		return TransactionChange{Put: "s3://" + k, Text: df188Text("12345678")}
	}
	do(true, put("b/d/1"), put("b/d/2"), put("b/d/3"), put("b/d/4"))
	do(true, TransactionChange{MovePrefix: "s3://b/d/", To: "s3://b/e/"}) // the scope is full, and stays as full
	do(false, TransactionChange{CopyPrefix: "s3://b/e/", To: "s3://b/f/"})
	do(false, TransactionChange{MovePrefix: "s3://b/e/", To: "s3://c/e/"})
	do(true, TransactionChange{Move: "s3://b/e/1", To: "s3://c/1"}, put("b/new"))
	do(true, TransactionChange{DeletePrefix: "s3://b/"}, TransactionChange{CopyPrefix: "s3://b/e/", To: "s3://free/"}, TransactionChange{Delete: "s3://c/1"}, put("c/2"))

	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:c"}})
	l := &df146Lab{newDF143Lab(t, s), s.root}
	send := func(body string) (int, string) {
		t.Helper()
		resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, zeros3OwnerPrefix+"o"+zeros3TransactionPath, []byte(body), nil)
		defer resp.Body.Close()
		var b bytes.Buffer
		b.ReadFrom(resp.Body)
		return resp.StatusCode, b.String()
	}
	if r := l.txn(newUUIDv7(), `{"transaction_version":1,"do":[{"put":"s3://c/9","text":"too much for y"}]}`); r.code != 403 || r.outcome != operationNotApplied || !strings.Contains(r.body, "QuotaExceeded") {
		t.Fatalf("over the budget: %+v", r)
	}
	if code, b := send(`{"transaction_version":1,"do":[{"move":"s3://c/2","to":"s3://c/3"}]}`); code != 200 {
		t.Fatal(code, b)
	}
	for _, body := range []string{`{"transaction_version":1,"do":[{"copy":"s3://free/2","to":"s3://c/4"}]}`, `{"transaction_version":1,"do":[{"copy":"s3://c/3","to":"s3://free/9"}]}`,
		`{"transaction_version":1,"if":[{"empty":"s3://free/"}],"do":[{"delete":"s3://c/3"}]}`} {
		if code, b := send(body); code != 404 || !strings.Contains(b, "NoSuchBucket") {
			t.Fatalf("%s: %d %s", body, code, b)
		}
	}
	s.ownFence(mustFind(t, s, "o"), true)
	if _, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Delete: "s3://c/3"}}}); !errors.Is(err, errSlowDown) {
		t.Fatalf("a fenced bucket changed: %v", err)
	}
}

func mustFind(t *testing.T, s *Store, name string) *owner {
	t.Helper()
	o, err := s.ownFind(name)
	mustOK(t, err)
	return o
}

// What follows the store by its journal or by the keys that change follows transactions: marks beside running ones, the live graph,
// snapshots made from logs, the changed keys of a cursor, and collection, which takes what nothing holds and no more.
func TestDF188Followers(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // as DF49's: the graph is admitted only without authority bodies
	df49Verify(t)
	df182Small(t)
	df188Parts(t, 300)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	m, r := newDF188Model(), rand.New(rand.NewPCG(188, 49))
	n, deltas := 0, 0
	put := func(k string) TransactionChange {
		n++
		return TransactionChange{Put: "s3://" + k, Text: df188Text(fmt.Sprintf("%d %s", n, strings.Repeat("content ", r.IntN(200)))), ContentType: "a/b"}
	}
	round := func() {
		a, b := "pq"[r.IntN(2):][:1], "pq"[r.IntN(2):][:1]
		q := TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/" + a + "/", To: "s3://c/" + b + "/", Replace: true}}}
		if r.IntN(2) == 0 {
			q.Do[0] = TransactionChange{MovePrefix: "s3://c/" + a + "/", To: "s3://b/" + b + "/", Replace: true}
		}
		for range 5 {
			q.Do = append(q.Do, put(fmt.Sprintf("b/new/%d/%d", n, r.IntN(9))))
		}
		df188Do(t, s, m, q)
		var l TransactionRequest
		for range 12 {
			l.Do = append(l.Do, put(fmt.Sprintf("%c/%c/%d", "bc"[r.IntN(2)], "pq"[r.IntN(2)], n)))
		}
		df188Do(t, s, m, l)
	}
	round()
	round()
	snaps := map[string]map[string]string{}
	for i := range 14 {
		from := s.projectionCursor()
		before := maps.Clone(m.cur)
		rr, rep := df49MarkDuring(t, s, true, round) // transactions between the mark's first and last look at the journal
		if rep.GraphMark == "delta" {
			deltas++
		}
		rr, _ = df49Mark(t, s, true)
		df49Check(t, s, fmt.Sprint("round ", i), rr)
		keys, err := projectionChangedKeys(s.journal.log, projectionScope{bucket: "c"}, from, s.projectionCursor())
		mustOK(t, err)
		for _, l := range []map[string]df188Object{before, m.cur} {
			for k, o := range l {
				if c, ok := strings.CutPrefix(k, "c/"); ok && (before[k] != o || m.cur[k] != o) && !slices.Contains(keys, c) {
					t.Fatalf("%s changed and is not among %d keys", k, len(keys))
				}
			}
		}
		end, _ := s.journalEnd()
		roots, _, err := s.journalRoots(from.offset, end, from.seq)
		mustOK(t, err)
		named := map[string]bool{}
		for _, root := range roots {
			named[root.Bucket+"/"+root.Key] = true
		}
		for k, o := range m.cur {
			if before[k] != o && !named[k] {
				t.Fatalf("the roots since the mark began lack %s", k)
			}
		}
		id := df182Snap(t, s, "c", "").SnapshotID
		snaps[id] = map[string]string{}
		for k, o := range m.cur {
			if c, ok := strings.CutPrefix(k, "c/"); ok {
				snaps[id][c] = o.body
			}
		}
		if i%4 == 3 {
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
			for k := range m.hist {
				if strings.HasPrefix(k, "b/") {
					delete(m.hist, k)
				}
			}
			_, err = s.maintainOnline(t.Context(), defaultMaintOptions())
			mustOK(t, err)
			df188Check(t, "collected", s, m)
		}
	}
	if deltas < 8 {
		t.Fatalf("%d delta marks", deltas)
	}
	check := func(what string) {
		t.Helper()
		df188Check(t, what, s, m)
		for id, want := range snaps {
			if !maps.Equal(df182Have(t, s, id), want) {
				t.Fatalf("%s: snapshot %s is not what the bucket held", what, id)
			}
		}
		rep, err := s.Verify(true)
		if err != nil || !rep.OK() {
			t.Fatal(what, err, rep)
		}
	}
	check("online")
	s = df184GC(t, s)
	check("collected offline")
	if s.root != dir {
		t.Fatal(s.root)
	}
}

// A store with transactions says so, a frame without the fence is damage, and parts out of place are refused.
func TestDF188Format(t *testing.T) {
	df188Parts(t, 100)
	s, m := df188Open(t, t.TempDir()), newDF188Model()
	mustOK(t, s.CreateBucket("b"))
	if s.hasFeature(transactionFeature) {
		t.Fatal("fenced before the first transaction")
	}
	at, seq := s.journal.end.Load(), s.journal.nextSeq
	df188Fill(t, s, m, 5)
	df188Do(t, s, m, TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://b/from/", To: "s3://b/to/"}}})
	if !s.hasFeature(transactionFeature) || (storeFormat{Features: []string{transactionFeature}}).unknownFeature() != "" {
		t.Fatal("no fence")
	}
	var recs []journalRecord
	_, _, err := scanJournalRange(s.journal.log, at, s.journal.end.Load(), seq-1, true, func(rec journalRecord) error { recs = append(recs, rec); return nil })
	mustOK(t, err)
	feed := func(recs ...journalRecord) (n int, err error) {
		var g transactionParts
		for _, rec := range recs {
			if err = g.feed(rec, func(journalRecord) error { n++; return nil }); err != nil {
				return n, err
			}
		}
		return n, nil
	}
	first := slices.IndexFunc(recs, func(r journalRecord) bool { h, _, _ := parseTransactionPart(r.payload); return h.part == 1 })
	if n, err := feed(recs...); err != nil || n != 15 {
		t.Fatal(n, err)
	}
	if _, err := feed(recs[first]); !errors.Is(err, errTransactionPart) {
		t.Fatal("a second part alone:", err)
	}
	if _, err := feed(recs[first-1], recs[first+1]); !errors.Is(err, errTransactionPart) {
		t.Fatal("a part is missing:", err)
	}
	if n, err := feed(recs[first-1], recs[first], journalRecord{seq: 1, recType: recordTypeDeleteObjectRoot}); err != nil || n != 1 {
		t.Fatal("a cut transaction before another record:", n, err)
	}
	dir := s.root
	mustOK(t, s.Close())
	rep, err := unsealJournalStore(dir) // nothing was sealed, let alone folded: it is about the transactions
	if err != nil || !rep.Rewritten {
		t.Fatal(rep, err)
	}
	s = df188Open(t, dir)
	df188Check(t, "a journal of single changes", s, m)
	if s.hasFeature(transactionFeature) {
		t.Fatal("still fenced")
	}
	bare := &Store{format: storeFormat{}, buckets: map[string]*bucketEntry{}}
	if err := bare.applyRecord(recs[0]); err == nil || !strings.Contains(err.Error(), "format marker") {
		t.Fatal(err)
	}
	ids := map[[16]byte]bool{}
	for i := range uint64(20000) {
		v := transactionVersion([16]byte{1, 2, 3, 4, 5, 6}, i)
		if k, ms := operationKind(v); ids[v] || k != operationNone || ms != 0x010203040506 {
			t.Fatal("version", i)
		}
		ids[v] = true
	}
}

// What a decoder accepts, it hands on as records that the ordinary decoders accept.
func FuzzDF188Decode(f *testing.F) {
	uuid, e := newUUIDv7(), func(i int) *objectEntry {
		return &objectEntry{manifestUUID: fmt.Sprintf("01900000-0000-7000-8000-%012d", i), size: int64(i), etag: strings.Repeat("ab", 16), contentType: "text/plain"}
	}
	w := transactionWriter{head: transactionHead{sec: 1, nano: 2, receipt: true, reply: []byte("{}")}}
	w.head.txn, _ = nsParseUUID(uuid)
	odd := e(9)
	odd.manifestUUID = "not a UUID"
	w.add("b\x00to/1", e(1), nil, "", "")
	w.add("b\x00from/1", nil, e(1), historyReasonDeleted, "")
	w.add("b\x00x", e(3), e(4), historyReasonOverwritten, "")
	w.add("b\x00y", odd, nil, "", "")
	recs, err := w.frames()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(recs[0].payload)
	f.Add(recs[0].payload[:len(recs[0].payload)-3])
	f.Fuzz(func(t *testing.T, b []byte) {
		transactionPartStat(b)
		var g transactionParts
		h := newFoldHasher()
		g.feed(journalRecord{seq: 7, recType: recordTypeTransaction, payload: b}, func(rec journalRecord) error {
			var row foldRow
			err := h.readFoldRow(rec, &row)
			if rec.recType == recordTypeTransaction {
				if head, rest, perr := parseTransactionPart(rec.payload); perr != nil || !head.receipt || len(rest) != 0 {
					t.Fatal("receipt", perr)
				}
			} else if err == nil && !row.sets {
				t.Fatal("a row that sets nothing")
			}
			return nil
		})
	})
}
