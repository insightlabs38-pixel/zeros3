package main

// DF206: stages (section 16zx3). The oracle is a model written from the documentation: what every live name holds, what the base had, and what is
// staged. It knows nothing of manifests, transactions or records.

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
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type df206Lab struct {
	t   *testing.T
	s   *Store
	p   *df181Pair
	cfg syncClientConfig
	dir string
}

func newDF206Lab(t *testing.T, buckets ...string) *df206Lab {
	t.Helper()
	l := &df206Lab{t: t, dir: filepath.Join(t.TempDir(), "store")}
	l.open()
	for _, b := range buckets {
		mustOK(t, l.s.CreateBucket(b))
	}
	t.Cleanup(func() { l.s.Close() })
	return l
}

func (l *df206Lab) open() {
	l.t.Helper()
	var err error
	l.s, err = OpenStore(l.dir)
	mustOK(l.t, err)
	l.serve()
}

func (l *df206Lab) serve() {
	l.p = df181Servers(l.t, l.s, l.s)
	l.cfg = l.p.cb
	l.cfg.Workers = 4
}

func (l *df206Lab) reopen() { l.t.Helper(); mustOK(l.t, l.s.Close()); l.open() }

func (l *df206Lab) put(bucket, key, body string) {
	l.t.Helper()
	_, err := l.s.PutObject(bucket, key, []byte(body), "text/plain", nil)
	mustOK(l.t, err)
}

func (l *df206Lab) do(q StageRequest) *StageReport {
	l.t.Helper()
	res, err := stageCall(l.cfg, q)
	if err != nil {
		l.t.Fatalf("%s: %v", q.Op, err)
	}
	return res
}

func (l *df206Lab) refused(q StageRequest, code string) {
	l.t.Helper()
	if _, err := stageCall(l.cfg, q); err == nil || !strings.Contains(err.Error(), code) {
		l.t.Fatalf("%s: %v, want %s", q.Op, err, code)
	}
}

func (l *df206Lab) create(scopes ...string) string {
	l.t.Helper()
	id := newStageID()
	if r := l.do(StageRequest{Op: "create", Stage: id, Scopes: scopes}); r.State != stageOpen || r.Present {
		l.t.Fatalf("%+v", r)
	}
	return id
}

// live is what the buckets hold, stages left out.
func df206Live(t *testing.T, s *Store) map[string]string {
	t.Helper()
	out := map[string]string{}
	objs, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range objs {
		if stageOf(o.bucket) == "" {
			_, b, err := s.GetObject(o.bucket, o.key)
			mustOK(t, err)
			out[o.bucket+"/"+o.key] = string(b)
		}
	}
	return out
}

func df206Same(t *testing.T, what string, s *Store, want map[string]string) {
	t.Helper()
	got := df206Live(t, s)
	if !maps.Equal(got, want) {
		for k := range want {
			if got[k] != want[k] {
				t.Errorf("%s: %s is %.20q, want %.20q", what, k, got[k], want[k])
			}
		}
		for k := range got {
			if _, ok := want[k]; !ok {
				t.Errorf("%s: %s is there", what, k)
			}
		}
		t.FailNow()
	}
}

// df206Clean: nothing of any stage is left but the records of the ones named.
func df206Clean(t *testing.T, s *Store, snapshots int, records ...string) {
	t.Helper()
	ids, _ := s.stageIDs()
	slices.Sort(records)
	if !slices.Equal(ids, records) {
		t.Fatalf("stages %v, want %v", ids, records)
	}
	hist, err := s.snapshotHistory()
	mustOK(t, err)
	for _, h := range hist {
		if stageOf(h.bucket) != "" && h.key != stageRecordKey {
			t.Fatalf("history of %s/%s", h.bucket, h.key)
		}
	}
	for _, id := range ids {
		n := 0
		mustOK(t, s.stageRows(id, "", 0, func(StageRow) { n++ }))
		if n > 0 || len(s.ownUploads(stagePrefix+id)) > 0 {
			t.Fatalf("%d rows of %s are left", n, id)
		}
	}
	l, err := s.listSnapshotSummaries()
	mustOK(t, err)
	if len(l) != snapshots {
		t.Fatalf("%d snapshots, want %d", len(l), snapshots)
	}
}

func df206Tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for k, v := range files {
		mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, k)), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(dir, k), []byte(v), 0o644))
	}
	return dir
}

