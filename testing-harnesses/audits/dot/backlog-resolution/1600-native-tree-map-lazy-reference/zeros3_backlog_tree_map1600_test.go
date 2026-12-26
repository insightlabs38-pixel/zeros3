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

var treeMapUseLazy1600 bool
var treeMapRead1600 int64
var treeMapNodes1600 int64

type treeMapOffset1600 struct {
	off int64
	n   uint32
}
type treeMapLazy1600 struct {
	f    *os.File
	rows map[[32]byte]treeMapOffset1600
}

func openTreeMapLazy1600(path string) *treeMapLazy1600 {
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	st, e := f.Stat()
	if e != nil {
		f.Close()
		return nil
	}
	var magic [8]byte
	n, e := f.ReadAt(magic[:], 0)
	treeMapRead1600 += int64(n)
	if e != nil || string(magic[:]) != treeMapMagic {
		f.Close()
		return nil
	}
	out := &treeMapLazy1600{f: f, rows: map[[32]byte]treeMapOffset1600{}}
	var h [36]byte
	for at := int64(len(magic)); at <= st.Size()-36; {
		n, e := f.ReadAt(h[:], at)
		treeMapRead1600 += int64(n)
		if e != nil {
			break
		}
		at += 36
		size := binary.LittleEndian.Uint32(h[32:])
		if int64(size) > st.Size()-at {
			break
		}
		out.rows[[32]byte(h[:32])] = treeMapOffset1600{at, size}
		at += int64(size)
	}
	treeMapNodes1600 = int64(len(out.rows))
	return out
}
func (z *treeMapLazy1600) close() {
	if z != nil {
		z.f.Close()
	}
}
func (z *treeMapLazy1600) get(sum [32]byte, n int) []byte {
	if z == nil {
		return nil
	}
	v, ok := z.rows[sum]
	if !ok || n < 0 || uint64(n) != uint64(v.n) {
		return nil
	}
	b := make([]byte, n)
	k, e := z.f.ReadAt(b, v.off)
	treeMapRead1600 += int64(k)
	if e != nil || k != n {
		return nil
	}
	return b
}
func TestBacklogTreeMapLazy1600(t *testing.T) {
	defer func() { treeMapUseLazy1600 = false }()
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
	t.Logf("tree1600 original native map bytes=%d gen=%d files=%d", len(backup), oldGen, count)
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
		for _, lazy := range []bool{false, true, true, false} {
			cache := t.TempDir()
			path := treeMapFile(cache, r.Tree)
			if e = os.WriteFile(path, backup, 0600); e != nil {
				t.Fatal(e)
			}
			treeMapUseLazy1600 = lazy
			treeMapRead1600, treeMapNodes1600 = 0, 0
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
			read := treeMapRead1600
			if !lazy {
				read = int64(len(backup))
			}
			t.Logf("tree1600 phase=%s lazy=%v map_bytes=%d local_read=%d offset_nodes=%d network_map=%d wire=%d alloc=%d ns=%d visible=%x", phase, lazy, len(backup), read, treeMapNodes1600, index, wire, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds(), sum)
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
	treeMapUseLazy1600 = true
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
	t.Log("tree1600 native online dense/stale and malformed local map exact")
}
