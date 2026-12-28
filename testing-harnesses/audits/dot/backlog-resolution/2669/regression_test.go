package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProgramBudget2669(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	base, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	base = base[:4<<20]
	gitroot := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3790/tmp"
	g, e := os.ReadFile(filepath.Join(gitroot, "full.pack"))
	must(e)
	if len(g) < 2<<20 {
		t.Fatal("actual Git pack too short")
	}
	bs := sha256.Sum256(base)
	_, e = s.PutObject("fixture", "base", base, "", nil)
	must(e)
	_, bm, e := s.HeadObject("fixture", "base")
	must(e)
	must(s.authEnsurePin(&authObj{sha: bs, man: bm, bucket: "fixture", key: "base"}))
	index, e := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	must(e)
	bodies := map[string][]byte{}
	var latest []byte
	var totalProg int64
	frameCount := 0
	for v := 0; v < 12; v++ {
		p := bytes.Clone(base)
		for j := 0; j < 12; j++ {
			pos := j*327680 + 65536
			off := (v*90173 + j*131071) % (len(g) - (128 << 10))
			copy(p[pos:pos+(128<<10)], g[off:off+(128<<10)])
		}
		ts := sha256.Sum256(p)
		ops := xdFromDw(index.Match(p))
		blob, refs, e := xdEncodeOpsPol([]xdSrc{{sha: bs, data: base}}, ops, p, ts, xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true})
		must(e)
		if len(refs) == 0 {
			t.Fatal("actual related target not delta")
		}
		h, more, e := xdParseHeader(blob)
		must(e)
		if more {
			t.Fatal("incomplete envelope")
		}
		for i, f := range h.frames {
			compiled, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
			must(e)
			if compiled != nil {
				totalProg += compiled.size()
				frameCount++
			}
		}
		en, e := s.PutObject("fixture", "history", p, "", nil)
		must(e)
		pieces, e := s.authWritePieces(t.Context(), blob)
		must(e)
		rec := &authRecord{SHA: ts, Size: int64(len(p)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
		_, _, e = s.authProve(rec, 4)
		must(e)
		must(s.authPublish(rec))
		bodies[en.manifestUUID] = p
		latest = p
	}
	t.Logf("actual native compiled frames=%d aggregate charged full program bytes=%d", frameCount, totalProg)
	must(s.Close())
	for _, budget := range []int{8, 16, 64} {
		t.Run(fmt.Sprint(budget), func(t *testing.T) {
			t.Setenv("ZEROS3_XD_PROG_CACHE_MIB", fmt.Sprint(budget))
			ss, e := OpenStore(root)
			must(e)
			defer ss.Close()
			ss.SetWindowCache(0)
			vers, _, e := ss.ListVersions("fixture", "history")
			must(e)
			if len(vers) != 11 {
				t.Fatal(len(vers))
			}
			type req struct {
				path   string
				data   []byte
				offset int
			}
			var requests []req
			for i := 0; i <= len(vers); i++ {
				path := syncObjectPath("fixture", "history")
				data := latest
				if i < len(vers) {
					path += "?versionId=" + url.QueryEscape(vers[i].versionID)
					data = bodies[vers[i].manifestUUID]
				}
				for j := 0; j < 32; j++ {
					requests = append(requests, req{path, data, j*128*1024 + 65536})
				}
			}
			rng := rand.New(rand.NewSource(2669))
			rng.Shuffle(len(requests), func(i, j int) { requests[i], requests[j] = requests[j], requests[i] })
			var whole []req
			for i := 0; i <= len(vers); i++ {
				path := syncObjectPath("fixture", "history")
				data := latest
				if i < len(vers) {
					path += "?versionId=" + url.QueryEscape(vers[i].versionID)
					data = bodies[vers[i].manifestUUID]
				}
				whole = append(whole, req{path, data, 0})
			}
			cred := Credentials{AccessKeyID: "LOCAL2669", SecretAccessKey: "OwnedProgramBudgetFixture"}
			srv := httptest.NewServer(NewServer(ss, cred, "us-east-1"))
			defer srv.Close()
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
			runtime.GC()
			var before runtime.MemStats
			runtime.ReadMemStats(&before)
			for rep := 0; rep < 3; rep++ {
				at := time.Now()
				start := ss.xdprogs.stats()
				for _, r := range whole {
					resp, got, e := cfg.signAndDo(t.Context(), http.MethodGet, r.path, nil, nil)
					must(e)
					if resp.StatusCode != 200 || !bytes.Equal(got, r.data) {
						t.Fatal("exact actual signed whole history", resp.StatusCode)
					}
				}
				after := ss.xdprogs.stats()
				t.Logf("budget=%d whole rep=%d reads=%d bytes=%d elapsed=%s hits=%d first=%d misses=%d evictions=%d retained=%d/%d entries=%d", budget, rep, len(whole), len(whole)*(4<<20), time.Since(at), after.Hits-start.Hits, after.First-start.First, after.Misses-start.Misses, after.Evictions-start.Evictions, after.Bytes, after.Budget, after.Entries)
			}
			for rep := 0; rep < 2; rep++ {
				at := time.Now()
				start := ss.xdprogs.stats()
				for _, r := range requests[:128] {
					resp, got, e := cfg.signAndDo(t.Context(), http.MethodGet, r.path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", r.offset, r.offset+4095)})
					must(e)
					if resp.StatusCode != 206 || !bytes.Equal(got, r.data[r.offset:r.offset+4096]) {
						t.Fatal("exact hot signed subset")
					}
				}
				after := ss.xdprogs.stats()
				t.Logf("budget=%d hot rep=%d reads=128 elapsed=%s hits=%d misses=%d evictions=%d retained=%d/%d", budget, rep, time.Since(at), after.Hits-start.Hits, after.Misses-start.Misses, after.Evictions-start.Evictions, after.Bytes, after.Budget)
			}
			runtime.GC()
			var after runtime.MemStats
			runtime.ReadMemStats(&after)
			t.Logf("budget=%d controlled live heap before/after=%d/%d", budget, before.HeapAlloc, after.HeapAlloc)
			v, e := ss.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
