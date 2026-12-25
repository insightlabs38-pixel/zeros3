package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type compactKey1346 struct {
	ordinal int
	encoded uint64
}
type compactScopePlan1346 struct {
	create          bool
	keys            []compactKey1346
	steps, versions int
}

func emitScopeKey1346(k scopeKey, from int, live bool, emit func(scopeStep)) {
	state := func(i int) *snapshotEntryV1 {
		if i < len(k.rows) {
			return &k.rows[i].snapshotEntryV1
		}
		return k.cur
	}
	if !live && state(from) != nil {
		emit(scopeStep{key: k.key, next: state(from)})
	}
	for i := from; i < len(k.rows); i++ {
		next := state(i + 1)
		if k.rows[i].Reason == historyReasonOverwritten && next != nil {
			emit(scopeStep{k.key, &k.rows[i], next})
			continue
		}
		emit(scopeStep{k.key, &k.rows[i], nil})
		if next != nil {
			emit(scopeStep{key: k.key, next: next})
		}
	}
}
func compactPlan1346(s *Store, x *scopeState) (p compactScopePlan1346, err error) {
	now, err := s.scopeNow(x.bucket, x.prefix)
	if err != nil {
		return p, err
	}
	p.create = now.bucketCreated == nil
	if now.leftOut != nil {
		return p, fmt.Errorf("archive import: %s: %w: a multipart upload in progress", scopeName(x.bucket, x.prefix), errScopeConflict)
	}
	have, want := now.keys(), x.keys()
	ordinal := 0
	add := func(k scopeKey, from int, live bool) {
		old := p.steps
		emitScopeKey1346(k, from, live, func(st scopeStep) {
			p.steps++
			if st.row != nil {
				p.versions++
			}
		})
		if p.steps != old {
			flag := uint64(from) << 1
			if live {
				flag |= 1
			}
			p.keys = append(p.keys, compactKey1346{ordinal, flag})
		}
		ordinal++
	}
	for {
		a, okA := have()
		if !okA {
			break
		}
		b, okB := want()
		for ; okB && b.key < a.key; b, okB = want() {
			add(b, 0, false)
		}
		if !okB || b.key != a.key {
			return p, x.conflict(a.key, "the archive does not have this key")
		}
		from, live, why := scopeAlign(a, b)
		if why != "" {
			return p, x.conflict(a.key, why)
		}
		add(b, from, live)
	}
	for b, ok := want(); ok; b, ok = want() {
		add(b, 0, false)
	}
	return p, nil
}
func (p compactScopePlan1346) emit(x *scopeState, fn func(scopeStep)) {
	next := x.keys()
	ordinal := 0
	for _, row := range p.keys {
		for ordinal < row.ordinal {
			_, _ = next()
			ordinal++
		}
		k, ok := next()
		if !ok {
			panic("reference ordinal")
		}
		ordinal++
		emitScopeKey1346(k, int(row.encoded>>1), row.encoded&1 != 0, fn)
	}
}
func TestBacklogScopePlan1346(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF187_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(s *Store, key string, i int) {
		at := i * 971 % (len(raw) - 256)
		end := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw[at:at+256]), true, ingestOptions{size: 256})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		end()
		if e != nil {
			t.Fatal(e)
		}
	}
	for v := 0; v < 3; v++ {
		for i := 0; i < 4096; i++ {
			put(s, fmt.Sprintf("scope/k%05d", i), i+v*4096)
		}
	}
	for i := 0; i < 1024; i++ {
		put(s, "scope/hot", 100000+i)
	}
	dir := t.TempDir()
	archive := func(label string) (string, *scopeState) {
		path := filepath.Join(dir, label)
		roots, e := s.archiveSelect(false, nil, []string{"s3://b/scope"})
		if e != nil {
			t.Fatal(e)
		}
		var x *scopeState
		for _, r := range roots {
			if r.Kind == "history" {
				x = r.scope
			}
		}
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		_, e = writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip})
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = verifyArchives([]string{path}); e != nil {
			t.Fatal(e)
		}
		return path, x
	}
	basePath, _ := archive("base.zarc")
	for i := 0; i < 128; i++ {
		put(s, fmt.Sprintf("scope/k%05d", i*31), 200000+i)
	}
	for i := 0; i < 32; i++ {
		if e = s.DeleteObject("b", fmt.Sprintf("scope/k%05d", i*53)); e != nil {
			t.Fatal(e)
		}
	}
	targetPath, _ := archive("target.zarc")
	target, e := openBundles([]string{targetPath}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(target)
	var x *scopeState
	for id := range target.bundles.scopes {
		x, e = target.bundles.scope(id)
		if e != nil {
			t.Fatal(e)
		}
	}
	if x == nil {
		t.Fatal("actual history")
	}
	check := func(label string, dst *Store) {
		for rep := 0; rep < 3; rep++ {
			var p scopePlan
			var q compactScopePlan1346
			var e0, e1 error
			for _, stock := range []bool{rep%2 == 0, rep%2 != 0} {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				if stock {
					p, e0 = dst.planScopeImport(x)
				} else {
					q, e1 = compactPlan1346(dst, x)
				}
				dt := time.Since(at)
				runtime.ReadMemStats(&m1)
				bytes := int64(cap(p.steps)) * int64(reflect.TypeOf(scopeStep{}).Size())
				if !stock {
					bytes = int64(cap(q.keys)) * int64(reflect.TypeOf(compactKey1346{}).Size())
				}
				t.Logf("scopeplan1346 case=%s stock=%v plan_ms=%.3f alloc=%d retained=%d", label, stock, float64(dt)/float64(time.Millisecond), m1.TotalAlloc-m0.TotalAlloc, bytes)
			}
			if fmt.Sprint(e0) != fmt.Sprint(e1) {
				t.Fatal("exact conflict", e0, e1)
			}
			if e0 != nil {
				continue
			}
			if p.create != q.create || p.versions != q.versions || len(p.steps) != q.steps {
				t.Fatal("exact plan counts")
			}
			i := 0
			q.emit(x, func(st scopeStep) {
				if i >= len(p.steps) || st != p.steps[i] {
					t.Fatal("exact step", i)
				}
				i++
			})
			if i != len(p.steps) {
				t.Fatal("missing steps")
			}
			distinct := map[string]bool{}
			for _, st := range p.steps {
				distinct[st.key] = true
			}
			if len(distinct) != len(q.keys) {
				t.Fatal("exact changed object count")
			}

			t.Logf("scopeplan1346 case=%s steps=%d versions=%d compact_keys=%d", label, len(p.steps), p.versions, len(q.keys))
		}
	}
	empty, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	check("fresh", empty)
	empty.Close()
	partialDir := t.TempDir()
	if _, e = importArchiveFiles(partialDir, []string{basePath}, nil, "s3://b/scope"); e != nil {
		t.Fatal("actual base import", e)
	}
	partial, e := OpenStore(partialDir)
	if e != nil {
		t.Fatal(e)
	}
	check("resumed", partial)
	put(partial, "scope/not-in-archive", 123)
	check("conflict", partial)
	partial.Close()
	exactDir := t.TempDir()
	if _, e = importArchiveFiles(exactDir, []string{targetPath}, nil, "s3://b/scope"); e != nil {
		t.Fatal("actual target import", e)
	}
	exact, e := OpenStore(exactDir)
	if e != nil {
		t.Fatal(e)
	}
	defer exact.Close()
	check("idempotent", exact)
	if now, e := exact.scopeNow("b", "scope"); e != nil || now.state != x.state {
		t.Fatal("actual target scope", e)
	}
	if v, e := exact.Verify(true); e != nil || !v.OK() {
		t.Fatal("target deep", e, v.Issues)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("source deep", e, v.Issues)
	}
}
