package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogUnrelatedAuthorityCache2686(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	s.SetWindowCache(0)
	type target struct {
		name          string
		data          []byte
		sha, identity [32]byte
		rec           *authRecord
	}
	var targets []target
	for _, name := range []string{"gofmt", "link"} {
		sub := "bin"
		if name == "link" {
			sub = "pkg/tool/linux_amd64"
		}
		a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/toolchain/go", sub, name))
		must(e)
		b, e := os.ReadFile(filepath.Join(root, "zs-go128rc1/go", sub, name))
		must(e)
		a = a[:min(len(a), 4<<20)]
		b = b[:min(len(b), 4<<20)]
		bs, ts := sha256.Sum256(a), sha256.Sum256(b)
		idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
		must(e)
		blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: a}}, xdFromDw(idx.Match(b)), b, ts, xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true})
		must(e)
		_, e = s.PutObject("fixture", name+"-base", a, "", nil)
		must(e)
		_, e = s.PutObject("fixture", name, b, "", nil)
		must(e)
		_, bm, e := s.HeadObject("fixture", name+"-base")
		must(e)
		must(s.authEnsurePin(&authObj{sha: bs, man: bm, bucket: "fixture", key: name + "-base"}))
		pieces, e := s.authWritePieces(t.Context(), blob)
		must(e)
		rec := &authRecord{SHA: ts, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
		_, _, e = s.authProve(rec, 4)
		must(e)
		must(s.authPublish(rec))
		targets = append(targets, target{name, b, ts, authProgIdentity(rec), rec})
	}
	cred := Credentials{AccessKeyID: "LOCAL2686", SecretAccessKey: "OwnedUnrelatedProgramFixture"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	read := func() {
		for _, x := range targets {
			path := syncObjectPath("fixture", x.name)
			r, body, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			must(e)
			if r.StatusCode != 200 || !bytes.Equal(body, x.data) {
				t.Fatal("exact whole", x.name)
			}
			for i := 0; i < 8; i++ {
				off := min(i*128<<10, len(x.data)-4096)
				r, body, e = cfg.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
				must(e)
				if r.StatusCode != 206 || !bytes.Equal(body, x.data[off:off+4096]) {
					t.Fatal("exact range", x.name, i)
				}
			}
		}
	}
	for i := 0; i < 3; i++ {
		read()
	}
	warm := s.xdprogs.stats()
	gen0 := s.auth.gen.Load()
	tags := 0
	for _, entry := range s.xdprogs.m {
		if entry.tag != ([32]byte{}) && entry.agen == gen0 {
			tags++
		}
	}
	if warm.Entries < 30 || tags != warm.Entries {
		t.Fatal("actual warmed native tagged programs", warm, tags)
	}
	unrelated, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	old := unrelated[1<<20 : 2<<20]
	body := unrelated[2<<20 : 3<<20]
	_, e = s.PutObject("fixture", "unrelated", old, "", nil)
	must(e)
	_, e = s.PutObject("fixture", "unrelated", body, "", nil)
	must(e)
	_, man, e := s.HeadObject("fixture", "unrelated")
	must(e)
	must(s.authEnsurePin(&authObj{sha: sha256.Sum256(body), man: man, bucket: "fixture", key: "unrelated"}))
	gen1 := s.auth.gen.Load()
	if gen1 == gen0 {
		t.Fatal("actual unrelated authority did not advance")
	}
	keep := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", Prefix: "unrelated", KeepLast: &keep})
	must(e)
	if len(plan.Versions) != 1 {
		t.Fatal("actual unrelated prune", len(plan.Versions))
	}
	must(s.ApplyHistoryPrune(&plan))
	after := s.xdprogs.stats()
	if after.Entries != 0 {
		t.Fatal("stock coarse purge did not evict", after)
	}
	for _, x := range targets {
		r, e := s.authLoad(x.sha)
		must(e)
		if r == nil || authProgIdentity(r) != x.identity {
			t.Fatal("unchanged actual program identity", x.name)
		}
		_, _, e = s.authProve(r, 4)
		must(e)
	}
	// Proof readers do not populate the serving cache.
	proof := s.xdprogs.stats()
	if proof.Entries != 0 {
		t.Fatal("proof populated serving cache", proof)
	}
	read()
	first := s.xdprogs.stats()
	read()
	last := s.xdprogs.stats()
	_, got, e := s.GetObject("fixture", "unrelated")
	must(e)
	if !bytes.Equal(got, body) {
		t.Fatal("actual unrelated")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual unrelated authority gen=%d→%d prior native entries=%d bytes=%d tagged=%d after=%d/%d first rewarm misses=%d entries=%d following misses=%d; both exact program identities and full/deep verified", gen0, gen1, warm.Entries, warm.Bytes, tags, after.Entries, after.Bytes, first.Misses-after.Misses, first.Entries, last.Misses-first.Misses)
}
