package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// df55DamageRemote flips one byte in the middle of every object the remote endpoint holds.
func df55DamageRemote(t *testing.T, r *df22Remote) int {
	t.Helper()
	page, err := r.store.ListObjectsV2(r.bucket, "", "", "", 1000)
	mustOK(t, err)
	n := 0
	for _, o := range page.contents {
		_, data, err := r.store.GetObject(r.bucket, o.key)
		mustOK(t, err)
		if len(data) < 64 {
			continue
		}
		data[len(data)/2] ^= 0x5a
		_, err = r.store.PutObject(r.bucket, o.key, data, "", nil)
		mustOK(t, err)
		n++
	}
	return n
}

// TestDF55DeepVerifyIndependentOfRemoteCache: verify -deep must prove the remote objects themselves. With
// the remote disk cache warm and every remote object damaged afterwards, a deep verify that read only
// cached pages would report a healthy store.
func TestDF55DeepVerifyIndependentOfRemoteCache(t *testing.T) {
	dir, bodies, r := df23DiskStore(t, 64<<20)
	s, rs := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	s.Close()
	if n := df55DamageRemote(t, r); n == 0 {
		t.Fatal("no remote objects")
	}
	s, rs = df23Restart(t, dir)
	defer s.Close()
	res, err := s.Verify(true)
	st := rs.snapshot()
	t.Logf("verify -deep: ok=%v corrupt=%d chunks=%d; remote GETs %d, disk hits %d", err == nil && res.OK(), res.Corrupt, res.ChunksChecked, st.Gets, st.DiskHits)
	if err == nil && res.OK() {
		t.Fatalf("verify -deep reported a healthy store although every remote object is damaged (served from the cache: %+v)", st)
	}
}

// df55DamagePayloads flips one byte inside the payload of the largest record of every offloaded pack
// (not a header, index or footer byte) and returns how many records it damaged.
func df55DamagePayloads(t *testing.T, s *Store, r *df22Remote) int {
	t.Helper()
	page, err := r.store.ListObjectsV2(r.bucket, "", "", "", 1000)
	mustOK(t, err)
	n := 0
	for _, p := range s.packSnap().packs {
		b := remoteBodyAt(p.path)
		if b == nil {
			continue
		}
		_, entries, err := loadPackFile(p.path)
		mustOK(t, err)
		best := -1
		for i, e := range entries {
			if e.codec == packCodecPresetDict || e.codec == packCodecDict || e.codec == packCodecNativeDict {
				continue
			}
			if best < 0 || e.stored > entries[best].stored {
				best = i
			}
		}
		if best < 0 {
			continue
		}
		for _, o := range page.contents {
			if !strings.HasSuffix(o.key, b.side.Key) {
				continue
			}
			_, data, err := r.store.GetObject(r.bucket, o.key)
			mustOK(t, err)
			data[b.side.Offset+int64(entries[best].off)+int64(entries[best].stored)/2] ^= 0x5a
			_, err = r.store.PutObject(r.bucket, o.key, data, "", nil)
			mustOK(t, err)
			n++
		}
	}
	return n
}

// TestDF55DeepVerifyPayloadIndependentOfRemoteCache: as above, but only record payload bytes are damaged,
// so the header pass cannot see it: every damaged record must still be reported by the chunk pass.
func TestDF55DeepVerifyPayloadIndependentOfRemoteCache(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF55: damages the payload of a CDC pack record, which retire-all leaves unreferenced
	dir, bodies, r := df23DiskStore(t, 64<<20)
	s, rs := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	damaged := df55DamagePayloads(t, s, r)
	s.Close()
	if damaged == 0 {
		t.Fatal("no remote records damaged")
	}
	s, rs = df23Restart(t, dir)
	defer s.Close()
	res, err := s.Verify(true)
	st := rs.snapshot()
	t.Logf("damaged %d records; verify -deep: ok=%v corrupt=%d chunks=%d; remote GETs %d, disk hits %d", damaged, err == nil && res.OK(), res.Corrupt, res.ChunksChecked, st.Gets, st.DiskHits)
	if chunks := df55CorruptChunks(res); err != nil || chunks < damaged {
		t.Fatalf("verify -deep reported %d corrupt chunks for %d damaged remote records (%v)", chunks, damaged, err)
	}
}

