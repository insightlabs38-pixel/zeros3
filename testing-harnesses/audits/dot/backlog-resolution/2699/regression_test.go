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
	"runtime"
	"testing"
	"time"
)

func TestBacklogSignedWindowFD2698(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780"
	storeRoot := t.TempDir()
	s, e := OpenStore(storeRoot)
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
	must(s.Close())
	opt := compactOptions{Tier: tierCold, TargetBytes: 1 << 20, MinBytes: 0, Compress: true, Layout: layoutLocality, PackSmall: true, BlockLog: 16}
	comp, e := compactStore(storeRoot, opt)
	must(e)
	_ = comp
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_XD_PROG_CACHE_MIB", "0")
	s, e = OpenStore(storeRoot)
	must(e)
	defer s.Close()
	s.SetWindowCache(0)
	s.SetAuthorityCache(0)
	old := authPackWindows
	authPackWindows = true
	defer func() { authPackWindows = old }()
	tr := &packTrace{}
	s.packTrace = tr
	cred := Credentials{AccessKeyID: "LOCAL2698", SecretAccessKey: "OwnedNativePackedWindowFixture"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	for rep := 0; rep < 5; rep++ {
		s.purgeReadCaches()
		runtime.GC()
		beforeOpen := s.fds.opens.Load()
		wb, rb := tr.WinBytes.Load(), tr.WinReads.Load()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		at := time.Now()
		for _, x := range targets {
			path := syncObjectPath("fixture", x.name)
			for i := 0; i < 64; i++ {
				off := (i*65537 + 12345) % (len(x.data) - 4096)
				r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
				must(e)
				if r.StatusCode != 206 || !bytes.Equal(b, x.data[off:off+4096]) {
					t.Fatal("exact native signed sparse", x.name, i)
				}
			}
		}
		wall := time.Since(at)
		runtime.ReadMemStats(&m1)
		t.Logf("rep=%d actual signed ranges=128 raw-window reads=%d bytes=%d fd-cache opens=%d wall=%s alloc=%d", rep, tr.WinReads.Load()-rb, tr.WinBytes.Load()-wb, s.fds.opens.Load()-beforeOpen, wall, m1.TotalAlloc-m0.TotalAlloc)
	}
	for _, x := range targets {
		r, b, e := cfg.signAndDo(t.Context(), http.MethodGet, syncObjectPath("fixture", x.name), nil, nil)
		must(e)
		if r.StatusCode != 200 || !bytes.Equal(b, x.data) {
			t.Fatal("exact native signed whole", x.name)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
