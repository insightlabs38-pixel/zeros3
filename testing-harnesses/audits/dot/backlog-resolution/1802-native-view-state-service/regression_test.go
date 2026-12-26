package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeViewStateIdentity1783(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			defer func() { s.Close() }()
			s.writeSnapCatalogs = true
			ok(s.CreateBucket("fixture"))
			for i := range n {
				off := (i % 512) * 4096
				_, e = s.PutObject("fixture", fmt.Sprintf("p/k%06d", i), src[off:off+4096], "text/plain", nil)
				ok(e)
			}
			v, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			_, e = w.WriteAt(src[2<<20:3<<20], 0)
			ok(e)
			v, e = w.Commit()
			ok(e)
			ok(w.Close())
			tree, e := s.FileTreeCreate()
			ok(e)
			ms := []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture", Prefix: "p"}, {Name: "disk", Kind: "volume", ID: v.Volume}, {Name: "tree", Kind: "tree", ID: tree.Tree}}
			open := func(m []ViewMember) *ViewResult {
				r, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: m}, nil)
				ok(e)
				return r
			}
			inspect := func(r *ViewResult, desc string) *ViewStateIdentity {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				ts := time.Now()
				x, e := s.ViewState(t.Context(), r.View)
				ok(e)
				runtime.ReadMemStats(&b)
				if x.NativeCut != r.Cut || x.State == r.Cut || len(x.Members) != 3 {
					t.Fatal(x, r.Cut)
				}
				t.Logf("viewState1783 n=%d %s ns=%d alloc=%d", n, desc, time.Since(ts).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				return x
			}
			first := open(ms)
			a := inspect(first, "catalog")
			c, e := s.snapCatalogAt(first.Members[0].ID)
			ok(e)
			if c == nil {
				t.Fatal("expected catalog")
			}
			// Build a distinct legacy descriptor from the SAME immutable manifest rows,
			// avoiding any assumption that changing a flag defeats a cached scope.
			d, e := s.readSnapshot(first.Members[0].ID)
			ok(e)
			d.SnapshotID = newUUIDv7()
			d.CreatedAt = time.Now().UTC()
			s.writeSnapCatalogs = false
			frame, e := encodeSnapshotDescriptor(d)
			ok(e)
			offer, e := s.SnapshotImport(frame)
			ok(e)
			if offer.Status != "imported" && offer.Status != "present" {
				t.Fatal(offer)
			}
			c, e = s.snapCatalogAt(d.SnapshotID)
			ok(e)
			if c != nil {
				t.Fatal("expected legacy")
			}
			legacy := slices.Clone(ms)
			legacy[0].Bucket = ""
			legacy[0].Prefix = ""
			legacy[0].ID = d.SnapshotID
			slices.Reverse(legacy)
			second := open(legacy)
			b := inspect(second, "legacy")
			if first.Cut == second.Cut || a.State != b.State || !slices.Equal(a.Members, b.Members) {
				t.Fatal("fresh representation normalization", a, b)
			}
			s.writeSnapCatalogs = true
			_, e = s.PutObject("fixture", "outside", []byte("not in p"), "", nil)
			ok(e)
			third := open(ms)
			cc := inspect(third, "fresh-unrelated")
			if cc.State != a.State {
				t.Fatal("unrelated drift", cc, a)
			}
			_, e = s.PutObject("fixture", "p/k000000", src[:4096], "text/plain", map[string]string{"changed": "metadata"})
			ok(e)
			fourth := open(ms)
			dd := inspect(fourth, "same-body-metadata")
			if dd.State == a.State {
				t.Fatal("revision identity lost")
			}
			if again := inspect(first, "old-pinned"); again.State != a.State {
				t.Fatal("old pin changed")
			}
			w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			vv, e := w.CommitNote([]byte(`{"state":"changed"}`))
			ok(e)
			ok(w.Close())
			if vv.Gen <= v.Gen {
				t.Fatal(vv.Gen)
			}
			fifth := open(ms)
			ee := inspect(fifth, "typed-note")
			if ee.State == dd.State {
				t.Fatal("typed revision lost")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, e = s.ViewState(ctx, first.View); e == nil {
				t.Fatal("cancel accepted")
			}
			ok(s.ViewEnd(second.View, nil))
			if _, e = s.ViewState(t.Context(), second.View); e == nil {
				t.Fatal("ended view")
			}
			for _, r := range []*ViewResult{first, third, fourth, fifth} {
				ok(s.ViewEnd(r.View, nil))
			}
			ok(s.Close())
			s, e = OpenStore(dir)
			ok(e)
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
func TestBacklogNativeViewStateService1802(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_VIEW_STATE_CLI_1802") == "1" {
		runView([]string{"state", "-endpoint", os.Getenv("ZS_VIEW_STATE_ENDPOINT_1802"), "-access-key", "LOCAL1802", "-secret-key", "NativeViewStateLocalOnly", "-region", "us-east-1", os.Getenv("ZS_VIEW_STATE_ID_1802")})
		os.Exit(0)
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	a, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "owner-a"})
	ok(e)
	b, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "owner-b"})
	ok(e)
	oa, e := s.ownFind(a.ID)
	ok(e)
	ok(s.ownCreateBucket(oa, "owned-a"))
	for i := range 128 {
		_, e = s.PutObject("owned-a", fmt.Sprintf("key-%03d", i), []byte(fmt.Sprint(i)), "", nil)
		ok(e)
	}
	creds := Credentials{AccessKeyID: "LOCAL1802", SecretAccessKey: "NativeViewStateLocalOnly"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Region: "us-east-1", Creds: creds}
	pa, pb := zeros3OwnerPrefix+a.ID, prefixOwner1802(b.ID)
	req := ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: "owned-a"}}}
	data, e := json.Marshal(req)
	ok(e)
	resp, raw, e := cfg.signAndDo(t.Context(), http.MethodPost, pa+zeros3ViewPath, data, map[string]string{"Content-Type": "application/json"})
	ok(e)
	if resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode, string(raw))
	}
	var v ViewResult
	ok(json.Unmarshal(raw, &v))
	local, e := s.ViewState(t.Context(), v.View)
	ok(e)
	q := url.Values{"view": {v.View}, "state": {"1"}}
	get := func(path string, q url.Values) (int, []byte) {
		r, p, e := cfg.signAndDo(t.Context(), http.MethodGet, path+"?"+q.Encode(), nil, nil)
		ok(e)
		return r.StatusCode, p
	}
	for _, prefix := range []string{"", pa} {
		code, raw := get(prefix+zeros3ViewPath, q)
		if code != 200 {
			t.Fatal(code, string(raw))
		}
		var x ViewStateIdentity
		ok(json.Unmarshal(raw, &x))
		if x.State != local.State || x.NativeCut != local.NativeCut || !slices.Equal(x.Members, local.Members) {
			t.Fatal(x, local)
		}
	}
	code, raw := get(pb+zeros3ViewPath, q)
	if code == 200 {
		t.Fatal("other owner got state", string(raw))
	}
	for _, bad := range []url.Values{{"view": {v.View}, "state": {"wrong"}}, {"state": {"1"}}, {"view": {v.View}, "state": {"1"}, "path": {"objects/x"}}} {
		if code, _ = get(pa+zeros3ViewPath, bad); code == 200 {
			t.Fatal("malformed query", bad)
		}
	}
	code, raw = get(pa+zeros3ViewPath, url.Values{"view": {v.View}})
	if code != 200 {
		t.Fatal(code, string(raw))
	}
	var ordinary ViewRecord
	ok(json.Unmarshal(raw, &ordinary))
	if ordinary.Cut != v.Cut {
		t.Fatal(ordinary)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeViewStateService1802$")
	cmd.Env = append(os.Environ(), "ZS_VIEW_STATE_CLI_1802=1", "ZS_VIEW_STATE_ENDPOINT_1802="+server.URL, "ZS_VIEW_STATE_ID_1802="+v.View)
	raw, e = cmd.Output()
	ok(e)
	var cli ViewStateIdentity
	ok(json.Unmarshal(raw, &cli))
	if cli.State != local.State || cli.NativeCut != local.NativeCut {
		t.Fatal(cli, local)
	}
	ok(s.ViewEnd(v.View, oa))
	if code, _ = get(pa+zeros3ViewPath, q); code == 200 {
		t.Fatal("ended view returned state")
	}
	verify, e := s.Verify(true)
	ok(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Log("actual signed owner view state, distinct owner refusal, ordinary renewal unchanged, strict query, native CLI and ended lease")
}
func prefixOwner1802(id string) string { return zeros3OwnerPrefix + id }
