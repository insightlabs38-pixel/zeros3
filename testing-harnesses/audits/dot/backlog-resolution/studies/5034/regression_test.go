package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestGenerationHistory5034(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	want := map[string][]RootGenerationInfo{}
	add := func(kind string, g uint64, created time.Time, commit [32]byte, bytes int64) {
		want[kind] = append(want[kind], RootGenerationInfo{g, created.UTC(), hex.EncodeToString(commit[:]), bytes})
	}
	v, e := s.VolumeCreate(1<<20, VolumeGeometry{})
	must(e)
	add("volume", v.Gen, v.Created, v.commit, v.Size)
	tr, e := s.FileTreeCreate()
	must(e)
	add("tree", tr.Gen, tr.Created, tr.commit, tr.Counts.Bytes)
	rr, e := s.RecordsCreate("real source history")
	must(e)
	add("records", rr.Gen, rr.Created, rr.commit, rr.KeyBytes+rr.ValueBytes)
	ids := map[string]string{"volume": v.Volume, "tree": tr.Tree, "records": rr.ID}
	for i, name := range []string{"bytes/bytes.go", "io/io.go", "context/context.go"} {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", name))
		must(e)
		if len(b) == 0 {
			t.Fatal(name)
		}
		w, e := s.VolumeOpenWriter(ids["volume"], v.Gen)
		must(e)
		_, e = w.WriteAt(b, int64(i*128<<10))
		must(e)
		v, e = w.Commit()
		must(e)
		must(w.Close())
		add("volume", v.Gen, v.Created, v.commit, v.Size)
		tw, e := s.FileTreeOpen(ids["tree"], tr.Gen)
		must(e)
		f, e := tw.OpenFile(fmt.Sprintf("source-%d", i), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0644)
		must(e)
		_, e = f.WriteAt(b, 0)
		must(e)
		must(f.Close())
		tr, e = tw.Commit()
		must(e)
		must(tw.Close())
		add("tree", tr.Gen, tr.Created, tr.commit, tr.Counts.Bytes)
		rw, e := s.RecordsCommit(ids["records"], &RecordBatch{Expect: rr.Gen, Ops: []RecordOp{{Op: "put", Key: name, Value: b}}})
		must(e)
		rr = rw.Root
		add("records", rr.Gen, rr.Created, rr.commit, rr.KeyBytes+rr.ValueBytes)
	}
	creds := Credentials{AccessKeyID: "local-reference", SecretAccessKey: "local-reference-key"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
	check := func(kind string, rows []RootGenerationInfo) {
		t.Helper()
		w := want[kind]
		if !slices.Equal(rows, w) {
			t.Fatalf("%s generation history got=%+v want=%+v", kind, rows, w)
		}
	}
	modes := map[string]string{"volume": zeros3VolumePrefix, "tree": zeros3TreePrefix, "records": zeros3RecordsPrefix}
	for _, kind := range []string{"volume", "tree", "records"} {
		rows, e := s.GenerationHistory(kind, ids[kind])
		must(e)
		check(kind, rows)
		key := kind
		if kind == "records" {
			key = "id"
		}
		q := url.Values{key: {ids[kind]}, "long": {"1"}}
		resp, b, e := cfg.signAndDo(ctx, http.MethodGet, modes[kind]+"generations?"+q.Encode(), nil, nil)
		must(e)
		if resp.StatusCode != 200 {
			t.Fatal(kind, resp.StatusCode, string(b))
		}
		var got []RootGenerationInfo
		if kind == "records" {
			must(json.Unmarshal(b, &got))
		} else {
			var wrap struct{ Generations []RootGenerationInfo }
			must(json.Unmarshal(b, &wrap))
			got = wrap.Generations
		}
		check(kind, got)
		q.Del("long")
		resp, b, e = cfg.signAndDo(ctx, http.MethodGet, modes[kind]+"generations?"+q.Encode(), nil, nil)
		must(e)
		if resp.StatusCode != 200 {
			t.Fatal(kind, resp.StatusCode, string(b))
		}
		var simple []uint64
		if kind == "records" {
			must(json.Unmarshal(b, &simple))
		} else {
			var wrap struct{ Generations []uint64 }
			must(json.Unmarshal(b, &wrap))
			simple = wrap.Generations
		}
		if !slices.Equal(simple, []uint64{1, 2, 3, 4}) {
			t.Fatal(kind, simple)
		}
		q.Set("long", "2")
		resp, _, e = cfg.signAndDo(ctx, http.MethodGet, modes[kind]+"generations?"+q.Encode(), nil, nil)
		must(e)
		if resp.StatusCode == 200 {
			t.Fatal("invalid option accepted", kind)
		}
		t.Logf("kind=%s retained=%d native_and_loopback_exact=true old_wire_shape=true", kind, len(rows))
	}
	srv.Close()
	if _, e = s.GenerationHistory("volume", newUUIDv7()); e == nil {
		t.Fatal("missing volume accepted")
	}
	if _, e = s.GenerationHistory("unknown", ids["volume"]); e == nil {
		t.Fatal("unknown kind accepted")
	}
	if !ownerOps["GET "+zeros3RecordsPrefix+"generations"] {
		t.Fatal("own record history route missing")
	}
	n, e := s.VolumeRetain(ids["volume"], 2)
	must(e)
	if n != 2 {
		t.Fatal(n)
	}
	n, e = s.FileTreeRetain(ids["tree"], 2)
	must(e)
	if n != 2 {
		t.Fatal(n)
	}
	n, e = s.RecordsRetain(ids["records"], 2)
	must(e)
	if n != 2 {
		t.Fatal(n)
	}
	for kind, w := range want {
		want[kind] = w[2:]
		rows, e := s.GenerationHistory(kind, ids[kind])
		must(e)
		check(kind, rows)
	}
	must(s.Close())
	s = nil
	s, e = OpenStore(dir)
	must(e)
	for kind := range want {
		rows, e := s.GenerationHistory(kind, ids[kind])
		must(e)
		check(kind, rows)
	}
}