// TestDF206Life: a release is staged by the command's client and by plain S3 requests, seen nowhere, resumed, checked, committed at once,
// repeated, and gone but for what it published.
func TestDF206Life(t *testing.T) {
	l := newDF206Lab(t, "app", "other")
	rng := rand.New(rand.NewPCG(206, 1))
	big := string(df150Bytes(rng, 3<<20))
	want := map[string]string{"app/site/big": big, "app/site/a": "a1", "app/site/gone": "g", "app/elsewhere": "e", "other/x": "x"}
	for k, v := range want {
		b, k, _ := strings.Cut(k, "/")
		l.put(b, k, v)
	}
	id := l.create("s3://app/site", "s3://other")
	if r := l.do(StageRequest{Op: "create", Stage: id, Scopes: []string{"s3://app/site/", "s3://other"}}); !r.Present {
		t.Fatal("made twice")
	}
	l.refused(StageRequest{Op: "create", Stage: id, Scopes: []string{"s3://app"}}, "something else")
	l.refused(StageRequest{Op: "commit", Stage: id}, "nothing is staged")

	next := big[:1<<20] + "inserted" + big[1<<20:]
	dir := df206Tree(t, map[string]string{"big": next, "a": "a1", "new/deep": "n"})
	res, err := stagePut(l.cfg, id, dir, "s3://app/site", true)
	mustOK(t, err)
	if res.Sent != 2 || res.Kept != 1 || res.Deletions != 1 || res.Uploaded > 600_000 {
		t.Fatalf("%+v", res)
	}
	res, err = stagePut(l.cfg, id, dir, "s3://app/site", true)
	mustOK(t, err)
	if res.Sent != 0 || res.Resumed != 2 || res.Uploaded != 0 {
		t.Fatalf("again: %+v", res)
	}
	mustOK(t, os.WriteFile(filepath.Join(dir, "new/deep"), []byte("m"), 0o644))
	res, err = stagePut(l.cfg, id, dir, "s3://app/site", true)
	mustOK(t, err)
	if res.Sent != 1 || res.Resumed != 1 {
		t.Fatalf("another content of the same size: %+v", res)
	}
	// An S3 client's multipart upload.
	bucket := stagePrefix + id
	up, err := l.s.CreateMultipartUpload(bucket, "other/multi", "x/y", nil)
	mustOK(t, err)
	part, err := l.s.UploadPart(bucket, "other/multi", up, 1, []byte(big))
	mustOK(t, err)
	_, _, err = l.s.CompleteMultipartUpload(bucket, "other/multi", up, []completedPart{{1, part}})
	mustOK(t, err)
	l.do(StageRequest{Op: "edit", Stage: id, Delete: []string{"s3://other/x"}})
	df206Same(t, "staged", l.s, want)

	l.reopen()
	r := l.do(StageRequest{Op: "check", Stage: id})
	if !r.Ready || r.Objects != 3 || r.Deletions != 2 || r.Verified < 3<<20 || r.Superseded != 0 || r.Plan.Written != 3 || r.Plan.Removed != 2 {
		t.Fatalf("%+v %+v", r, r.Plan)
	}
	df206Same(t, "checked", l.s, want)
	l.refused(StageRequest{Op: "commit", Stage: id, Prepared: strings.Repeat("0", 64)}, "not what was checked")
	df206Same(t, "refused", l.s, want)
	_, err = l.s.CreateMultipartUpload(bucket, "other/unfinished", "", nil)
	mustOK(t, err)
	done := l.do(StageRequest{Op: "commit", Stage: id, Prepared: r.Prepared})
	want = map[string]string{"app/site/big": next, "app/site/a": "a1", "app/site/new/deep": "m", "app/elsewhere": "e", "other/multi": big}
	if done.State != stageCommitted || done.Commit.Written != 3 || done.Commit.Removed != 2 || done.Commit.Bytes != int64(len(next)+len(big)+1) || done.Objects != 0 || done.Superseded != 0 {
		t.Fatalf("%+v %+v", done, done.Commit)
	}
	df206Same(t, "committed", l.s, want)
	df206Clean(t, l.s, 0, id)
	if e, _, err := l.s.HeadObject("app", "site/big"); err != nil || e.contentType != "text/plain" {
		t.Fatal(e.contentType, err)
	}
	if v, _, err := l.s.ListVersions("app", "site/gone"); err != nil || len(v) != 1 {
		t.Fatal("what was deleted is no retained version", v, err)
	}
	if _, err := l.s.PutObject(bucket, "app/site/late", nil, "", nil); !errors.Is(err, errSlowDown) {
		t.Fatalf("a write to a committed stage: %v", err)
	}
	l.reopen()
	l.s.stageSweep(context.Background(), time.Now())
	if _, err := l.s.PutObject(bucket, "app/site/late", nil, "", nil); !errors.Is(err, errSlowDown) {
		t.Fatalf("after a restart: %v", err)
	}
	again := l.do(StageRequest{Op: "commit", Stage: id})
	if !again.Present || !reflect.DeepEqual(again.Commit, done.Commit) {
		t.Fatalf("%+v", again.Commit)
	}
	l.refused(StageRequest{Op: "edit", Stage: id, Delete: []string{"s3://other/x"}}, "is committed")
	df206Same(t, "repeated", l.s, want)
	l.do(StageRequest{Op: "discard", Stage: id})
	l.refused(StageRequest{Op: "discard", Stage: id}, "NoSuchStage")
	df206Clean(t, l.s, 0)
	df206Same(t, "discarded", l.s, want)
	mustOK(t, l.s.Close())
	df158Verify(t, l.dir)
	l.open()
}

// df206Stage is a stage as the documentation has it.
type df206Stage struct {
	scope string // BUCKET/PREFIX/
	base  map[string]string
	born  map[string]int // the version of every base name
	put   map[string]string
	kept  map[string]int // of put, those that are a version the base had: they come back as that version
	gone  map[string]bool
	whole bool
	stale bool
}

// TestDF206Model runs stages against each other and against writers beside them.
func TestDF206Model(t *testing.T) {
	commits, conflicts := 0, 0
	for seed := range uint64(6) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			a, b := df206Random(t, seed)
			commits, conflicts = commits+a, conflicts+b
		})
	}
	if commits < 60 || conflicts < 20 {
		t.Fatalf("%d commits and %d conflicts show little", commits, conflicts)
	}
}

