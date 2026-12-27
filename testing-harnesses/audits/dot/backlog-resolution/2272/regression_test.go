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
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogMirrorNativeProcessCut2272(t *testing.T) {
	const bucket = "cut2272"
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	cred := Credentials{AccessKeyID: "LOCAL2272", SecretAccessKey: "MirrorNativeProcessCut"}
	if d := os.Getenv("Z3_MIRROR_CUT_DIR"); d != "" {
		cfg := syncClientConfig{Endpoint: os.Getenv("Z3_MIRROR_CUT_ENDPOINT"), Creds: cred, Region: "us-east-1", Out: io.Discard}
		m := &changesMirror{dir: d, src: changesFrom(cfg), get: changesS3Get(cfg), checkpointMode: "journal"}
		must(m.lockDir())
		must(m.load(bucket, ""))
		stage := os.Getenv("Z3_MIRROR_CUT_STAGE")
		if stage == "after" {
			must(m.run(ctx, 0, 0))
			os.Exit(77)
		}
		want := map[string]*ChangeObject{}
		h, end, e := m.src(ctx, ChangesQuery{Bucket: bucket, After: m.st.Cursor}, func(e *ChangeEvent) error {
			if e.Op == "put" {
				want[e.Key] = e.New
			} else if e.Op == "delete" {
				want[e.Key] = nil
			}
			return nil
		})
		must(e)
		if m.st.Store == "" {
			m.st.Store = h.Store
		}
		must(m.settle(ctx, want))
		m.st.Cursor, m.st.Through = end.Cursor, end.Through
		var row mirrorMetaRecord
		if stage == "before-compact" {
			row = mirrorMetaRecord{Kind: "base", State: m.st}
		} else {
			st := m.st
			st.Objects = nil
			row = mirrorMetaRecord{Kind: "delta", Parent: m.checkpoint.Head, Origin: m.checkpoint.Base, State: st, Put: map[string]ChangesMirrorEntry{}}
			for k := range m.dirty {
				if v, ok := m.st.Objects[k]; ok {
					row.Put[k] = v
				} else {
					row.Del = append(row.Del, k)
				}
			}
			slices.Sort(row.Del)
		}
		b, e := json.Marshal(row)
		must(e)
		_, e = m.writeMeta(b)
		must(e)
		os.Exit(77)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket(bucket))
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	source, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	put := func(i, j int) {
		at := (i*23 + j*211) % (len(source) - 4096)
		body := append([]byte(nil), source[at:at+4096]...)
		body = append(body, []byte(fmt.Sprintf("%d/%d", i, j))...)
		r, _, e := cfg.signAndDo(ctx, http.MethodPut, fmt.Sprintf("/%s/key-%03d", bucket, i), body, nil)
		must(e)
		if r.StatusCode != 200 {
			t.Fatal("actual put", r.StatusCode)
		}
	}
	for i := 0; i < 32; i++ {
		put(i, 0)
	}
	d, legacyDir := t.TempDir(), t.TempDir()
	open := func(dir, mode string) *changesMirror {
		m := &changesMirror{dir: dir, src: changesFrom(cfg), get: changesS3Get(cfg), checkpointMode: mode}
		must(m.lockDir())
		must(m.load(bucket, ""))
		return m
	}
	m := open(d, "journal")
	must(m.run(ctx, 0, 0))
	if m.checkpoint == nil {
		t.Fatal("journal")
	}
	legacy := open(legacyDir, "snapshot")
	defer legacy.unlockDir()
	must(legacy.run(ctx, 0, 0))
	if !reflect.DeepEqual(m.st, legacy.st) {
		t.Fatal("initial exact")
	}
	m.unlockDir()
	run := func(stage string) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogMirrorNativeProcessCut2272$")
		cmd.Env = append(os.Environ(), "Z3_MIRROR_CUT_DIR="+d, "Z3_MIRROR_CUT_ENDPOINT="+srv.URL, "Z3_MIRROR_CUT_STAGE="+stage)
		out, e := cmd.CombinedOutput()
		ex, ok := e.(*exec.ExitError)
		if !ok || ex.ExitCode() != 77 {
			t.Fatal("expected child process cut", stage, e, string(out))
		}
	}
	for stage := 1; stage <= 2; stage++ {
		oldJson, e := os.ReadFile(filepath.Join(d, "mirror.json"))
		must(e)
		before := m.st
		if stage == 1 {
			put(3, stage)
			put(7, stage)
		} else {
			for i := 0; i < 28; i++ {
				put(i, stage)
			}
		}
		where := "before-delta"
		if stage == 2 {
			where = "before-compact"
		}
		run(where)
		m = open(d, "journal")
		if !reflect.DeepEqual(m.st, before) {
			t.Fatal("uncommitted record exposed", stage)
		}
		oldAfter, e := os.ReadFile(filepath.Join(d, "mirror.json"))
		must(e)
		if !bytes.Equal(oldAfter, oldJson) {
			t.Fatal("old pointer changed before commit")
		}
		m.unlockDir()
		must(legacy.run(ctx, 0, 0))
		run("after")
		m = open(d, "journal")
		if !reflect.DeepEqual(m.st, legacy.st) {
			t.Fatal("committed native state", stage)
		}
		if stage == 2 && m.checkpoint.Steps != 0 {
			t.Fatal("dense native compact", m.checkpoint)
		}
		for k, x := range m.st.Objects {
			a, e := os.ReadFile(filepath.Join(d, "blobs", x.SHA256))
			must(e)
			b, e := os.ReadFile(filepath.Join(legacyDir, "blobs", legacy.st.Objects[k].SHA256))
			must(e)
			if !bytes.Equal(a, b) {
				t.Fatal("exact body", k)
			}
		}
		m.unlockDir()
	}
	t.Log("actual native signed sparse delta and dense compaction: child exits immediately after record sync and immediately after publication; old/new checkpoint and all body bytes exact, lock reacquired")
}
