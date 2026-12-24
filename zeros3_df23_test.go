package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF23 phase A: authenticated partial reads of remote pack bodies.

// df23Offload offloads every cold pack of dir through proxy (or the endpoint
// itself) and returns the open store.
func df23Offload(t *testing.T, dir string, r *df22Remote, endpoint string) *Store {
	t.Helper()
	if endpoint == "" {
		endpoint = r.url
	}
	if err := RemoteInit(dir, remoteConfig{Endpoint: endpoint, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err)
	}
	return s
}

// df23Ranges reads n random ranges of size each from every body and checks them;
// it returns the remote GET bytes the reads cost.
func df23Ranges(t *testing.T, s *Store, bodies map[string][]byte, n int, size int64) int64 {
	t.Helper()
	rs, err := remoteStoreFor(s.root)
	if err != nil {
		t.Fatal(err)
	}
	before := rs.snapshot()
	rng := rand.New(rand.NewPCG(23, uint64(size)))
	for _, key := range slices.Sorted(func(y func(string) bool) {
		for k := range bodies {
			if !y(k) {
				return
			}
		}
	}) {
		want := bodies[key]
		for range n {
			off := rng.Int64N(int64(len(want)) - size)
			_, _, got, err := s.GetObjectRange("b", key, byteRange{off, off + size - 1})
			if err != nil || !bytes.Equal(got, want[off:off+size]) {
				t.Fatalf("%s: range %d+%d inexact (%v)", key, off, size, err)
			}
		}
	}
	return remoteStatsDelta(rs.snapshot(), before).GetBytes
}

// TestDF23RemoteSpanRaw: raw records of an offloaded pack serve 4 KiB ranges
// from the covered 16 KiB blocks, verified against the stub's read index,
// instead of fetching whole chunks; a stub without one reads whole records.
func TestDF23RemoteSpanRaw(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 6, 1_200_000)
	s := df23Offload(t, dir, r, "")
	defer s.Close()
	var indexed int
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			indexed++
			if b.readIndex(p.path) == nil {
				t.Fatalf("pack %s: read index does not load", p.id)
			}
		}
	}
	if indexed == 0 {
		t.Fatal("no offloaded pack has a read index")
	}
	const reads = 4
	got := df23Ranges(t, s, bodies, reads, 4096)
	perRead := got / int64(reads*len(bodies))
	if perRead > 2*remotePageBytes {
		t.Fatalf("4 KiB ranges fetched %d bytes each, want at most two pages", perRead)
	}
	df22ReadAll(t, s, bodies)
	s.Close()

	// The DF22 behavior, for comparison: drop the read indexes from the sidecars.
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			b.side.ReadIndexBytes, b.side.ReadIndexSHA256 = 0, ""
		}
	}
	remoteStores.Delete(dir) // fresh, cold page cache
	s2, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	for _, p := range s2.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			b.side.ReadIndexBytes = 0
		}
	}
	whole := df23Ranges(t, s2, bodies, reads, 4096) / int64(reads*len(bodies))
	t.Logf("4 KiB range: %d remote bytes per read with the read index, %d without", perRead, whole)
	if whole < 2*perRead {
		t.Fatalf("read index saved too little: %d vs %d bytes", perRead, whole)
	}
}

// TestDF23RemoteSpanFaults: a corrupt remote block never reaches the caller;
// the page is dropped and the whole-record path refetches it. A damaged local
// read index is refused by its digest and reads fall back to whole records.
func TestDF23RemoteSpanFaults(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF39: injects damage into a CDC chunk, pack record or cached page that the authority-served content no longer reads
	r := newDF22Remote(t)
	fault := &df22Fault{upstream: r.url}
	proxy := httptest.NewServer(fault)
	t.Cleanup(proxy.Close)
	dir, bodies := df22Store(t, 4, 1_200_000)
	s := df23Offload(t, dir, r, proxy.URL)
	defer s.Close()
	rs, _ := remoteStoreFor(dir)
	// One corrupt GET: the span fails its block digest, the whole read refetches.
	fault.set("corrupt", 1)
	df23Ranges(t, s, bodies, 3, 4096)
	if rs.snapshot().Invalidated == 0 {
		t.Fatal("corrupt block did not invalidate its cached pages")
	}
	// Every GET corrupt: reads fail, never return wrong bytes.
	fault.set("corrupt", 1<<30)
	remoteStores.Delete(dir)
	for key, want := range bodies {
		_, _, got, err := s.GetObjectRange("b", key, byteRange{300_000, 300_000 + 4095})
		if err == nil && !bytes.Equal(got, want[300_000:300_000+4096]) {
			t.Fatalf("%s: corrupt remote bytes were returned", key)
		}
		if err == nil {
			t.Fatalf("%s: read of corrupt remote bytes succeeded", key)
		}
	}
	fault.set("", 0)
	remoteStores.Delete(dir)

	// Damage the read index of every stub: the digest refuses it and ranges
	// are served whole, still exact.
	for _, p := range s.packSnap().packs {
		b := remoteBodyAt(p.path)
		if b == nil || b.side.ReadIndexBytes == 0 {
			continue
		}
		f, err := os.OpenFile(p.path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteAt([]byte{0xff}, packHeaderSize+b.side.ReadIndexBytes/2)
		f.Close()
	}
	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	df23Ranges(t, s, bodies, 3, 4096)
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 && b.readIndex(p.path) != nil {
			t.Fatal("a damaged read index was accepted")
		}
	}
}