func df206Random(t *testing.T, seed uint64) (commits, conflicts int) {
	if seed%2 == 0 { // the bases are catalogs, read by the names asked for
		df191Set(t, &snapCatMin, 1)
	}
	rng := rand.New(rand.NewPCG(206, seed))
	l := newDF206Lab(t, "b", "c")
	live, version, clock := map[string]string{}, map[string]int{}, 0
	stages, order := map[string]*df206Stage{}, []string{} // order: as they were made, since IDs are random
	name := func(scope string) string { return scope + fmt.Sprint("k", rng.IntN(12)) }
	set := func(k, v string) { clock++; live[k], version[k] = v, clock }
	del := func(k string) {
		if _, ok := live[k]; ok {
			clock++
			delete(live, k)
			version[k] = clock
		}
	}
	take := func(g *df206Stage) {
		g.base, g.born = map[string]string{}, map[string]int{}
		for k, v := range live {
			if strings.HasPrefix(k, g.scope) {
				g.base[k], g.born[k] = v, version[k]
			}
		}
	}
	scopes := []string{"b/p/", "b/q/", "c/"}
	for step := range 220 {
		var id string
		if len(stages) > 0 {
			order = slices.DeleteFunc(order, func(id string) bool { return stages[id] == nil })
			id = order[rng.IntN(len(order))]
		}
		g := stages[id]
		switch op := rng.IntN(20); {
		case op < 3: // a writer beside them
			k := name(scopes[rng.IntN(3)])
			b, key, _ := strings.Cut(k, "/")
			if rng.IntN(3) == 0 {
				mustOK(t, l.s.DeleteObject(b, key))
				del(k)
			} else {
				v := fmt.Sprint("live ", step)
				l.put(b, key, v)
				set(k, v)
			}
		case op < 6 && len(stages) < 4 || g == nil:
			g = &df206Stage{scope: scopes[rng.IntN(3)], put: map[string]string{}, kept: map[string]int{}, gone: map[string]bool{}}
			take(g)
			id = l.create("s3://" + g.scope)
			stages[id], order = g, append(order, id)
		case op < 9: // S3 puts
			k := name(g.scope)
			v := fmt.Sprint("staged ", step)
			l.put(stagePrefix+id, k, v)
			g.put[k] = v
			delete(g.kept, k)
		case op < 11:
			var q StageRequest
			q.Op, q.Stage = "edit", id
			for range 1 + rng.IntN(3) {
				k := name(g.scope)
				if slices.Contains(q.Delete, "s3://"+k) {
					continue
				}
				q.Delete = append(q.Delete, "s3://"+k)
				delete(g.put, k)
				if delete(g.gone, k); g.base[k] != "" {
					g.gone[k] = true
				}
			}
			if rng.IntN(5) == 0 { // everything whose name starts so
				p := g.scope + "k1"
				q.DeletePrefixes = []string{"s3://" + p}
				maps.DeleteFunc(g.put, func(k, _ string) bool { return strings.HasPrefix(k, p) })
				for k := range g.base {
					if strings.HasPrefix(k, p) {
						g.gone[k] = true
					}
				}
			}
			l.do(q)
		case op < 13: // files, as a mirror or not
			files, mirror := map[string]string{}, rng.IntN(2) == 0
			for range rng.IntN(8) {
				k := name("")
				files[k] = fmt.Sprint("file ", step)
				if v, ok := g.base[g.scope+k]; ok && rng.IntN(2) == 0 {
					files[k] = v
				}
			}
			_, err := stagePut(l.cfg, id, df206Tree(t, files), "s3://"+strings.TrimSuffix(g.scope, "/"), mirror)
			mustOK(t, err)
			if mirror {
				g.whole, g.stale = true, false
				clear(g.put)
				clear(g.gone)
				for k := range g.base {
					if _, ok := files[k[len(g.scope):]]; !ok {
						g.gone[k] = true
					}
				}
			}
			for k, v := range files {
				k = g.scope + k
				if delete(g.kept, k); g.base[k] == v {
					g.kept[k] = g.born[k]
				}
				if g.base[k] != v || !mirror {
					g.put[k] = v
				}
			}
		case op < 14:
			l.do(StageRequest{Op: "rebase", Stage: id})
			take(g)
			g.stale = g.whole
		case op < 15:
			d := l.do(StageRequest{Op: "discard", Stage: id})
			if d.Dropped.Snapshots != 1 {
				t.Fatalf("%+v", d.Dropped)
			}
			delete(stages, id)
		case op < 16:
			l.reopen()
		default:
			touched := map[string]bool{}
			for k := range g.put {
				touched[k] = true
			}
			for k := range g.gone {
				touched[k] = true
			}
			if g.whole {
				for k := range live {
					if strings.HasPrefix(k, g.scope) {
						touched[k] = true
					}
				}
				for k := range g.base {
					touched[k] = true
				}
			}
			clash := 0
			for k := range touched {
				_, a := live[k]
				_, b := g.base[k]
				if a != b || a && version[k] != g.born[k] {
					clash++
				}
			}
			r := l.do(StageRequest{Op: "check", Stage: id})
			empty := len(g.put)+len(g.gone) == 0
			if ok := clash == 0 && !empty && !g.stale; r.Ready != ok || len(r.Conflicts) != clash {
				t.Fatalf("step %d: ready %v with %v %v; the model has %d conflicts, empty %v, stale %v", step, r.Ready, r.Conflicts, r.Refused, clash, empty, g.stale)
			}
			_, err := stageCall(l.cfg, StageRequest{Op: "commit", Stage: id, Prepared: r.Prepared})
			if (err == nil) != r.Ready {
				t.Fatalf("step %d: %v after %+v", step, err, r)
			}
			if clash > 0 {
				if conflicts++; !strings.Contains(err.Error(), "PreconditionFailed") {
					t.Fatal(err)
				}
			}
			if err == nil {
				commits++
				for k := range g.gone {
					if _, both := g.put[k]; !both {
						del(k)
					}
				}
				for k, v := range g.put {
					if at, ok := g.kept[k]; ok {
						live[k], version[k] = v, at
					} else {
						set(k, v)
					}
				}
				delete(stages, id)
				if rng.IntN(2) == 0 {
					l.do(StageRequest{Op: "discard", Stage: id})
				}
			}
		}
		if step%10 == 0 {
			df206Same(t, fmt.Sprint("step ", step), l.s, live)
		}
	}
	df206Same(t, "at the end", l.s, live)
	for id := range stages {
		l.do(StageRequest{Op: "discard", Stage: id})
	}
	ids, _ := l.s.stageIDs()
	df206Clean(t, l.s, 0, ids...)
	return commits, conflicts
}

