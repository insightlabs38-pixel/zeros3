package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogExeProfileConditional2414(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780/"
	type family struct {
		name   string
		paths  [2]string
		hashes [2]string
		raw    [2][]byte
	}
	families := []family{
		{name: "gofmt-linked", paths: [2]string{root + "zs-dot.xdz0Ui/toolchain/go/bin/gofmt", root + "zs-go128rc1/go/bin/gofmt"}, hashes: [2]string{"fe5c6dadec9921086c88f00a9b27dfd130b45c4bd331d7aed45ac20f41b77b8b", "558e9d6b746e65360c7e721c9255926fcd85577a702db5125d99230da4deddcb"}},
		{name: "link-linked", paths: [2]string{root + "zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/link", root + "zs-go128rc1/go/pkg/tool/linux_amd64/link"}, hashes: [2]string{"8a4b726d6e4a303289febe748c9296d02fae59bf9c4b06d0cc30d61edcf9788c", "549d45bd3288290457d293820256788db1573599a1cc79d8a54c4a6a7a21aa4f"}},
		{name: "gofmt-postlink-stripped", paths: [2]string{root + "zs-exe2396/gofmt127-stripped", root + "zs-exe2396/gofmt128rc1-stripped"}, hashes: [2]string{"0677bf94163df501777a3660b43f5fb87e36aea3042633024d233aeab7c57801", "3e2219dd6a31b5fa6b0a92db5689bfabf66d9a508a5d3d2dccbe8b842ab323ec"}},
	}
	baseDir := t.TempDir()
	s, e := OpenStore(baseDir)
	must(e)
	must(s.CreateBucket("exe"))
	must(s.KeepVersions("exe"))
	for i := range families {
		f := &families[i]
		for j := range 2 {
			p, e := os.ReadFile(f.paths[j])
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(p)) != f.hashes[j] {
				t.Fatal("producer fixture")
			}
			f.raw[j] = p
			_, e = s.PutObject("exe", f.name, p, "application/octet-stream", nil)
			must(e)
		}
	}
	s.sealSegments()
	must(s.Close())
	for _, profile := range []string{"mixed", "hot"} {
		for arm := 0; arm < 2; arm++ {
			dir := filepath.Join(t.TempDir(), "store")
			must(os.CopyFS(dir, os.DirFS(baseDir)))
			s, e = OpenStore(dir)
			must(e)
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "exe", AllowDelta: true, AllowRep: true, Apply: true, MinObject: 32768, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, Order: "oldest"}, Profile: profile, Discovery: "region", Algorithm: "global", MaxEvals: 4096, Canonical: true, Executables: arm == 1, noPlanCache: true}.norm()
			rep, e := s.AuthorityOptimize(t.Context(), p)
			must(e)
			if rep.Failed != 0 {
				t.Fatal("native apply failed", rep.Failed)
			}
			t.Logf("profile=%s arm=%d canonical=%+v current=%d planned=%d meta=%d objective=%f applied=%d written=%d options=%d changes=%+v", profile, arm, rep.Canon, rep.Current.Bytes, rep.Planned.Bytes, rep.Planned.MetaBytes, rep.Planned.Objective, rep.Applied, rep.Written, rep.Options, rep.Changes)
			for _, f := range families {
				for j := range 2 {
					r, e := s.authLoad(sha256.Sum256(f.raw[j]))
					must(e)
					if r == nil {
						t.Logf("profile=%s arm=%d family=%s version=%d form=ordinary", profile, arm, f.name, j)
					} else {
						t.Logf("profile=%s arm=%d family=%s version=%d form=%d depth=%d root=%t", profile, arm, f.name, j, r.Form, r.Depth, r.Root != nil)
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			s.sealSegments()
			must(s.Close())
			_, e = gcCollect(dir, true)
			must(e)
			re, e := repackStore(dir, repackOptions{TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true, KeepUnchanged: false, Layout: layoutLocality})
			must(e)
			if !re.LiveSetOK {
				t.Fatal(re.Issues)
			}
			for repeat := range 3 {
				for j := range 2 {
					lane := []string{"sparse", "whole"}[(repeat+j)%2]
					s, e = OpenStore(dir)
					must(e)
					hold := s.maintRun.hold()
					heat := func() int64 {
						var n int64
						for _, p := range s.packSnap().packs {
							if p.heat != nil {
								n += p.heat.Load()
							}
						}
						return n
					}
					before := heat()
					start := time.Now()
					cred := Credentials{AccessKeyID: "LOCAL2396", SecretAccessKey: "ExeConditionalFixture"}
					srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
					cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
					var count int
					var returned int64
					for _, f := range families {
						vers, _, e := s.ListVersions("exe", f.name)
						must(e)
						if len(vers) != 1 {
							t.Fatal("exact version retained", len(vers))
						}
						for j := range 2 {
							path := syncObjectPath("exe", f.name)
							if j == 0 {
								path += "?versionId=" + url.QueryEscape(vers[0].versionID)
							}
							if lane == "whole" {
								resp, b, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
								must(e)
								if resp.StatusCode != 200 || !bytes.Equal(b, f.raw[j]) {
									t.Fatal("exact signed whole", profile, arm, f.name, j, resp.StatusCode)
								}
								returned += int64(len(b))
								count++
								continue
							}
							n := len(f.raw[j])
							for _, off := range []int{0, 512, 31 << 10, 58 << 10, n / 3, n / 2, n - 4096} {
								off = min(off, n-4096)
								resp, b, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
								must(e)
								if resp.StatusCode != 206 || !bytes.Equal(b, f.raw[j][off:off+4096]) {
									t.Fatal("exact signed range", profile, arm, f.name, j, off, resp.StatusCode)
								}
								returned += int64(len(b))
								count++
							}
						}
					}
					srv.Close()
					elapsed := time.Since(start)
					after := heat()
					t.Logf("profile=%s arm=%d lane=%s repeat=%d requests=%d returned=%d measured_pack_heat=%d allocated=%d wall=%s", profile, arm, lane, repeat, count, returned, after-before, s.allocatedBytes(), elapsed)
					v, e = s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
					hold()
					must(s.Close())
				}
			}
		}
	}
}
