package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogTreeMapAdaptive1604(t *testing.T) {

	owner, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	s, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL1600", SecretAccessKey: "OwnedTreeMapReferenceOnly"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	host := t.TempDir()
	const count = 16384
	for i := 0; i < count; i++ {
		at := (i * 617) % (len(owner) - 1000)
		b := owner[at : at+1000]
		if e = os.WriteFile(filepath.Join(host, fmt.Sprintf("f-%05d", i)), b, 0644); e != nil {
			t.Fatal(e)
		}
	}
	initial, e := syncTreeTo(treeSyncConfig{Peer: cfg, Tree: r.Tree, Dir: host, Workers: 2, Opt: FileTreeSyncOptions{NoXattrs: true}})
	if e != nil || initial.Status != "committed" {
		t.Fatal("native online initial", initial.Status, e)
	}
	originalCache := t.TempDir()
	p := &treePeer{cfg: cfg, workers: 2, cache: originalCache}
	rr, e := p.load(r.Tree, 0, true)
	if e != nil {
		t.Fatal(e)
	}
	oldGen := rr.root.Gen
	p.close()
	backup, e := os.ReadFile(treeMapFile(originalCache, r.Tree))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("tree1604 original native map bytes=%d gen=%d files=%d", len(backup), oldGen, count)
	for _, phase := range []string{"dense", "stale"} {
		if phase == "stale" {
			for i := 256; i < count; i++ {
				if e = os.Remove(filepath.Join(host, fmt.Sprintf("f-%05d", i))); e != nil {
					t.Fatal(e)
				}
			}
			res, e := syncTreeTo(treeSyncConfig{Peer: cfg, Tree: r.Tree, Dir: host, Workers: 2, Opt: FileTreeSyncOptions{NoXattrs: true}})
			if e != nil || res.Status != "committed" {
				t.Fatal("native online deletion", res.Status, e)
			}
		}
		direct, e := s.FileTreeOpenReader(r.Tree, 0)
		if e != nil {
			t.Fatal(e)
		}
		want, e := direct.Digest()
		if e != nil {
			t.Fatal(e)
		}
		commit := direct.root.commit
		direct.Close()
		for repeat := 0; repeat < 2; repeat++ {
			cache := t.TempDir()
			path := treeMapFile(cache, r.Tree)
			if e = os.WriteFile(path, backup, 0600); e != nil {
				t.Fatal(e)
			}
			peer := &treePeer{cfg: cfg, workers: 2, cache: cache}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			loaded, e := peer.load(r.Tree, 0, true)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if e != nil || loaded.root.commit != commit {
				t.Fatal("exact native root", e)
			}
			sum, e := loaded.Digest()
			if e != nil || sum != want {
				t.Fatal("exact complete visible tree", sum, want, e)
			}
			wire, index := peer.counts()
			lazy := preferTreeMapAt(int64(len(backup)), loaded.root.Counts)
			if lazy != (phase == "stale") {
				t.Fatal("native expected selection", phase, lazy)
			}
			t.Logf("tree1604 phase=%s lazy=%v map_bytes=%d network_map=%d wire=%d alloc=%d ns=%d visible=%x", phase, lazy, len(backup), index, wire, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), sum)
			peer.close()
			os.RemoveAll(cache)
		}
	}
	// Actual malformed cache: length overrun and corrupted content must never bypass peer digest validation.
	broken := bytes.Clone(backup)
	if len(broken) < 80 {
		t.Fatal("cache geometry")
	}
	binary.LittleEndian.PutUint32(broken[40:], ^uint32(0))
	cache := t.TempDir()
	os.WriteFile(treeMapFile(cache, r.Tree), broken, 0600)
	peer := &treePeer{cfg: cfg, workers: 2, cache: cache}
	rr, e = peer.load(r.Tree, 0, true)
	if e != nil {
		t.Fatal("bad local cache fallback", e)
	}
	want, e := s.FileTreeOpenReader(r.Tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	aDigest, e := rr.Digest()
	if e != nil {
		t.Fatal(e)
	}
	bDigest, e := want.Digest()
	if e != nil || aDigest != bDigest {
		t.Fatal("fallback exact", e)
	}
	want.Close()
	peer.close()
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	t.Log("tree1604 native online dense/stale and malformed local map exact")
}

func TestBacklogTreeMapPolicy1604(t *testing.T) {
	const size int64 = 16 << 20
	for _, v := range []struct {
		n   int64
		c   FileTreeCounts
		yes bool
	}{{size, FileTreeCounts{Files: 16384, Bytes: 16384000}, false}, {size, FileTreeCounts{Files: 256, Bytes: 256000}, true}, {1 << 20, FileTreeCounts{}, false}, {size, FileTreeCounts{Files: 1 << 62}, false}, {size, FileTreeCounts{Bytes: -1}, false}, {size, FileTreeCounts{Dirs: -1}, false}} {
		if preferTreeMapAt(v.n, v.c) != v.yes {
			t.Fatal("cache policy", v)
		}
	}
}