// TestDF206Compete: of two stages made against one state the first commit wins whole, also when both are sent at once. The other is refused, says which
// names, and goes through after a rebase.
func TestDF206Compete(t *testing.T) {
	l := newDF206Lab(t, "b")
	for round := range 8 {
		for i := range 20 {
			l.put("b", fmt.Sprint("k", i), fmt.Sprint("old ", round, i))
		}
		ids := []string{l.create("s3://b"), l.create("s3://b")}
		for n, id := range ids {
			for i := range 20 {
				l.put(stagePrefix+id, fmt.Sprint("b/k", i), fmt.Sprint("round ", round, " stage ", n))
			}
		}
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for n := range ids {
			wg.Go(func() { _, errs[n] = stageCall(l.cfg, StageRequest{Op: "commit", Stage: ids[n]}) })
		}
		wg.Wait()
		won := b2i(errs[0] != nil)
		if errs[won] != nil || errs[1-won] == nil || !strings.Contains(errs[1-won].Error(), "20 names") {
			t.Fatal(errs)
		}
		want := map[string]string{}
		for i := range 20 {
			want[fmt.Sprint("b/k", i)] = fmt.Sprint("round ", round, " stage ", won)
		}
		df206Same(t, "the winner", l.s, want)
		if r := l.do(StageRequest{Op: "check", Stage: ids[1-won]}); r.Ready || len(r.Conflicts) != 20 {
			t.Fatalf("%+v", r)
		}
		l.do(StageRequest{Op: "rebase", Stage: ids[1-won]})
		l.do(StageRequest{Op: "commit", Stage: ids[1-won]})
		for k := range want {
			want[k] = fmt.Sprint("round ", round, " stage ", 1-won)
		}
		df206Same(t, "rebased", l.s, want)
		df206Clean(t, l.s, 0, append(slices.Clone(ids), func() (l2 []string) {
			all, _ := l.s.stageIDs()
			return slices.DeleteFunc(all, func(x string) bool { return slices.Contains(ids, x) })
		}()...)...)
	}
}

// TestDF206Crash cuts the process at every step of every operation, by a copy of the store's directory. What is found is the state before or after, the
// same request finishes, and the server's own look leaves nothing behind.
func TestDF206Crash(t *testing.T) {
	setup := func(l *df206Lab) (id string, before, after map[string]string) {
		for i := range 40 {
			l.put("b", fmt.Sprint("k", i), "old")
		}
		id = l.create("s3://b")
		before, after = df206Live(t, l.s), df206Live(t, l.s)
		for i := range 30 {
			l.put(stagePrefix+id, fmt.Sprint("b/k", i+20), "new")
			after[fmt.Sprint("b/k", i+20)] = "new"
		}
		l.do(StageRequest{Op: "edit", Stage: id, Delete: []string{"s3://b/k0", "s3://b/k1"}})
		delete(after, "b/k0")
		delete(after, "b/k1")
		return id, before, after
	}
	points := []string{hookStageStep, hookOwnerStep, hookPruneBeforeFrame, hookPruneAfterFrame, hookTransactionPlanned, hookAfterApplyBeforeResponse, hookBundleSnapshotWritten}
	ran := 0
	for _, op := range []string{"create", "commit", "discard", "rebase", "check"} {
		var wg sync.WaitGroup
		type cut struct {
			dir   string
			point string
		}
		var cuts []cut
		l := newDF206Lab(t, "b")
		id, before, after := setup(l)
		q := StageRequest{Op: op, Stage: id}
		if op == "create" {
			q.Stage, q.Scopes = newStageID(), []string{"s3://b"}
		}
		withTestHook(t, func(p string) {
			if slices.Contains(points, p) {
				cuts = append(cuts, cut{df191Copy(t, l.dir), p})
			}
		})
		_, err := l.s.StageDo(context.Background(), func() StageRequest { q.Version = stageVersion; return q }())
		testHook = nil
		mustOK(t, err)
		if len(cuts) < 3 && op != "check" || len(cuts) == 0 {
			t.Fatalf("%s: %d cuts", op, len(cuts))
		}
		ran += len(cuts)
		for i, c := range cuts {
			wg.Go(func() {
				what := fmt.Sprintf("%s cut %d at %s", op, i, c.point)
				s, err := OpenStore(c.dir)
				if err != nil {
					t.Errorf("%s: %v", what, err)
					return
				}
				defer s.Close()
				live := df206Live(t, s)
				if !maps.Equal(live, before) && !(op == "commit" && maps.Equal(live, after)) {
					t.Errorf("%s: a state between: %d names", what, len(live))
					return
				}
				r, rerr := s.stageLoad(id)
				if op == "commit" && (rerr != nil || (r.State == stageCommitted) != maps.Equal(live, after)) {
					t.Errorf("%s: the record says %+v, %v", what, r, rerr)
				}
				if i%2 == 0 { // the same request again
					_, err := s.StageDo(context.Background(), q)
					if err != nil && !(op == "discard" && errors.Is(err, errNoSuchStage)) {
						t.Errorf("%s: again: %v", what, err)
						return
					}
				}
				want := before
				if op == "commit" && (i%2 == 0 || maps.Equal(live, after)) {
					want = after
				}
				if !maps.Equal(df206Live(t, s), want) {
					t.Errorf("%s: not the state that it should be", what)
				}
				// All that is left goes by itself.
				s.stageSweep(context.Background(), time.Now().Add(stageTTL+stageReceipt))
				if ids, _ := s.stageIDs(); len(ids) != 0 {
					t.Errorf("%s: %v are left", what, ids)
				}
				if l, err := s.listSnapshotSummaries(); err != nil || len(l) != 0 {
					t.Errorf("%s: %d snapshots are left, %v", what, len(l), err)
				}
				if !maps.Equal(df206Live(t, s), want) {
					t.Errorf("%s: the sweep changed the live names", what)
				}
			})
		}
		wg.Wait()
	}
	if ran < 25 {
		t.Fatalf("%d cuts", ran)
	}
}