// TestDF23RemoteSpanBlocked: restartable records of an offloaded pack read
// their table from the stub, never from the object.
func TestDF23RemoteSpanBlocked(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	old := smallObjectSegments
	smallObjectSegments = false // manifests stay files, so the packs are offloadable
	t.Cleanup(func() { smallObjectSegments = old })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	objs := map[string][]byte{"a": b5Text(31, 3<<20), "b": b5Text(32, 1<<20)}
	b5PutAll(t, s, objs)
	s.Close()
	b5Repack(t, dir, repackOptions{BlockLog: 14})
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	s = df23Offload(t, dir, r, "")
	defer s.Close()
	if blocked, _ := b5BlockedLocs(s); len(blocked) == 0 {
		t.Fatal("no blocked records")
	}
	got := df23Ranges(t, s, objs, 16, 4096) / int64(16*len(objs))
	t.Logf("blocked 4 KiB range: %d remote bytes per read", got)
	if got == 0 || got > 2*remotePageBytes {
		t.Fatalf("4 KiB ranges of blocked records fetched %d bytes each", got)
	}
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

func TestDF23ReadIndexParse(t *testing.T) {
	good := []byte(remoteReadIndexMagic)
	good = append(good, remoteReadIndexVersion, 14, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0)
	good = append(good, 60, 0, 0, 0, 0, 0, 0, 0, remoteReadRaw, 0, 0, 0, 32, 0, 0, 0)
	good = append(good, make([]byte, 32)...)
	if _, err := parseRemoteReadIndex(good); err != nil {
		t.Fatal(err)
	}
	for i := range good {
		for _, d := range []byte{1, 0x80} {
			b := slices.Clone(good)
			b[i] ^= d
			ri, err := parseRemoteReadIndex(b)
			if err == nil && (len(ri.entries) != 1 || len(ri.entries[0].data) != 32) {
				t.Fatalf("byte %d: accepted an inconsistent index", i)
			}
		}
	}
	for n := range good {
		if _, err := parseRemoteReadIndex(good[:n]); err == nil {
			t.Fatalf("truncation at %d accepted", n)
		}
	}
}

func FuzzDF23ReadIndex(f *testing.F) {
	good := []byte(remoteReadIndexMagic)
	good = append(good, remoteReadIndexVersion, 14, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0)
	good = append(good, 60, 0, 0, 0, 0, 0, 0, 0, remoteReadTable, 0, 0, 0, 4, 0, 0, 0, 1, 2, 3, 4)
	f.Add(good)
	f.Fuzz(func(t *testing.T, b []byte) {
		ri, err := parseRemoteReadIndex(b)
		if err != nil {
			return
		}
		total := remoteReadIndexHeader + len(ri.entries)*remoteReadIndexEntry
		for i, e := range ri.entries {
			total += len(e.data)
			if i > 0 && e.off <= ri.entries[i-1].off {
				t.Fatal("unsorted entries accepted")
			}
		}
		if total != len(b) {
			t.Fatal("entries do not tile")
		}
	})
}

// df23History builds a store whose objects each have one older version (history,
// which the default policy places cold) and returns the current bodies. Manifests
// stay files so cold packs hold chunks only.
func df23History(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	cur := map[string][]byte{}
	for i := range 3 {
		key := fmt.Sprintf("k%d", i)
		v1 := b5Text(uint64(80+i), 1500<<10)
		if _, err := s.PutObject("b", key, v1, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		v2 := b5Text(uint64(90+i), 1200<<10)
		if _, err := s.PutObject("b", key, v2, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		cur[key] = v2
	}
	s.Close()
	return dir, cur
}

// TestDF23RebalanceRecodeOffload: a rebalance moving history into cold recodes
// it as LZRC records and, with a remote configured, offloads the cold packs;
// without credentials it refuses before changing anything.
func TestDF23RebalanceRecodeOffload(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	r := newDF22Remote(t)
	dir, cur := df23History(t)
	if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	opt := rebalanceOptions{TargetBytes: defaultPackTargetBytes, Compress: true, Offload: true}

	// No credentials: refused, nothing moved.
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "")
	remoteStores.Delete(filepath.Clean(dir))
	opt.Apply = true
	if _, err := tierRebalance(dir, opt); err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("rebalance without credentials: %v", err)
	}
	if ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.pack")); len(ps) != 0 {
		t.Fatalf("refused rebalance left cold packs: %v", ps)
	}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF22REMOTEACCESS1")
	remoteStores.Delete(filepath.Clean(dir))

	opt.Apply = false
	dry, err := tierRebalance(dir, opt)
	if err != nil || dry.PacksRecode == 0 || dry.Offload == nil || !dry.Offload.DryRun {
		t.Fatalf("dry run: %v %+v", err, dry)
	}
	opt.Apply = true
	res, err := tierRebalance(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	if res.PacksRecode == 0 || res.Offload == nil || res.Offload.Packs == 0 || res.Offload.VerifyBytes != res.Offload.ObjectBytes {
		t.Fatalf("apply: %+v offload %+v", res, res.Offload)
	}
	t.Logf("recoded %d packs, wrote %d bytes for %d misplaced logical; offloaded %d packs in %d objects",
		res.PacksRecode, res.BytesWritten, res.MisplacedLogicalBytes, res.Offload.Packs, res.Offload.Objects)
	if res.BytesWritten*2 > res.MisplacedLogicalBytes {
		t.Fatalf("recode wrote %d bytes for %d logical", res.BytesWritten, res.MisplacedLogicalBytes)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if c := df23Codecs(s); c[packCodecNative] == 0 {
		t.Fatalf("no LZRC records after recode: %v", c)
	}
	if st := s.remoteStatus(); st.RemotePacks == 0 {
		t.Fatalf("nothing offloaded: %+v", st)
	}
	df22ReadAll(t, s, cur)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
	// History versions read back exactly through the remote LZRC bodies.
	n := 0
	for i := range 3 {
		key := fmt.Sprintf("k%d", i)
		vers, _, err := s.ListVersions("b", key)
		if err != nil || len(vers) != 1 {
			t.Fatalf("%s: %d versions, %v", key, len(vers), err)
		}
		sm, err := s.servedManifest(vers[0].manifestUUID, vers[0].manifestSHA256)
		if err != nil {
			t.Fatal(err)
		}
		rd := s.openServedReader(sm, byteRange{0, vers[0].size - 1})
		var got []byte
		for {
			d, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, d...)
		}
		rd.close()
		if !bytes.Equal(got, b5Text(uint64(80+i), 1500<<10)) {
			t.Fatalf("history %s differs", key)
		}
		n++
	}
	if n != 3 {
		t.Fatalf("read %d history versions", n)
	}
}

// TestDF23ColdManifestsSeparate: small objects keep their manifests inline in
// segment packs. Moved cold whole and then repacked there, manifest records get
// packs of their own, so the data packs remain offloadable. (A rebalance keeps
// manifests hot and never mixes them into cold packs.)
func TestDF23ColdManifestsSeparate(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		key := fmt.Sprintf("k%02d", i)
		for v := range 1 {
			if _, err := s.PutObject("b", key, b5Text(uint64(1000+10*i+v), 200<<10), "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	rp := b5Repack(t, dir, repackOptions{Tier: "cold", TargetBytes: 4 << 20})
	if rp.PacksWritten < 2 {
		t.Fatalf("repack wrote %d packs", rp.PacksWritten)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rr, err := s.computeReachabilityObserved(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	var cold, meta int
	for _, u := range s.packUsages(rr.live()) {
		if u.Tier != "cold" {
			continue
		}
		cold++
		if u.LiveManifestRecords > 0 {
			meta++
			if u.LiveManifestRecords != u.LiveRecords {
				t.Fatalf("cold pack %s mixes %d manifests with %d other live records", u.ID[:12], u.LiveManifestRecords, u.LiveRecords-u.LiveManifestRecords)
			}
		}
	}
	if cold < 2 || meta == 0 {
		t.Fatalf("%d cold packs, %d with manifests", cold, meta)
	}
}

// df23DiskStore offloads a fresh store with the disk cache bounded by limit.
func df23DiskStore(t *testing.T, limit int64) (string, map[string][]byte, *df22Remote) {
	t.Helper()
	r := newDF22Remote(t)
	remoteDiskCacheBytes = limit // newDF22Remote restores it
	dir, bodies := df22Store(t, 6, 1_200_000)
	s := df23Offload(t, dir, r, "")
	s.Close()
	return dir, bodies, r
}

func df23Restart(t *testing.T, dir string) (*Store, *remoteStore) {
	t.Helper()
	if v, ok := remoteStores.LoadAndDelete(filepath.Clean(dir)); ok {
		v.(*remoteStore).disk.close()
	}
	df23ResetCachesMem()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, rs
}

func df23ResetCachesMem() {
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
}

// TestDF23DiskCacheRestart: pages fetched once are served from the disk cache
// after a restart with no remote request, exactly.
func TestDF23DiskCacheRestart(t *testing.T) {
	dir, bodies, _ := df23DiskStore(t, 64<<20)
	s, rs := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	first := rs.snapshot()
	s.Close()
	if first.Gets == 0 || first.DiskWrites == 0 || first.DiskBytes == 0 {
		t.Fatalf("first pass: %+v", first)
	}
	// The warm pass reads demand-driven (DF91): sequential readahead sizes its
	// window from the measured link and from which reads hit, so a warm pass
	// can read ahead past every page the cold pass fetched and issue one
	// speculative GET (seen: 55 pages, PrefetchPages 248 against 188). The
	// cold pass keeps it, so its read-ahead pages must come back from disk too.
	old := remoteReadahead
	remoteReadahead = false
	t.Cleanup(func() { remoteReadahead = old })
	s, rs = df23Restart(t, dir)
	defer s.Close()
	df22ReadAll(t, s, bodies)
	second := rs.snapshot()
	if second.Gets != 0 || second.DiskHits == 0 {
		t.Fatalf("warm restart fetched remotely: %+v", second)
	}
	t.Logf("cold: %d GETs, %d bytes; warm restart: %d disk hits, 0 GETs", first.Gets, first.GetBytes, second.DiskHits)
}

// TestDF23DiskCacheCorruption: a damaged cached page fails its CRC and is
// fetched again; a page rewritten with a valid CRC but wrong bytes fails the
// record digest, is dropped from both caches and fetched again. Reads stay exact.
func TestDF23DiskCacheCorruption(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF39: injects damage into a CDC chunk, pack record or cached page that the authority-served content no longer reads
	dir, bodies, _ := df23DiskStore(t, 64<<20)
	s, _ := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	s.Close()
	var stats remoteStats
	c := openRemoteDiskCache(filepath.Join(dir, remoteDiskCacheDir), 64<<20, &stats)
	if c == nil || len(c.at) == 0 {
		t.Fatal("no cached pages")
	}
	n := 0
	for i := range c.ext {
		e := &c.ext[i]
		for p := range int64(remoteDiskExtent) {
			if n++; e.mask&(1<<p) == 0 || n%3 != 0 {
				continue
			}
			page, at := make([]byte, remotePageBytes), int64(i)*c.extentBytes()+p*remotePageBytes
			k, err := c.data.ReadAt(page, at)
			if err != nil && err != io.EOF {
				t.Fatal(err)
			}
			page[100] ^= 0x55
			if n%2 == 1 && k == len(page) { // forged: the CRC agrees with the wrong bytes
				e.crc[p] = remoteDiskCRC(e.obj, int64(e.ext)*remoteDiskExtent+p, page)
			}
			c.data.WriteAt(page, at)
		}
	}
	c.close() // writes the forged records
	s, rs := df23Restart(t, dir)
	defer s.Close()
	df22ReadAll(t, s, bodies)
	st := rs.snapshot()
	if st.DiskCorrupt == 0 || st.Invalidated == 0 || st.Gets == 0 {
		t.Fatalf("damaged cache pages were not detected and refetched: %+v", st)
	}
	t.Logf("%d CRC failures, %d pages dropped after a record check, %d GETs", st.DiskCorrupt, st.Invalidated, st.Gets)
}

// TestDF23DiskCacheEviction: a bound far below the data keeps the cache under
// it by evicting; reads stay exact.
func TestDF23DiskCacheEviction(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	dir, bodies, _ := df23DiskStore(t, 1<<20)
	s, rs := df23Restart(t, dir)
	defer s.Close()
	df22ReadAll(t, s, bodies)
	df22ReadAll(t, s, bodies)
	// What the reads cost decides whether a page displaces another (DF165), and on a loaded host none may: these are dear.
	for i := range int64(2 << 20 / remotePageBytes) {
		rs.disk.put(remoteObjID{23}, i, make([]byte, remotePageBytes), 1e9)
	}
	df22ReadAll(t, s, bodies)
	st := rs.snapshot()
	if st.DiskEvictions == 0 || st.DiskBytes > 1<<20+2*(remotePageBytes+8) {
		t.Fatalf("eviction: %+v", st)
	}
}

func TestDF23HelperProcess(t *testing.T) {
	dir := os.Getenv("ZS3_DF23_DIR")
	if dir == "" {
		return
	}
	point := os.Getenv("ZS3_DF23_POINT")
	testHook = func(p string) {
		if p == point {
			os.Exit(95)
		}
	}
	if _, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true}); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

// TestDF23RecodeCrashCuts: a process exit at each publication boundary of a
// rebalance that recodes history into cold LZRC packs leaves a store that
// reopens, deep-verifies and reads exactly; the next rebalance converges.
func TestDF23RecodeCrashCuts(t *testing.T) {
	g1CDCSpecific(t, "layout") // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	for _, point := range []string{hookRebalanceBeforeStage, hookPackValidated, hookPackAfterRename, hookPackAfterDirSync, hookBeforePackDelete, hookPackDeleted} {
		t.Run(point, func(t *testing.T) {
			dir, cur := df23History(t)
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF23HelperProcess$", "-test.timeout=300s")
			cmd.Env = append(os.Environ(), "ZS3_DF23_DIR="+dir, "ZS3_DF23_POINT="+point)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 95 {
				t.Fatalf("cut not reached: %v\n%s", err, out)
			}
			check := func(when string) {
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatalf("%s: %v", when, err)
				}
				defer s.Close()
				df22ReadAll(t, s, cur)
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("%s: verify -deep: %v %+v", when, err, vr.Issues)
				}
			}
			check("after the cut")
			res, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true})
			if err != nil {
				t.Fatal(err)
			}
			again, err := tierRebalance(dir, rebalanceOptions{TargetBytes: defaultPackTargetBytes, Compress: true})
			if err != nil || again.PacksRecode+again.PacksRewrite+again.PacksWholeMove != 0 {
				t.Fatalf("rebalance after the cut does not converge: %+v / %v (applied %+v)", again, err, res)
			}
			check("converged")
		})
	}
}

