package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type portableObject1729 struct {
	SHA, ETag, Type string
	Size            int64
	Metadata        []metadataKV
}
type portableChange1729 struct {
	Name, Action  string
	Before, After *portableObject1729
}

func intent1729(s *Store, id string) (string, error) {
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	if e != nil {
		return "", e
	}
	base := map[string]*portableObject1729{}
	for _, sc := range r.Scopes {
		v, e := s.SnapshotOpenView(sc.Base)
		if e != nil {
			return "", e
		}
		bucket, prefix := sc.split()
		for _, x := range v.d.Entries {
			if !strings.HasPrefix(x.Key, prefix) {
				continue
			}
			f, e := v.open(&x)
			if e != nil {
				v.Close()
				return "", e
			}
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(f, 0, f.Size))
			if e != nil {
				v.Close()
				return "", e
			}
			if hex.EncodeToString(h.Sum(nil)) != f.sm.man.ObjectSHA256 {
				v.Close()
				return "", fmt.Errorf("base object digest")
			}
			base[bucket+"/"+x.Key] = &portableObject1729{f.sm.man.ObjectSHA256, f.sm.man.ETag, f.sm.man.ContentType, f.Size, slices.Clone(f.sm.man.Metadata)}
		}
		v.Close()
	}
	changes := map[string]portableChange1729{}
	var rows []StageRow
	if e = s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }); e != nil {
		return "", e
	}
	for _, x := range rows {
		if x.Deleted {
			changes[x.Name] = portableChange1729{x.Name, "delete", base[x.Name], nil}
		}
	}
	for _, x := range rows {
		if x.Deleted {
			continue
		}
		_, m, e := s.HeadObject(stagePrefix+id, x.Name)
		if e != nil {
			return "", e
		}
		_, b, e := s.GetObject(stagePrefix+id, x.Name)
		if e != nil {
			return "", e
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != m.ObjectSHA256 {
			return "", fmt.Errorf("staged object digest")
		}
		changes[x.Name] = portableChange1729{x.Name, "write", base[x.Name], &portableObject1729{m.ObjectSHA256, m.ETag, m.ContentType, m.TotalLength, slices.Clone(m.Metadata)}}
	}
	for _, sc := range r.Scopes {
		if !sc.Whole {
			continue
		}
		bucket, prefix := sc.split()
		for name, b := range base {
			k := bucket + "/" + prefix
			if !strings.HasPrefix(name, k) {
				continue
			}
			if _, ok := changes[name]; !ok {
				changes[name] = portableChange1729{name, "keep", b, b}
			}
		}
	}
	var out []portableChange1729
	for _, k := range slices.Sorted(maps.Keys(changes)) {
		out = append(out, changes[k])
	}
	type scope struct {
		Path  string
		Whole bool
	}
	var scopes []scope
	for _, sc := range r.Scopes {
		scopes = append(scopes, scope{sc.Scope, sc.Whole})
	}
	slices.SortFunc(scopes, func(a, b scope) int { return strings.Compare(a.Path, b.Path) })
	encoded, e := json.Marshal(struct {
		Scope []scope
		Rows  []portableChange1729
	}{scopes, out})
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}

