package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogUnrelatedAuthorityCache2694(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2694", SecretAccessKey: "OwnedUnrelatedProgramFixture"}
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
	type admission struct {
		key   xdProgKey
		tag   [32]byte
		bytes int64
	}
	var ads []admission
	for _, entry := range s.xdprogs.m {
		ads = append(ads, admission{entry.k, entry.tag, entry.p.size()})
	}
	// Explicit reference, no production retention. Only direct current top
	// records of known depth1 may qualify. Match exact tag, entire record
	// generation/identity and native direct closure presence.
	eligible := func() (int, int64, error) {
		var n int
		var charge int64
		for _, x := range targets {
			obj, _, e := s.HeadObject("fixture", x.name)
			if errors.Is(e, errNoSuchKey) {
				continue
			}
			if e != nil {
				return 0, 0, e
			}
			rec, e := s.authLoad(x.sha)
			if e != nil {
				return 0, 0, e
			}
			if rec == nil || rec.Gen != x.rec.Gen || rec.Depth != 1 || authProgIdentity(rec) != x.identity {
				continue
			}
			if e = s.authCheckClosure(rec); e != nil {
				return 0, 0, e
			}
			for _, a := range ads {
				if a.key.prog == x.identity && a.tag == obj.manifestSHA256 {
					n++
					charge += a.bytes
				}
			}
		}
		return n, charge, nil
	}
	n0, bytes0, e := eligible()
	must(e)
	if n0 != warm.Entries || bytes0 != warm.Bytes {
		t.Fatal("actual top provenance not complete", n0, bytes0, warm)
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
	at := time.Now()
	n1, bytes1, e := eligible()
	must(e)
	wall := time.Since(at)
	if n1 != n0 || bytes1 != bytes0 {
		t.Fatal("unrelated exact top eligibility lost", n1, bytes1)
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
	// Actual related replacement: same logical target, distinct exact
	// envelope and record generation. Its old cached program keys must not
	// qualify. Then remove and prune the other target's current tag.
	x := targets[0]
	a, e := os.ReadFile(filepath.Join(root, "zs-dot.xdz0Ui/toolchain/go", "bin", "gofmt"))
	must(e)
	a = a[:min(len(a), 4<<20)]
	bs := sha256.Sum256(a)
	idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	must(e)
	blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: a}}, xdFromDw(idx.Match(x.data)), x.data, x.sha, xdEncOpts{span: 64 << 10, program: 64 << 10, coding: true, resid: true, demote: true})
	must(e)
	pieces, e := s.authWritePieces(t.Context(), blob)
	must(e)
	rec := &authRecord{SHA: x.sha, Size: int64(len(x.data)), Gen: x.rec.Gen + 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
	_, _, e = s.authProve(rec, 4)
	must(e)
	must(s.authPublish(rec))
	if authProgIdentity(rec) == x.identity {
		t.Fatal("actual replacement did not change program identity")
	}
	n2, bytes2, e := eligible()
	must(e)
	if n2 <= 0 || n2 >= n1 {
		t.Fatal("related record replacement selection", n2, n1)
	}
	must(s.DeleteObject("fixture", targets[1].name))
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", Key: targets[1].name, KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	n3, bytes3, e := eligible()
	must(e)
	if n3 != 0 || bytes3 != 0 {
		t.Fatal("retired top tag qualified", n3, bytes3)
	}
	_, current, e := s.GetObject("fixture", x.name)
	must(e)
	if !bytes.Equal(current, x.data) {
		t.Fatal("actual related replacement content")
	}
	_, _, e = s.GetObject("fixture", targets[1].name)
	if !errors.Is(e, errNoSuchKey) {
		t.Fatal("actual retired root", e)
	}
	final, e := s.Verify(true)
	must(e)
	if !final.OK() {
		t.Fatal(final.Issues)
	}
	t.Logf("actual direct current top provenance prior=%d/%dB unrelated after=%d/%dB in %s related replacement=%d/%dB retired other=%d/%dB; exact full/deep", n0, bytes0, n1, bytes1, wall, n2, bytes2, n3, bytes3)
	t.Logf("actual unrelated authority gen=%d→%d prior native entries=%d bytes=%d tagged=%d after=%d/%d first rewarm misses=%d entries=%d following misses=%d; both exact program identities and full/deep verified", gen0, gen1, warm.Entries, warm.Bytes, tags, after.Entries, after.Bytes, first.Misses-after.Misses, first.Entries, last.Misses-first.Misses)
}