// TestDF206Resume: a put whose requests begin to fail anywhere goes on when it is run again, and sends in all about what one run does. Passes that delete
// what nothing names run in between.
func TestDF206Resume(t *testing.T) {
	rng := rand.New(rand.NewPCG(206, 2))
	files := map[string]string{}
	total := 0
	for i := range 60 {
		files[fmt.Sprintf("d%d/f%d", i%5, i)] = string(df150Bytes(rng, 1000+rng.IntN(90_000)))
	}
	files["large"] = string(df150Bytes(rng, 4<<20))
	for _, v := range files {
		total += len(v)
	}
	dir := df206Tree(t, files)
	l := &df206Lab{t: t, dir: filepath.Join(t.TempDir(), "store")}
	l.s = b4OpenMaint(t, l.dir)
	l.serve()
	df191Set(t, &dirSyncWindowBytes, 300_000)
	mustOK(t, l.s.CreateBucket("b"))
	id := l.create("s3://b/in")
	var sent int64
	runs := 0
	for n := 8; ; n += 12 {
		if runs++; runs > 60 {
			t.Fatal("it does not end")
		}
		var mu sync.Mutex
		left := n
		l.p.block = func(r *http.Request) bool {
			mu.Lock()
			defer mu.Unlock()
			left--
			return left < 0
		}
		res, err := stagePut(l.cfg, id, dir, "s3://b/in", false)
		sent += res.Uploaded
		l.p.block = nil
		l.s.sealSegments()
		_, merr := l.s.maintainOnline(context.Background(), b4Opts())
		mustOK(t, merr)
		if err == nil {
			break
		}
	}
	if runs < 3 || sent > int64(total)*3/2 {
		t.Fatalf("%d runs sent %d of %d bytes", runs, sent, total)
	}
	if r := l.do(StageRequest{Op: "check", Stage: id}); !r.Ready || r.Verified < int64(total) {
		t.Fatalf("%+v", r)
	}
	l.do(StageRequest{Op: "commit", Stage: id})
	want := map[string]string{}
	for k, v := range files {
		want["b/in/"+k] = v
	}
	df206Same(t, "committed", l.s, want)
}

// TestDF206Budgets: what is staged counts where it will be, so a transition without room is refused while it is staged, and a commit within the limits is
// not. The account is what a new count gives, whoever staged and gave back.
func TestDF206Budgets(t *testing.T) {
	s, _, _ := df186Store(t, `{"name": "team", "members": ["b/team"], "max_bytes": 1000, "max_objects": 6}, {"name": "rest", "members": ["*"], "max_objects": 40}`, "b")
	l := &df206Lab{t: t, s: s}
	l.serve()
	team := func(bucket, key string) bool {
		b, k := stageCounts(bucket, key)
		return b == "b" && strings.HasPrefix(k, "team")
	}
	account := func(what string) {
		t.Helper()
		used, held := df186Use(s, "team")
		want := df186Count(t, s, team)
		used[budUnique], want[budUnique] = 0, 0
		if held != (budgetVec{}) || used != want {
			t.Fatalf("%s: held %v, account %v, namespace %v", what, held, used, want)
		}
	}
	l.put("b", "team/a", strings.Repeat("a", 400))
	id := l.create("s3://b/team")
	bucket := stagePrefix + id
	l.put(bucket, "b/team/a", strings.Repeat("b", 500))
	account("staged")
	var be *budgetError
	if _, err := s.PutObject(bucket, "b/team/c", []byte(strings.Repeat("c", 101)), "", nil); !errors.As(err, &be) {
		t.Fatalf("over the limit: %v", err)
	}
	l.put(bucket, "b/team/c", strings.Repeat("c", 100))
	account("full")
	if r := l.do(StageRequest{Op: "check", Stage: id}); !r.Ready {
		t.Fatalf("%+v", r)
	}
	l.do(StageRequest{Op: "commit", Stage: id})
	account("committed")
	if used, _ := df186Use(s, "team"); used[budBytes] != 600 || used[budObjects] != 2 {
		t.Fatal(used)
	}
	id = l.create("s3://b/team")
	l.put(stagePrefix+id, "b/team/d", strings.Repeat("d", 400))
	account("again")
	l.do(StageRequest{Op: "discard", Stage: id})
	account("given back")
	l.put("b", "team/d", strings.Repeat("d", 400))
}