func intentSparse1729(s *Store, id string) (string, error) {
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	if e != nil {
		return "", e
	}
	bases, done, e := s.stageBases(r)
	if e != nil {
		return "", e
	}
	defer done()
	fromManifest := func(m manifestV1) *portableObject1729 {
		return &portableObject1729{m.ObjectSHA256, m.ETag, m.ContentType, m.TotalLength, slices.Clone(m.Metadata)}
	}
	baseOf := func(name string) (*portableObject1729, error) {
		b, k, ok := strings.Cut(name, "/")
		if !ok {
			return nil, fmt.Errorf("name")
		}
		i := r.scopeOf(b, k)
		if i < 0 {
			return nil, fmt.Errorf("scope")
		}
		x, e := bases[i].find(k)
		if e != nil || x == nil {
			return nil, e
		}
		sum, e := decodeHexSHA256(x.ManifestSHA256)
		if e != nil {
			return nil, e
		}
		m, e := s.servedManifest(x.ManifestUUID, sum)
		if e != nil {
			return nil, e
		}
		return fromManifest(m.man), nil
	}
	changes := map[string]portableChange1729{}
	var rows []StageRow
	if e = s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }); e != nil {
		return "", e
	}
	for _, x := range rows {
		if !x.Deleted {
			continue
		}
		b, e := baseOf(x.Name)
		if e != nil {
			return "", e
		}
		changes[x.Name] = portableChange1729{x.Name, "delete", b, nil}
	}
	for _, x := range rows {
		if x.Deleted {
			continue
		}
		b, e := baseOf(x.Name)
		if e != nil {
			return "", e
		}
		_, m, e := s.headServed(stagePrefix+id, x.Name)
		if e != nil {
			return "", e
		}
		changes[x.Name] = portableChange1729{x.Name, "write", b, fromManifest(m.man)}
	}
	for i, sc := range r.Scopes {
		if !sc.Whole {
			continue
		}
		b, prefix := sc.split()
		for _, x := range bases[i].all {
			if !strings.HasPrefix(x.Key, prefix) {
				continue
			}
			name := b + "/" + x.Key
			if _, ok := changes[name]; ok {
				continue
			}
			before, e := baseOf(name)
			if e != nil {
				return "", e
			}
			changes[name] = portableChange1729{name, "keep", before, before}
		}
	}
	var out []portableChange1729
	for _, k := range slices.Sorted(maps.Keys(changes)) {
		out = append(out, changes[k])
	}
	type scope struct {
		Path  string
		Whole bool
	}
	var scopes []scope
	for _, sc := range r.Scopes {
		scopes = append(scopes, scope{sc.Scope, sc.Whole})
	}
	slices.SortFunc(scopes, func(a, b scope) int { return strings.Compare(a.Path, b.Path) })
	encoded, e := json.Marshal(struct {
		Scope []scope
		Rows  []portableChange1729
	}{scopes, out})
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}

func TestBacklogNativeSparseStageIntent1729(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(s.CreateBucket("fixture"))
	for i := range 8192 {
		off := (i % 512) * 4096
		_, e = s.PutObject("fixture", fmt.Sprintf("dir/key-%05d", i), src[off:off+4096], "application/octet-stream", nil)
		ok(e)
	}
	for _, whole := range []bool{false, true} {
		id := newStageID()
		cr, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/dir"}})
		ok(e)
		edit := StageRequest{Version: stageVersion, Op: "edit", Stage: id}
		if whole {
			edit.Whole = "s3://fixture/dir"
		}
		for i := range 8 {
			edit.Delete = append(edit.Delete, fmt.Sprintf("s3://fixture/dir/key-%05d", i*1003))
			_, e = s.PutObject(cr.Bucket, fmt.Sprintf("fixture/dir/key-%05d", i*1003+1), src[(i+512)*4096:(i+513)*4096], "text/plain", nil)
			ok(e)
		}
		_, e = s.StageDo(t.Context(), edit)
		ok(e)
		var want string
		for _, mode := range []string{"full-body", "manifest-only"} {
			for i := range 3 {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var got string
				if mode == "full-body" {
					got, e = intent1729(s, id)
				} else {
					got, e = intentSparse1729(s, id)
				}
				ok(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if want == "" {
					want = got
				} else if got != want {
					t.Fatal("portable digest mismatch", mode, got, want)
				}
				t.Logf("stage1729 whole=%t mode=%s sample=%d elapsed_ns=%d alloc=%d mallocs=%d digest=%s", whole, mode, i, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got)
			}
		}
		checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if !checked.Ready {
			t.Fatal(checked.Refused)
		}
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "discard", Stage: id})
		ok(e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
