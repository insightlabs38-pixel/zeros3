package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"
)

type portableObject1723 struct {
	SHA, ETag, Type string
	Size            int64
	Metadata        []metadataKV
}
type portableChange1723 struct {
	Name, Action  string
	Before, After *portableObject1723
}

func intent1723(s *Store, id string) (string, error) {
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	if e != nil {
		return "", e
	}
	base := map[string]*portableObject1723{}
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
			base[bucket+"/"+x.Key] = &portableObject1723{f.sm.man.ObjectSHA256, f.sm.man.ETag, f.sm.man.ContentType, f.Size, slices.Clone(f.sm.man.Metadata)}
		}
		v.Close()
	}
	changes := map[string]portableChange1723{}
	var rows []StageRow
	if e = s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }); e != nil {
		return "", e
	}
	for _, x := range rows {
		if x.Deleted {
			changes[x.Name] = portableChange1723{x.Name, "delete", base[x.Name], nil}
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
		changes[x.Name] = portableChange1723{x.Name, "write", base[x.Name], &portableObject1723{m.ObjectSHA256, m.ETag, m.ContentType, m.TotalLength, slices.Clone(m.Metadata)}}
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
				changes[name] = portableChange1723{name, "keep", b, b}
			}
		}
	}
	var out []portableChange1723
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
		Rows  []portableChange1723
	}{scopes, out})
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}
func TestBacklogNativeReplicatedStageIntent1723(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, whole := range []bool{false, true} {
		var stores []*Store
		var prepared, intents []string
		id := newStageID()
		for j := range 2 {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			stores = append(stores, s)
			ok(s.CreateBucket("fixture"))
			for _, k := range []string{"replace", "delete", "unchanged"} {
				_, e = s.PutObject("fixture", k, []byte("base-"+k), "application/octet-stream", nil)
				ok(e)
			}
			st, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
			ok(e)
			edit := StageRequest{Version: stageVersion, Op: "edit", Stage: id, Delete: []string{"s3://fixture/delete"}}
			if whole {
				edit.Whole = "s3://fixture/"
			}
			_, e = s.StageDo(t.Context(), edit)
			ok(e)
			_, e = s.PutObject(st.Bucket, "fixture/replace", []byte("new replacement"), "text/plain", nil)
			ok(e)
			_, e = s.PutObject(st.Bucket, "fixture/new", []byte("new file"), "application/octet-stream", nil)
			ok(e)
			checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			if !checked.Ready {
				t.Fatal(checked.Refused)
			}
			portable, e := intent1723(s, id)
			ok(e)
			prepared = append(prepared, checked.Prepared)
			intents = append(intents, portable)
			t.Logf("stage1723 whole=%t store=%d native=%s portable=%s", whole, j, checked.Prepared, portable)
		}
		if prepared[0] == prepared[1] || intents[0] != intents[1] {
			t.Fatal("unexpected native/portable identity")
		}
		b := stores[1]
		_, e := b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "text/plain", nil)
		ok(e)
		changed, e := intent1723(b, id)
		ok(e)
		if changed == intents[0] {
			t.Fatal("metadata difference ignored")
		}
		_, e = b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "application/octet-stream", nil)
		ok(e)
		restored, e := intent1723(b, id)
		ok(e)
		if restored != intents[0] {
			t.Fatal("restored portable identity")
		}
		for _, s := range stores {
			checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
			ok(e)
			for k, want := range map[string]string{"replace": "new replacement", "new": "new file", "unchanged": "base-unchanged"} {
				_, b, e := s.GetObject("fixture", k)
				ok(e)
				if string(b) != want {
					t.Fatal("actual commit bytes", k)
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		}
	}
}
