package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogRecoveryLocalFollower2493(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	home := t.TempDir()
	origin, e := OpenStore(filepath.Join(home, "origin"))
	must(e)
	defer origin.Close()
	root := filepath.Join(home, "follower")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	c1 := Credentials{AccessKeyID: "LOCAL2493A", SecretAccessKey: "OwnedLocalSourceFollow2493"}
	c2 := Credentials{AccessKeyID: "LOCAL2493B", SecretAccessKey: "OwnedLocalDestFollow2493"}
	must(origin.CreateBucket("following"))
	must(origin.KeepVersions("following"))
	for i := range 3 {
		_, e = origin.PutObject("following", fmt.Sprint(i), raw[i*65536:(i+1)*65536], "application/octet-stream", nil)
		must(e)
	}
	ss := httptest.NewServer(NewServer(origin, c1, "us-east-1"))
	ds := httptest.NewServer(NewServer(s, c2, "us-east-1"))
	cfg := followConfig{Source: syncClientConfig{Endpoint: ss.URL, Creds: c1, Region: "us-east-1", HTTPClient: ss.Client()}, Dest: syncClientConfig{Endpoint: ds.URL, Creds: c2, Region: "us-east-1", HTTPClient: ds.Client()}, Bucket: "following", Limit: 128}
	rep, e := followRun(context.Background(), cfg)
	must(e)
	ss.Close()
	ds.Close()
	f, e := s.FollowShow("following")
	must(e)
	if f.Generation == 0 || f.Applying != 0 || rep.Generation != f.Generation {
		t.Fatal("actual native followed bucket", f, rep)
	}
	for i := range 3 {
		_, b, e := s.GetObject("following", fmt.Sprint(i))
		must(e)
		if !bytes.Equal(b, raw[i*65536:(i+1)*65536]) {
			t.Fatal("actual follower body")
		}
	}
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(home, fmt.Sprintf("domain%d", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	p, e := s.recoveryState()
	must(e)
	if len(p.Settings.Buckets) != 1 || !p.Settings.Buckets[0].Follows {
		t.Fatal("recorded actual follower flag")
	}
	wire, e := p.seal()
	must(e)
	path := filepath.Join(home, "plan.json")
	must(os.WriteFile(path, wire, 0600))
	same := p.compare(p)
	if !same.Same || len(same.FollowState) != 1 || !same.FollowState[0].Planned || !same.FollowState[0].Observed || !same.FollowState[0].LocalOnly {
		t.Fatal("local declaration even when observed", same)
	}
	pr, e := s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	if pr.Meta == nil || !pr.Meta.Published || pr.Uncovered != 0 {
		t.Fatal("actual native protection capture", pr)
	}
	dest := filepath.Join(home, "recovered")
	recovered, e := runRecovery(path, dest, recoveryOptions{Domains: domains})
	must(e)
	if !recovered.Same || len(recovered.FollowState) != 1 {
		t.Fatal("actual checked restore", recovered)
	}
	notice := recovered.FollowState[0]
	if notice.Bucket != "following" || !notice.Planned || notice.Observed || !notice.LocalOnly {
		t.Fatal("silent follower state loss", notice)
	}
	encoded, e := json.Marshal(recovered)
	must(e)
	for _, secret := range []string{c1.AccessKeyID, c2.AccessKeyID, c1.SecretAccessKey, c2.SecretAccessKey, ss.URL, ds.URL} {
		if bytes.Contains(encoded, []byte(secret)) {
			t.Fatal("unnecessary binding disclosure")
		}
	}
	z, e := OpenStore(dest)
	must(e)
	defer z.Close()
	if _, e = z.FollowShow("following"); e == nil {
		t.Fatal("local follower association unexpectedly restored")
	}
	for i := range 3 {
		_, b, e := z.GetObject("following", fmt.Sprint(i))
		must(e)
		if !bytes.Equal(b, raw[i*65536:(i+1)*65536]) {
			t.Fatal("exact restored data")
		}
	}
	v, e := z.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	_, e = z.PutObject("following", "local-only", []byte("independent restored writable bucket"), "", nil)
	must(e)
	if _, _, e = origin.GetObject("following", "local-only"); e == nil {
		t.Fatal("private restored local write reached source")
	}
	t.Logf("actual followed source generation=%d exact restore same=%v explicitly local planned=%v observed=%v source data unchanged and recovered local write", f.Generation, recovered.Same, notice.Planned, notice.Observed)
}
