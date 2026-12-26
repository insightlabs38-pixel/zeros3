package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

type preview1711 struct {
	entries  map[string][32]byte
	prepared string
}

func buildPreview1711(t *testing.T, s *Store, id string, checked *StageReport) preview1711 {
	t.Helper()
	ok := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	// Reference freeze for one owned local program; real preview needs a
	// durable pinned stage cut and exact head conditions, not merely a listing.
	unlock := s.stageLock(id)
	defer unlock()
	s.stageShut(id, true)
	defer s.stageShut(id, false)
	r, e := s.stageLoad(id)
	ok(e)
	if r.State != stageOpen {
		t.Fatal("stage state")
	}
	p := preview1711{entries: map[string][32]byte{}, prepared: checked.Prepared}
	for _, sc := range r.Scopes {
		v, e := s.SnapshotOpenView(sc.Base)
		ok(e)
		bucket, prefix := sc.split()
		for _, entry := range v.d.Entries {
			if !strings.HasPrefix(entry.Key, prefix) {
				continue
			}
			f, e := v.open(entry)
			ok(e)
			body, e := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			ok(e)
			p.entries[bucket+"/"+entry.Key] = sha256.Sum256(body)
		}
		ok(v.Close())
	}
	var rows []StageRow
	ok(s.stageRows(id, "", 0, func(r StageRow) { rows = append(rows, r) }))
	// Native stage semantics: actual body staged beside deletion wins.
	for _, r := range rows {
		if r.Deleted {
			delete(p.entries, r.Name)
		}
	}
	for _, r := range rows {
		if r.Deleted {
			continue
		}
		_, body, e := s.GetObject(stagePrefix+id, r.Name)
		ok(e)
		p.entries[r.Name] = sha256.Sum256(body)
	}
	return p
}
func TestBacklogNativeStageOverlayPreview1711(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	body := func(i int) []byte { return src[i*(64<<10) : (i+1)*(64<<10)] }
	live := func(bucket string) map[string][32]byte {
		out := map[string][32]byte{}
		after := ""
		for {
			page, e := s.ListObjectsV2(bucket, "", "", after, 1000)
			ok(e)
			for _, o := range page.contents {
				_, b, e := s.GetObject(bucket, o.key)
				ok(e)
				out[bucket+"/"+o.key] = sha256.Sum256(b)
			}
			if !page.truncated {
				break
			}
			after = page.lastConsumedKey
		}
		return out
	}
	for n, mode := range []string{"partial-unchanged", "partial-unrelated-change", "whole-refuses-unrelated", "whole-unchanged"} {
		bucket := fmt.Sprintf("fixture-%d", n)
		ok(s.CreateBucket(bucket))
		for i, k := range []string{"keep", "replace", "remove", "unrelated", "same"} {
			_, e = s.PutObject(bucket, k, body(i), "", nil)
			ok(e)
		}
		id := newStageID()
		created, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://" + bucket + "/"}})
		ok(e)
		_, e = s.PutObject(created.Bucket, bucket+"/replace", body(5), "", nil)
		ok(e)
		_, e = s.PutObject(created.Bucket, bucket+"/new", body(6), "", nil)
		ok(e)
		req := StageRequest{Version: stageVersion, Op: "edit", Stage: id, Delete: []string{"s3://" + bucket + "/remove"}}
		if strings.HasPrefix(mode, "whole") {
			req.Whole = "s3://" + bucket + "/"
		}
		_, e = s.StageDo(t.Context(), req)
		ok(e)
		// Stage durable after reopen before preview.
		ok(s.Close())
		s, e = OpenStore(root)
		ok(e)
		checked, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if !checked.Ready || checked.Prepared == "" {
			t.Fatal("ready stage", checked.Refused)
		}
		preview := buildPreview1711(t, s, id, checked)
		if len(preview.entries) != 5 || preview.entries[bucket+"/replace"] != sha256.Sum256(body(5)) || preview.entries[bucket+"/new"] != sha256.Sum256(body(6)) {
			t.Fatal("overlay values")
		}
		if _, ok := preview.entries[bucket+"/remove"]; ok {
			t.Fatal("overlay delete")
		}
		changed := strings.HasSuffix(mode, "unrelated-change") || mode == "whole-refuses-unrelated"
		if changed {
			_, e = s.PutObject(bucket, "unrelated", body(7), "", nil)
			ok(e)
		}
		checked2, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
		ok(e)
		if mode == "whole-refuses-unrelated" {
			if checked2.Ready {
				t.Fatal("whole conflict missed")
			}
			if _, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: preview.prepared}); e == nil {
				t.Fatal("whole stale committed")
			}
			_, b, e := s.GetObject(bucket, "replace")
			ok(e)
			if !bytes.Equal(b, body(1)) {
				t.Fatal("partial state changed")
			}
			t.Logf("stage1711 mode=%s preview=%d conflicts=%d prepared_before=%s ready_after=%v", mode, len(preview.entries), len(checked2.Conflicts), preview.prepared, checked2.Ready)
			_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "discard", Stage: id})
			ok(e)
			continue
		}
		if !checked2.Ready || checked2.Prepared != preview.prepared {
			t.Fatal("prepared changed unexpectedly", mode)
		}
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: preview.prepared})
		ok(e)
		now := live(bucket)
		equal := maps.Equal(now, preview.entries)
		if changed {
			if equal || now[bucket+"/unrelated"] != sha256.Sum256(body(7)) {
				t.Fatal("partial merge expected")
			}
			// Only the unrelated root should differ from preview.
			delete(now, bucket+"/unrelated")
			delete(preview.entries, bucket+"/unrelated")
			if !maps.Equal(now, preview.entries) {
				t.Fatal("other changed root")
			}
		} else if !equal {
			t.Fatal("unchanged view preview not exact", slices.Sorted(maps.Keys(now)))
		}
		t.Logf("stage1711 mode=%s preview_equal=%v prepared=%s", mode, equal, preview.prepared)
		_, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "discard", Stage: id})
		ok(e)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
