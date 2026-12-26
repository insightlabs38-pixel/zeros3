package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
)

type portableObject1736 struct {
	SHA, ETag, Type string
	Size            int64
	Metadata        []metadataKV
}
type portableChange1736 struct {
	Name, Action  string
	Before, After *portableObject1736
}

func intent1736(s *Store, id string) (string, error) {
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	if e != nil {
		return "", e
	}
	base := map[string]*portableObject1736{}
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
			base[bucket+"/"+x.Key] = &portableObject1736{f.sm.man.ObjectSHA256, f.sm.man.ETag, f.sm.man.ContentType, f.Size, slices.Clone(f.sm.man.Metadata)}
		}
		v.Close()
	}
	changes := map[string]portableChange1736{}
	var rows []StageRow
	if e = s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }); e != nil {
		return "", e
	}
	for _, x := range rows {
		if x.Deleted {
			changes[x.Name] = portableChange1736{x.Name, "delete", base[x.Name], nil}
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
		changes[x.Name] = portableChange1736{x.Name, "write", base[x.Name], &portableObject1736{m.ObjectSHA256, m.ETag, m.ContentType, m.TotalLength, slices.Clone(m.Metadata)}}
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
				changes[name] = portableChange1736{name, "keep", b, b}
			}
		}
	}
	var out []portableChange1736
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
		Rows  []portableChange1736
	}{scopes, out})
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte("zeros3/portable-stage-intent/v1\x00"), encoded...))), nil
}
func TestBacklogNativeReplicatedStageIntent1736(t *testing.T) {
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
			portable, e := intent1736(s, id)
			ok(e)
			receipt, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			if receipt.Portable != portable || receipt.LocalPrepared != checked.Prepared || receipt.Changes != 3 {
				t.Fatal("native portable receipt", receipt, portable, checked.Prepared)
			}
			prepared = append(prepared, checked.Prepared)
			intents = append(intents, portable)
			t.Logf("stage1736 whole=%t store=%d native=%s portable=%s", whole, j, checked.Prepared, portable)
		}
		if prepared[0] == prepared[1] || intents[0] != intents[1] {
			t.Fatal("unexpected native/portable identity")
		}
		b := stores[1]
		_, e := b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "text/plain", nil)
		ok(e)
		changed, e := intent1736(b, id)
		ok(e)
		changedNative, e := b.PortableStageIntent(t.Context(), id)
		ok(e)
		if changedNative.Portable != changed {
			t.Fatal("metadata receipt", changedNative)
		}
		if changed == intents[0] {
			t.Fatal("metadata difference ignored")
		}
		_, e = b.PutObject(stagePrefix+id, "fixture/new", []byte("new file"), "application/octet-stream", nil)
		ok(e)
		restored, e := intent1736(b, id)
		ok(e)
		restoredNative, e := b.PortableStageIntent(t.Context(), id)
		ok(e)
		if restoredNative.Portable != restored {
			t.Fatal("restored receipt")
		}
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

	t.Run("concurrent", func(t *testing.T) {
		ok := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		s, e := OpenStore(t.TempDir())
		ok(e)
		defer s.Close()
		ok(s.CreateBucket("fixture"))
		_, e = s.PutObject("fixture", "value", []byte("base"), "", nil)
		ok(e)
		id := newStageID()
		cr, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
		ok(e)
		_, e = s.PutObject(cr.Bucket, "fixture/value", []byte("initial"), "", nil)
		ok(e)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e = s.PortableStageIntent(ctx, id); !errors.Is(e, context.Canceled) {
			t.Fatal("cancel")
		}
		var wg sync.WaitGroup
		errs := make(chan error, 1)
		wg.Go(func() {
			for i := range 96 {
				if _, err := s.PutObject(cr.Bucket, "fixture/value", []byte(fmt.Sprintf("change-%d", i)), "", nil); err != nil {
					errs <- err
					return
				}
			}
			errs <- nil
		})
		for range 96 {
			p, e := s.PortableStageIntent(t.Context(), id)
			ok(e)
			if p.Changes != 1 || len(p.Portable) != 64 || len(p.LocalPrepared) != 64 {
				t.Fatal("captured cut")
			}
		}
		wg.Wait()
		ok(<-errs)
		receipt, e := s.PortableStageIntent(t.Context(), id)
		ok(e)
		checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if !checked.Ready || checked.Prepared != receipt.LocalPrepared {
			t.Fatal("final local cut")
		}
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: checked.Prepared})
		ok(e)
		_, b, e := s.GetObject("fixture", "value")
		ok(e)
		if string(b) != "change-95" {
			t.Fatal("acknowledged write lost")
		}
		if _, e = s.PortableStageIntent(t.Context(), id); e == nil {
			t.Fatal("committed receipt")
		}
		h, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		typed := newStageID()
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: typed})
		ok(e)
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "root", Stage: typed, Root: &StageRoot{Kind: "volume", Target: h.Volume}})
		ok(e)
		if _, e = s.PortableStageIntent(t.Context(), typed); e == nil {
			t.Fatal("typed root silently omitted")
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		t.Log("portable1736 concurrent96 acknowledged writes/receipts; exact final local token/commit, typed refusal")
	})
}