// df55CorruptChunks counts the corrupt-chunk issues (not pack issues) a verify reported.
func df55CorruptChunks(res VerifyResult) int {
	n := 0
	for _, is := range res.Issues {
		if is.Kind == "corrupt" && strings.HasPrefix(is.Subject, "chunk ") {
			n++
		}
	}
	return n
}

// TestDF55DeepVerifyPayloadColdControl: the same damage with the disk cache emptied before verify; every
// damaged record is reported (the control for the cache-independence test).
func TestDF55DeepVerifyPayloadColdControl(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF55: damages the payload of a CDC pack record, which retire-all leaves unreferenced
	dir, bodies, r := df23DiskStore(t, 64<<20)
	s, _ := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	damaged := df55DamagePayloads(t, s, r)
	s.Close()
	mustOK(t, os.RemoveAll(filepath.Join(dir, remoteDiskCacheDir)))
	s, _ = df23Restart(t, dir)
	defer s.Close()
	res, err := s.Verify(true)
	if chunks := df55CorruptChunks(res); err != nil || chunks < damaged {
		t.Fatalf("cold verify -deep reported %d corrupt chunks for %d damaged remote records (%v)", chunks, damaged, err)
	}
}

// TestDF55DeepVerifySeedsDiskCache: when the offloaded packs exceed the memory page cache, the streamed
// proof still leaves the whole-object pass nothing to fetch: seeded pages also go to the disk cache.
func TestDF55DeepVerifySeedsDiskCache(t *testing.T) {
	dir, _, _ := df23DiskStore(t, 64<<20)
	old := remoteCacheBytes
	remoteCacheBytes = 64 << 10 // far below the offloaded bytes
	t.Cleanup(func() { remoteCacheBytes = old })
	s, rs := df23Restart(t, dir)
	defer s.Close()
	packs, bytes := 0, int64(0)
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			packs++
			bytes += p.size
		}
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %+v %v", res, err)
	}
	st := rs.snapshot()
	t.Logf("%d packs, %d bytes: %d GETs (%d bytes), %d disk hits", packs, bytes, st.Gets, st.GetBytes, st.DiskHits)
	// Each pack is fetched once (its windows plus its dictionary records); without the disk seed the
	// whole-object pass fetched the evicted pages a second time.
	if st.GetBytes > bytes*11/10 || st.Gets > int64(4*packs) || st.DiskHits == 0 {
		t.Fatalf("%d GETs, %d bytes for %d packs of %d bytes (disk hits %d)", st.Gets, st.GetBytes, packs, bytes, st.DiskHits)
	}
}

// TestDF55DeepVerifyWarmMemoryCache: in one process whose memory page cache already holds good pages of
// a pack whose remote object was damaged since, the failing stream drops those pages, so the damaged
// chunks are reported instead of being proven against the stale cached copies.
func TestDF55DeepVerifyWarmMemoryCache(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF55: damages the payload of a CDC pack record, which retire-all leaves unreferenced
	dir, bodies, r := df23DiskStore(t, 64<<20)
	s, _ := df23Restart(t, dir)
	defer s.Close()
	df22ReadAll(t, s, bodies) // memory and disk caches warm with good pages
	damaged := df55DamagePayloads(t, s, r)
	res, err := s.Verify(true)
	if chunks := df55CorruptChunks(res); err != nil || chunks < damaged {
		t.Fatalf("verify -deep with a warm memory cache reported %d corrupt chunks for %d damaged remote records (%v)", chunks, damaged, err)
	}
}