// TestDF206Roots: a tree and a volume change by one generation each, whose content was made in a fork. A target that moved, a volume of another
// size are refused with nothing changed; a crash between the decision and the generation is completed. Objects and roots change together.
func TestDF206Roots(t *testing.T) {
	l := newDF206Lab(t, "b")
	rng := rand.New(rand.NewPCG(206, 3))
	s := l.s
	ft := df150New(t, s)
	df150Put(t, ft, "conf", []byte("one"))
	df150Put(t, ft, "big", df150Bytes(rng, 2<<20))
	head := df150Commit(t, ft)
	mustOK(t, ft.Close())
	stage := func(id string, x StageRoot) string {
		t.Helper()
		r := l.do(StageRequest{Op: "root", Stage: id, Root: &x})
		return r.Roots[len(r.Roots)-1].Staged
	}
	edit := func(tree, body string) {
		t.Helper()
		w, err := s.FileTreeOpen(tree, 0)
		mustOK(t, err)
		df150Put(t, w, "conf", []byte(body))
		df150Commit(t, w)
		mustOK(t, w.Close())
	}
	read := func(tree string) string {
		t.Helper()
		r, err := s.FileTreeOpenReader(tree, 0)
		mustOK(t, err)
		defer r.Close()
		f, err := r.Open("conf")
		mustOK(t, err)
		b := make([]byte, f.Info.Size)
		f.ReadAt(b, 0)
		return string(b)
	}
	trees := func(n int) {
		t.Helper()
		if ids, err := s.FileTrees(); err != nil || len(ids) != n {
			t.Fatalf("%v %v, want %d", ids, err, n)
		}
	}

	id := l.create()
	fork := stage(id, StageRoot{Kind: "tree", Target: head.Tree})
	if again := stage(id, StageRoot{Kind: "tree", Target: head.Tree}); again != fork {
		t.Fatal("forked twice")
	}
	edit(fork, "two")
	if read(head.Tree) != "one" {
		t.Fatal("it is seen before the commit")
	}
	checked := l.do(StageRequest{Op: "check", Stage: id})
	if !checked.Ready || checked.Verified < 2<<20 {
		t.Fatalf("%+v", checked)
	}
	edit(fork, "three")
	l.refused(StageRequest{Op: "commit", Stage: id, Prepared: checked.Prepared}, "not what was checked")
	var copied string
	withTestHook(t, func(p string) {
		if p == hookRootTxnDecided {
			copied = df191Copy(t, l.dir)
		}
	})
	done := l.do(StageRequest{Op: "commit", Stage: id})
	testHook = nil
	if len(done.Commit.Roots) != 1 || done.Commit.Roots[0].Generation != head.Gen+1 || read(head.Tree) != "three" {
		t.Fatalf("%+v", done.Commit)
	}
	trees(1)
	c, err := OpenStore(copied)
	mustOK(t, err)
	r, err := c.StageDo(context.Background(), StageRequest{Version: 1, Op: "commit", Stage: id})
	mustOK(t, err)
	if gens, _ := c.FileTreeGenerations(head.Tree); !r.Present || r.Commit.Roots[0].Generation != head.Gen+1 || len(gens) != 2 {
		t.Fatalf("after a crash: %+v, %v", r.Commit, gens)
	}
	mustOK(t, c.Close())

	id = l.create("s3://b")
	fork = stage(id, StageRoot{Kind: "tree", Target: head.Tree})
	edit(head.Tree, "somebody else")
	edit(fork, "four")
	if r := l.do(StageRequest{Op: "check", Stage: id}); r.Ready || len(r.Conflicts) != 1 {
		t.Fatalf("%+v", r)
	}
	l.refused(StageRequest{Op: "commit", Stage: id}, "PreconditionFailed")
	edit(head.Tree, "somebody else")
	edit(head.Tree, "somebody else again")
	_, err = s.FileTreeRetain(head.Tree, 1) // the generation that the commit would make is gone, too
	mustOK(t, err)
	l.refused(StageRequest{Op: "commit", Stage: id}, "PreconditionFailed")
	l.refused(StageRequest{Op: "rebase", Stage: id}, "stage it again")
	l.do(StageRequest{Op: "discard", Stage: id})
	trees(1)
	if read(head.Tree) != "somebody else again" {
		t.Fatal("changed")
	}

	id = l.create("s3://b")
	fork = stage(id, StageRoot{Kind: "tree", Target: head.Tree})
	other := df150New(t, s)
	df150Put(t, other, "conf", []byte("other one"))
	second := df150Commit(t, other).Tree
	mustOK(t, other.Close())
	fork2 := stage(id, StageRoot{Kind: "tree", Target: second})
	edit(fork, "with x")
	edit(fork2, "with x, too")
	l.put(stagePrefix+id, "b/x", "x")
	l.put("b", "x", "somebody else's")
	l.refused(StageRequest{Op: "commit", Stage: id}, "PreconditionFailed")
	mustOK(t, s.DeleteObject("b", "x"))
	if read(head.Tree) != "somebody else again" || read(second) != "other one" {
		t.Fatal("a refused commit changed a tree")
	}
	if r := l.do(StageRequest{Op: "check", Stage: id}); !r.Ready {
		t.Fatalf("%+v", r)
	}
	if r := l.do(StageRequest{Op: "commit", Stage: id}); len(r.Commit.Roots) != 2 || r.Commit.Written != 1 {
		t.Fatalf("%+v", r.Commit)
	}
	if _, _, err := s.HeadObject("b", "x"); err != nil || read(head.Tree) != "with x" || read(second) != "with x, too" {
		t.Fatalf("%v %s %s", err, read(head.Tree), read(second))
	}
	trees(2)

	v, err := s.VolumeCreate(1<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	small, err := s.VolumeCreate(1<<19, VolumeGeometry{4096, 16})
	mustOK(t, err)
	id = l.create()
	l.refused(StageRequest{Op: "root", Stage: id, Root: &StageRoot{Kind: "volume", Target: v.Volume, Staged: small.Volume}}, "another size")
	fork = stage(id, StageRoot{Kind: "volume", Target: v.Volume})
	w, err := s.VolumeOpenWriter(fork, 0)
	mustOK(t, err)
	_, err = w.WriteAt([]byte("staged block"), 8192)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	l.do(StageRequest{Op: "commit", Stage: id})
	rd, err := s.VolumeOpenReader(v.Volume, 0)
	mustOK(t, err)
	b := make([]byte, 12)
	_, err = rd.ReadAt(b, 8192)
	mustOK(t, err)
	mustOK(t, rd.Close())
	if string(b) != "staged block" {
		t.Fatalf("%q", b)
	}
	if ids, _ := s.Volumes(); len(ids) != 2 {
		t.Fatal(ids)
	}
	l.reopen()
	res, err := l.s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("%v %+v", err, res.Issues)
	}
}