// TestDF23DiskCacheTorn: cache files cut mid-slot (a crash during a fill) read
// as misses for the cut pages and stay exact.
func TestDF23DiskCacheTorn(t *testing.T) {
	dir, bodies, _ := df23DiskStore(t, 64<<20)
	s, _ := df23Restart(t, dir)
	df22ReadAll(t, s, bodies)
	s.Close()
	for _, name := range []string{remoteDiskPages, remoteDiskIndex} {
		path := filepath.Join(dir, remoteDiskCacheDir, name)
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		os.Truncate(path, fi.Size()*2/3+1234)
	}
	os.WriteFile(filepath.Join(dir, remoteDiskCacheDir, "stray.tmp"), []byte("x"), 0o644)
	s, rs := df23Restart(t, dir)
	defer s.Close()
	df22ReadAll(t, s, bodies)
	// A GET is counted once its whole range has arrived, but its pages are
	// served as they arrive: let a read-ahead window still streaming (DF80)
	// finish before counting.
	for deadline := time.Now().Add(5 * time.Second); (len(rs.sem) > 0 || rs.ahead.Load() != 0) && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	st := rs.snapshot()
	if st.DiskHits == 0 || st.Gets == 0 {
		t.Fatalf("torn cache: %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, remoteDiskCacheDir, "stray.tmp")); !os.IsNotExist(err) {
		t.Fatal("a stray file survived the cache open")
	}
}
