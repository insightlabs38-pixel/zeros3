package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWorkspaceSemanticReput5020(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("lab"))
	root := filepath.Join(runtime.GOROOT(), "src", "cmd", "compile", "internal", "ssa")
	files, e := os.ReadDir(root)
	must(e)
	var vals [][]byte
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".go" {
			b, e := os.ReadFile(filepath.Join(root, f.Name()))
			must(e)
			vals = append(vals, b)
			if len(vals) == 8 {
				break
			}
		}
	}
	if len(vals) != 8 {
		t.Fatal("real source files")
	}
	key := func(i int) string { return fmt.Sprintf("file-%02d.go", i) }
	put := func(bucket, key string, b []byte, meta string) {
		t.Helper()
		_, e = s.PutObject(bucket, key, b, "text/x-go", map[string]string{"source": meta})
		must(e)
	}
	for i, b := range vals {
		put("lab", key(i), b, "base")
	}
	app, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app", Members: []CaptureMember{{Name: "source", Kind: "snapshot", Bucket: "lab"}}}, func() {})
	must(e)
	w, e := s.captureFork(ctx, &CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "work", Fork: &CaptureForkRequest{Of: fmt.Sprintf("%s@%d", app.Series, app.Generation)}})
	must(e)
	if len(w.Members) != 1 {
		t.Fatal(w)
	}
	wb, prefix := w.Members[0].Bucket, w.Members[0].listPrefix()
	changed := func(i int) []byte {
		return append(append([]byte(nil), vals[i]...), []byte("\n// controlled independent edit\n")...)
	}
	for i, b := range vals {
		switch i {
		case 0:
			put("lab", key(i), b, "base")
			put(wb, prefix+key(i), changed(i), "base")
		case 1:
			put("lab", key(i), changed(i), "base")
			put(wb, prefix+key(i), b, "base")
		case 2:
			put("lab", key(i), b, "base")
			put(wb, prefix+key(i), b, "workspace-meta")
		case 3:
			put("lab", key(i), b, "base")
			must(s.DeleteObject(wb, prefix+key(i)))
		case 4:
			must(s.DeleteObject("lab", key(i)))
			put(wb, prefix+key(i), b, "base")
		case 5:
			put("lab", key(i), b, "app-meta")
			put(wb, prefix+key(i), b, "workspace-meta")
		case 6:
			put("lab", key(i), changed(i), "base")
			put(wb, prefix+key(i), changed(i), "base")
		case 7:
			put("lab", key(i), b, "base")
			put(wb, prefix+key(i), b, "base")
		}
	}
	saved, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: w.Series, Operation: newUUIDv7()}, func() {})
	must(e)
	of := fmt.Sprintf("%s@%d", saved.Series, saved.Generation)
	request := func(mode string, plan bool, resolve bool) CaptureRequest {
		q := CaptureRequest{Version: captureVersion, Series: app.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: of, DryRun: plan, ObjectCompare: mode}}
		if resolve {
			q.Apply.Take = map[string]string{"source": "ours"}
		}
		return q
	}
	exact, e := s.CaptureApply(ctx, request("", true, false), 100)
	must(e)
	if exact.Conflicts != 6 {
		t.Fatalf("default exact conflicts %+v", exact)
	}
	explicit, e := s.CaptureApply(ctx, request("exact", true, false), 100)
	must(e)
	if explicit.Conflicts != exact.Conflicts {
		t.Fatal("explicit exact changed")
	}
	sem, e := s.CaptureApply(ctx, request("semantic", true, false), 100)
	must(e)
	if sem.Conflicts != 1 || len(sem.Members) != 1 || len(sem.Members[0].Conflicts) != 1 || sem.Members[0].Conflicts[0].Path != key(5) {
		t.Fatalf("semantic plan %+v", sem)
	}
	if _, e = s.CaptureApply(ctx, request("not-a-mode", true, false), 100); e == nil {
		t.Fatal("unknown comparison mode")
	}
	_, before, e := s.GetObject("lab", key(0))
	must(e)
	if !bytes.Equal(before, vals[0]) {
		t.Fatal("dry run wrote data")
	}
	q := request("semantic", false, true)
	applied, e := s.CaptureApply(ctx, q, 100)
	must(e)
	if applied.Conflicts != 0 || applied.Capture == nil || applied.Transaction == "" {
		t.Fatalf("apply %+v", applied)
	}
	// All actual bodies and metadata on target, including true conflict resolution.
	for i := 0; i < 8; i++ {
		ent, body, e := s.GetObject("lab", key(i))
		if i == 3 || i == 4 {
			if e == nil {
				t.Fatal("removed object still visible", i)
			}
			continue
		}
		must(e)
		want := vals[i]
		if i == 0 || i == 1 || i == 6 {
			want = changed(i)
		}
		if !bytes.Equal(body, want) {
			t.Fatal("body", i)
		}
		_, m, e := s.HeadObject("lab", key(i))
		must(e)
		meta := "base"
		if i == 2 {
			meta = "workspace-meta"
		} else if i == 5 {
			meta = "app-meta"
		}
		if len(m.Metadata) != 1 || m.Metadata[0].Value != meta {
			t.Fatal("metadata", i, m.Metadata)
		}
		if ent == nil {
			t.Fatal("missing entry")
		}
	}
	if _, e = s.CaptureVerify(app.Series, applied.Capture.Generation); e != nil {
		t.Fatal(e)
	}
	replay, e := s.CaptureApply(ctx, q, 100)
	must(e)
	if replay.Capture == nil || !replay.Capture.Present || replay.Capture.Generation != applied.Capture.Generation {
		t.Fatal("idempotent apply", replay)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	if _, e = s.CaptureVerify(app.Series, applied.Capture.Generation); e != nil {
		t.Fatal("reopen", e)
	}
	t.Logf("actual_files=%d exact_conflicts=%d semantic_conflicts=%d transaction=%s new_generation=%d exact=true", len(vals), exact.Conflicts, sem.Conflicts, applied.Transaction, applied.Capture.Generation)
}