// TestDF206Import: a snapshot out of an archive is staged by what the server lacks, in one step after the other, whatever is cut, and leaves with the stage.
func TestDF206Import(t *testing.T) {
	rng := rand.New(rand.NewPCG(206, 4))
	src := newDF206Lab(t, "src")
	shared := string(df150Bytes(rng, 1<<20))
	src.put("src", "rel/shared", shared)
	src.put("src", "rel/fresh", string(df150Bytes(rng, 300_000)))
	src.put("src", "rel/sub/s", "small")
	src.put("src", "note", "outside")
	snap := df140Snap(t, src.s, "src")
	roots, err := src.s.archiveSelect(true, nil, nil)
	mustOK(t, err)
	var b bytes.Buffer
	_, err = writeArchive(src.s, nil, roots, &b, archiveOptions{codec: archLZMA})
	mustOK(t, err)
	name := filepath.Join(t.TempDir(), "a.tar")
	mustOK(t, os.WriteFile(name, b.Bytes(), 0o644))

	l := newDF206Lab(t, "app")
	l.put("app", "www/old", "old")
	l.put("app", "www/shared", shared)
	id := l.create("s3://app/www")
	cfg := rootTransferConfig{Dest: l.cfg, Workers: 2}
	withTestHook(t, func(p string) {
		if p == hookRestoreSent {
			l.p.block = func(r *http.Request) bool { return r.Method == http.MethodPost }
		}
	})
	if _, err := stageImport(cfg, id, []string{name}, "", "rel", "s3://app/www", true); err == nil {
		t.Fatal("it went through")
	}
	testHook, l.p.block = nil, nil
	if r := l.do(StageRequest{Op: "extend", Stage: id}); len(r.Snapshots) != 2 || r.Objects != 0 {
		t.Fatalf("%+v", r)
	}
	l.reopen()
	cfg.Dest = l.cfg
	res, err := stageImport(cfg, id, []string{name}, "", "rel", "s3://app/www", true)
	mustOK(t, err)
	if res.Bytes != 0 || res.Stage.Objects != 3 || res.Stage.Deletions != 1 {
		t.Fatalf("%+v %+v", res.RestoreResult, res.Stage)
	}
	l.refused(StageRequest{Op: "edit", Stage: id, From: snap, FromPrefix: "none", To: "s3://app/www"}, "has nothing below")
	want := map[string]string{"app/www/old": "old", "app/www/shared": shared}
	df206Same(t, "staged", l.s, want)
	l.do(StageRequest{Op: "commit", Stage: id})
	want = map[string]string{}
	for k, v := range df206Live(t, src.s) {
		if rest, ok := strings.CutPrefix(k, "src/rel/"); ok {
			want["app/www/"+rest] = v
		}
	}
	df206Same(t, "committed", l.s, want)
	df206Clean(t, l.s, 0, id)

	// A snapshot that was there before stays.
	mine := df140Snap(t, l.s, "app")
	id = l.create("s3://app/copy")
	l.do(StageRequest{Op: "edit", Stage: id, From: mine, FromPrefix: "www/sub", To: "s3://app/copy"})
	l.do(StageRequest{Op: "commit", Stage: id})
	if _, b, err := l.s.GetObject("app", "copy/s"); err != nil || string(b) != "small" {
		t.Fatalf("%q %v", b, err)
	}
	if _, err := l.s.readSnapshot(mine); err != nil {
		t.Fatal(err)
	}
}

// TestDF206Expiry: a server discards what expired or has no record, and tells when it looks next. What it cannot read it leaves.
func TestDF206Expiry(t *testing.T) {
	l := newDF206Lab(t, "b")
	l.put("b", "k", "live")
	now := time.Now()
	open, dead := l.create("s3://b"), l.create("s3://b")
	l.put(stagePrefix+dead, "b/k", "never")
	l.do(StageRequest{Op: "extend", Stage: dead, Seconds: 60})
	_, err := l.s.CreateMultipartUpload(stagePrefix+dead, "b/m", "", nil)
	mustOK(t, err)
	next := l.s.stageSweep(context.Background(), now)
	if d := next.Sub(now); d < 50*time.Second || d > 70*time.Second {
		t.Fatal(d)
	}
	l.s.stageSweep(context.Background(), now.Add(2*time.Minute))
	df206Clean(t, l.s, 1, open)
	l.refused(StageRequest{Op: "commit", Stage: dead}, "NoSuchStage")

	orphan := newStageID()
	mustOK(t, l.s.CreateBucket(stagePrefix+orphan))
	l.put(stagePrefix+orphan, "b/k", "x")
	l.put(stagePrefix+open, stageRecordKey, "{")
	l.s.stageSweep(context.Background(), time.Now().Add(stageOrphan/2))
	if ids, _ := l.s.stageIDs(); len(ids) != 2 {
		t.Fatal(ids)
	}
	l.s.stageSweep(context.Background(), time.Now().Add(1000*time.Hour))
	if ids, _ := l.s.stageIDs(); !slices.Equal(ids, []string{open}) {
		t.Fatal(ids)
	}
	st, err := l.s.Stages()
	if err != nil || len(st) != 1 || len(st[0].Refused) != 1 {
		t.Fatal(st, err)
	}
	df206Same(t, "at the end", l.s, map[string]string{"b/k": "live"})

	// The runner of a serving store does it by itself.
	soon := l.create("s3://b")
	l.do(StageRequest{Op: "extend", Stage: soon, Seconds: 1})
	l.s.startLifecycle(time.Now)
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if ids, _ := l.s.stageIDs(); !slices.Contains(ids, soon) {
			break
		}
		if time.Now().After(end) {
			t.Fatal("it is still there")
		}
	}
}

