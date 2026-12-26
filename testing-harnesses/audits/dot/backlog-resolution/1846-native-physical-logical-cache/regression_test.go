package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativePhysicalLogicalCache1846(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	const count = 128
	const step = 64 << 10
	chunks := make([][]byte, count)
	sha := make([][32]byte, count)
	for i := range count {
		chunks[i] = src[i*step : (i+1)*step]
		sha[i] = sha256.Sum256(chunks[i])
	}
	var paths [2]string
	var entries [2][]packEntry
	var raw [2][]byte
	var ids [2]remoteObjID
	cache := newChunkCache(64 << 20)
	for i, compressed := range []bool{false, true} {
		b, e := s.newPackBuilder(tierCold, newCompressor(compressed), count)
		ok(e)
		defer b.Abort()
		for j, p := range chunks {
			b.Add(sha[j], p)
		}
		for j, p := range chunks {
			v, e := b.readRecord(j)
			ok(e)
			if !bytes.Equal(v, p) {
				t.Fatal("logical native record", j)
			}
			if i == 0 {
				cache.offer(&sha[j], v, cache.epoch.Load())
				cache.offer(&sha[j], v, cache.epoch.Load())
			}
		}
		paths[i], entries[i], e = b.Finish()
		ok(e)
		defer os.Remove(paths[i])
		_, verified, e := verifyPackFile(paths[i])
		ok(e)
		if len(verified) != count {
			t.Fatal("pack records", len(verified))
		}
		for j, r := range verified {
			if r.sha != sha[j] || r.logical != step {
				t.Fatal("native pack order/digest", j)
			}
		}
		raw[i], e = os.ReadFile(paths[i])
		ok(e)
		ids[i] = remoteDiskID("local-owned-reference", "same-logical-object", fmt.Sprintf("%x", sha256.Sum256(raw[i])))
		t.Logf("compressed=%t physical_bytes=%d native_pack_sha=%x physical_sha=%x cache_id=%x", compressed, len(raw[i]), b.sum, sha256.Sum256(raw[i]), ids[i])
	}
	if ids[0] == ids[1] || bytes.Equal(raw[0], raw[1]) {
		t.Fatal("physical variants not distinct")
	}
	shifted := 0
	for i := range count {
		if entries[0][i].off != entries[1][i].off {
			shifted++
		}
	}
	hits := 0
	for j, e := range entries[1] {
		if v, found := cache.get(&e.sha); found {
			if !bytes.Equal(v, chunks[j]) {
				t.Fatal("logical cache bytes")
			}
			hits++
		}
	}
	if hits == 0 || shifted == 0 {
		t.Fatal("insufficient native identity evidence", hits, shifted)
	}
	stats := &remoteStats{}
	cacheDir := filepath.Join(t.TempDir(), "disk")
	d := openRemoteDiskCache(cacheDir, 8<<20, stats)
	if d == nil {
		t.Fatal("native disk cache unavailable")
	}
	n := min(64, int(min(len(raw[0]), len(raw[1]))/int(remotePageBytes)))
	if n < 1 {
		t.Fatal("short pack")
	}
	page := func(k, i int) []byte { return raw[k][int64(i)*remotePageBytes : int64(i+1)*remotePageBytes] }
	for i := range n {
		d.put(ids[0], int64(i), page(0, i), 1)
	}
	for i := range n {
		p, found := d.get(ids[0], int64(i), int(remotePageBytes), 1)
		if !found || !bytes.Equal(p, page(0, i)) {
			t.Fatal("native old physical page", i)
		}
		if _, found = d.get(ids[1], int64(i), int(remotePageBytes), 1); found {
			t.Fatal("different physical identity reused")
		}
	}
	for i := range n {
		d.put(ids[1], int64(i), page(1, i), 1)
	}
	d.close()
	d = openRemoteDiskCache(cacheDir, 8<<20, stats)
	if d == nil {
		t.Fatal("native reopen")
	}
	defer d.close()
	for j := range 2 {
		for i := range n {
			p, found := d.get(ids[j], int64(i), int(remotePageBytes), 1)
			if !found || !bytes.Equal(p, page(j, i)) {
				t.Fatal("native reopened page", j, i)
			}
		}
	}
	t.Logf("logical same verified chunks=%d native logical cache hits=%d shifted physical offsets=%d old raw pages=%d new raw misses=%d reopened exact pages=%d", count, hits, shifted, n, n, 2*n)
}
