package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeMirrorMetadata2262(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	const bucket = "mirror2262"
	must(s.CreateBucket(bucket))
	cred := Credentials{AccessKeyID: "LOCAL2262", SecretAccessKey: "NativeMirrorMetadata"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	key := func(i int) string { return fmt.Sprintf("actual-%07d", i) }
	put := func(i, j int) {
		b := append([]byte(nil), lines[(i*97+j*127)%len(lines)]...)
		b = append(b, []byte(fmt.Sprintf("\nsource-coordinate=%d/%d", i, j))...)
		r, _, e := cfg.signAndDo(ctx, http.MethodPut, "/"+bucket+"/"+key(i), b, nil)
		must(e)
		if r.StatusCode != 200 {
			t.Fatal("put", r.StatusCode)
		}
	}
	del := func(i int) {
		r, _, e := cfg.signAndDo(ctx, http.MethodDelete, "/"+bucket+"/"+key(i), nil, nil)
		must(e)
		if r.StatusCode != 204 {
			t.Fatal("delete", r.StatusCode)
		}
	}
	for i := 0; i < 1024; i++ {
		put(i, 0)
	}
	open := func(dir, mode string) *changesMirror {
		m := &changesMirror{dir: dir, src: changesFrom(cfg), get: changesS3Get(cfg), checkpointMode: mode}
		must(m.lockDir())
		must(m.load(bucket, ""))
		return m
	}
	d, ld := t.TempDir(), t.TempDir()
	m := open(d, "auto")
	defer func() { m.unlockDir() }()
	legacy := open(ld, "snapshot")
	defer legacy.unlockDir()
	must(m.run(ctx, 0, 0))
	must(legacy.run(ctx, 0, 0))
	if m.checkpoint == nil || legacy.checkpoint != nil || !reflect.DeepEqual(m.st, legacy.st) {
		t.Fatal("initial adaptive identity", m.checkpoint)
	}
	contender := &changesMirror{dir: d}
	if contender.lockDir() == nil {
		contender.unlockDir()
		t.Fatal("second writer admitted")
	}
	var full, delta int64
	for page := 1; page <= 8; page++ {
		for n := 0; n < 12; n++ {
			put((page*63+n*7)%1024, page)
		}
		for n := 0; n < 3; n++ {
			del((page*57 + n*19 + 13) % 1024)
		}
		put(1024+page, page)
		old := *m.checkpoint
		must(m.run(ctx, 0, 0))
		must(legacy.run(ctx, 0, 0))
		if !reflect.DeepEqual(m.st, legacy.st) {
			t.Fatal("native state differs", page)
		}
		b, e := os.ReadFile(legacy.statePath())
		must(e)
		full += int64(len(b))
		ptr, e := os.ReadFile(m.statePath())
		must(e)
		if m.checkpoint.Base != old.Base || m.checkpoint.Steps <= old.Steps {
			t.Fatal("sparse did not append metadata", page, *m.checkpoint)
		}
		delta += int64(len(ptr)) + m.checkpoint.DeltaBytes - old.DeltaBytes
		m.unlockDir()
		m = open(d, "auto")
		if !reflect.DeepEqual(m.st, legacy.st) {
			t.Fatal("reopen state", page)
		}
	}
	if delta >= full/4 {
		t.Fatal("incremental metadata ineffective", full, delta)
	}
	// Unreferenced valid record does not change recovery. Dense compaction later reclaims it.
	orphan, e := m.writeMeta([]byte("unreferenced metadata receipt"))
	must(e)
	m.unlockDir()
	m = open(d, "auto")
	if !reflect.DeepEqual(m.st, legacy.st) {
		t.Fatal("orphan changed state")
	}
	oldHead := m.checkpoint.Head
	headPath := filepath.Join(m.metaDir(), oldHead)
	body, e := os.ReadFile(headPath)
	must(e)
	must(os.Remove(headPath))
	probe := &changesMirror{dir: d}
	if e = probe.load(bucket, ""); e == nil {
		t.Fatal("missing live record accepted")
	}
	must(saveFileSynced(headPath, body))
	for i := 0; i < 800; i++ {
		put(i, 99)
	}
	must(m.run(ctx, 0, 0))
	must(legacy.run(ctx, 0, 0))
	if !reflect.DeepEqual(m.st, legacy.st) || m.checkpoint == nil || m.checkpoint.Steps != 0 {
		t.Fatal("dense exact compaction", m.checkpoint)
	}
	if _, e = os.Stat(filepath.Join(m.metaDir(), orphan)); !os.IsNotExist(e) {
		t.Fatal("orphan not reclaimed", e)
	}
	// Capability to explicitly recover old full JSON for older consumers.
	m.checkpointMode = "snapshot"
	must(m.save())
	if m.checkpoint != nil {
		t.Fatal("snapshot compatibility")
	}
	fullJSON, e := os.ReadFile(m.statePath())
	must(e)
	var restored ChangesMirror
	must(json.Unmarshal(fullJSON, &restored))
	if restored.Format != changesMirrorFormat || !reflect.DeepEqual(restored, legacy.st) {
		t.Fatal("old snapshot exact")
	}
	m.unlockDir()
	m = open(d, "auto")
	if m.checkpoint != nil || !reflect.DeepEqual(m.st, legacy.st) {
		t.Fatal("old format reopen")
	}
	// Actual bytes named by restored mirror remain exact independently.
	for _, k := range []string{key(10), key(700), key(950)} {
		e, ok := m.st.Objects[k]
		if !ok {
			t.Fatal("expected key", k)
		}
		b, err := os.ReadFile(filepath.Join(m.dir, "blobs", e.SHA256))
		must(err)
		other, err := os.ReadFile(filepath.Join(legacy.dir, "blobs", legacy.st.Objects[k].SHA256))
		must(err)
		if !bytes.Equal(b, other) {
			t.Fatal("body identity", k)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual signed 8 sparse pages full=%d native metadata=%d; every reopen matches legacy; dense compact, exclusive writer, orphan/missing and old JSON conversion exact", full, delta)
}