// TestDF206Late: writers go on putting into the stage while it is committed. What was acknowledged before is committed, the rest is refused; nothing is
// acknowledged and left out.
func TestDF206Late(t *testing.T) {
	for range 3 {
		l := newDF206Lab(t, "b")
		id := l.create("s3://b")
		l.put(stagePrefix+id, "b/first", "x")
		var mu sync.Mutex
		acked := map[string]string{"b/first": "x"}
		var wg sync.WaitGroup
		for w := range 6 {
			wg.Go(func() {
				for i := range 400 {
					k := fmt.Sprintf("b/w%d-%d", w, i)
					if _, err := l.s.PutObject(stagePrefix+id, k, []byte(k), "", nil); err != nil {
						if !errors.Is(err, errSlowDown) {
							t.Error(err)
						}
						return
					}
					mu.Lock()
					acked[k] = k
					mu.Unlock()
				}
			})
		}
		time.Sleep(10 * time.Millisecond)
		l.do(StageRequest{Op: "commit", Stage: id})
		mu.Lock()
		n := len(acked)
		mu.Unlock()
		if wg.Wait(); n > 2300 {
			t.Fatal("the commit waited for the writers")
		}
		df206Same(t, "committed", l.s, acked)
		if r := l.do(StageRequest{Op: "commit", Stage: id}); r.Commit.Written != int64(len(acked)) {
			t.Fatalf("the record says %d objects, %d were committed", r.Commit.Written, len(acked))
		}
		df206Clean(t, l.s, 0, id)
	}
}

// TestDF206Refused: what cannot be decided is refused before anything is staged, and requests that make no sense change nothing.
func TestDF206Refused(t *testing.T) {
	l := newDF206Lab(t, "b", "v")
	mustOK(t, l.s.KeepVersions("v"))
	id := newStageID()
	for _, c := range []struct {
		scopes []string
		code   string
	}{
		{[]string{"s3://none"}, "NoSuchBucket"}, {[]string{"s3://b/x", "s3://b/x/y"}, "overlap"}, // a bucket with versions is a scope since DF228
		{[]string{"b"}, "InvalidArgument"}, {[]string{"s3://" + stagePrefix + id}, "InvalidArgument"},
	} {
		l.refused(StageRequest{Op: "create", Stage: id, Scopes: c.scopes}, c.code)
	}
	l.refused(StageRequest{Op: "create", Stage: newUUIDv7(), Scopes: []string{"s3://b"}}, "InvalidArgument")
	l.refused(StageRequest{Op: "create", Stage: id, Scopes: []string{"s3://b"}, Seconds: -1}, "InvalidArgument")
	df206Clean(t, l.s, 0)
	id = l.create("s3://b/in")
	l.refused(StageRequest{Op: "edit", Stage: id, Delete: []string{"s3://b/out"}}, "outside")
	l.refused(StageRequest{Op: "edit", Stage: id, Keep: []string{"s3://b/in/none"}}, "the base has no")
	l.refused(StageRequest{Op: "edit", Stage: id, Whole: "s3://b"}, "not one of its scopes")
	l.refused(StageRequest{Op: "boil", Stage: id}, "unknown operation")
	l.put(stagePrefix+id, "b/out", "x")
	l.refused(StageRequest{Op: "commit", Stage: id}, "outside")
	mustOK(t, l.s.DeleteObject(stagePrefix+id, "b/out"))
	l.put(stagePrefix+id, "nonsense", "x")
	if r := l.do(StageRequest{Op: "check", Stage: id}); r.Ready || !strings.Contains(r.Refused[0], "BUCKET/KEY") {
		t.Fatalf("%+v", r)
	}
	df206Same(t, "nothing", l.s, map[string]string{})

	// Damage is found by check, not after the commit.
	mustOK(t, l.s.DeleteObject(stagePrefix+id, "nonsense"))
	body := string(df150Bytes(rand.New(rand.NewPCG(206, 5)), 200_000))
	l.put(stagePrefix+id, "b/in/k", body)
	_, m, err := l.s.HeadObject(stagePrefix+id, "b/in/k")
	mustOK(t, err)
	sum, err := decodeHexSHA256(m.Chunks[0].SHA256)
	mustOK(t, err)
	corruptChunkAnyLayout(t, l.s, sum)
	if r := l.do(StageRequest{Op: "check", Stage: id}); os.Getenv("ZEROS3_G1_RETIRE_ALL") != "" { // the object has a body beside its chunks
		if _, b, err := l.s.GetObject(stagePrefix+id, "b/in/k"); !r.Ready || err != nil || string(b) != body || r.Verified < int64(len(body)) {
			t.Fatalf("%+v %v", r, err)
		}
	} else if r.Ready || !strings.Contains(strings.Join(r.Refused, " "), "damaged") {
		t.Fatalf("%+v", r)
	}
	b, err := json.Marshal(StageRequest{Version: 9, Op: "commit", Stage: id})
	mustOK(t, err)
	resp, data, err := l.cfg.signAndDo(context.Background(), http.MethodPost, zeros3StagePath, b, nil)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("%s %v", data, err)
	}
}
