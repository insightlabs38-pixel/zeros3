package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
)

// ---- DF120: lost and damaged manifest repair -----------------------------------------------------------

// df120Root is one live root of the fixture: a current object or a retained version, with its oracle digest.
type df120Root struct {
	key, version string // version "" = current
	uuid         string
	sha          [32]byte
	want         [32]byte
}

type df120Lab struct {
	dir   string // the victim (copied per case by clone)
	peer  syncClientConfig
	roots []df120Root
	creds Credentials
}

var df120Creds = Credentials{AccessKeyID: "AKIADF120MANIFESTPR1", SecretAccessKey: "DF120ManifestPeerSecretKeyForRepairTst1"}

// newDF120Lab builds a store of small objects (inline manifest records, several packs when seal is set), with
// retained history and a snapshot, copies it whole to a peer served over HTTP and records every live root.
func newDF120Lab(t *testing.T, n int, seal bool) *df120Lab {
	t.Helper()
	old := segTargetBytes
	segTargetBytes = 96 << 10 // several sealed packs from a small fixture
	defer func() { segTargetBytes = old }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("k%03d", i)
		if _, err := s.PutObject("b", key, genRandomBytes(int64(37000+i), 3000+i*911), "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		if i%5 == 4 { // a retained version
			if _, err := s.PutObject("b", key, genRandomBytes(int64(47000+i), 2000+i*37), "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
		}
		if i == n/2 {
			tierPublishSnapshot(t, s, "b")
		}
	}
	if seal {
		s.sealSegments()
	}
	l := &df120Lab{dir: dir, creds: df120Creds}
	l.roots = df120Roots(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	l.peer = df120Peer(t, dir, nil)
	return l
}

// df120Roots lists every current and retained root with the digest of the bytes it reads now.
func df120Roots(t *testing.T, s *Store) []df120Root {
	t.Helper()
	cur, err := s.snapshotNamespace()
	if err != nil {
		t.Fatal(err)
	}
	var roots []df120Root
	for _, o := range cur {
		roots = append(roots, df120Root{key: o.key, uuid: o.entry.manifestUUID, sha: o.entry.manifestSHA256})
		vs, _, err := s.ListVersions(o.bucket, o.key)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range vs {
			roots = append(roots, df120Root{key: o.key, version: v.versionID, uuid: v.manifestUUID, sha: v.manifestSHA256})
		}
	}
	for i := range roots {
		b, err := df120ReadRoot(s, roots[i])
		if err != nil {
			t.Fatal(err)
		}
		roots[i].want = sha256.Sum256(b)
	}
	return roots
}

func df120ReadRoot(s *Store, r df120Root) ([]byte, error) {
	man, err := s.readVerifiedManifest(r.uuid, r.sha)
	if err != nil {
		return nil, err
	}
	if man.TotalLength == 0 {
		return nil, nil
	}
	return s.readManifestRange(man, byteRange{start: 0, end: man.TotalLength - 1})
}

// df120Peer serves a whole copy of dir; wrap (optional) intercepts requests.
func df120Peer(t *testing.T, dir string, wrap func(http.Handler) http.Handler) syncClientConfig {
	t.Helper()
	peerDir := t.TempDir()
	if out, err := exec.Command("cp", "-a", dir+"/.", peerDir).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	peer, err := OpenStore(peerDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { peer.Close() })
	var h http.Handler = NewServer(peer, df120Creds, "us-east-1")
	if wrap != nil {
		h = wrap(h)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return mustPeerConfig(ts, df120Creds, "us-east-1")
}

// clone copies the victim so each case damages its own disposable store.
func (l *df120Lab) clone(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if out, err := exec.Command("cp", "-a", l.dir+"/.", d).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	return d
}

// unreadable counts the roots that do not read back their oracle bytes.
func (l *df120Lab) unreadable(s *Store) int {
	s.purgeReadCaches()
	bad := 0
	for _, r := range l.roots {
		b, err := df120ReadRoot(s, r)
		if err != nil || sha256.Sum256(b) != r.want {
			bad++
		}
	}
	return bad
}

// repairExact repairs dir from peer and requires the full contract: every manifest and chunk restored, the
// post-repair deep verify passes, every root reads its exact bytes, and a second repair finds nothing.
func (l *df120Lab) repairExact(t *testing.T, dir string, peer syncClientConfig) repairStats {
	t.Helper()
	s, err := OpenStoreShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	stats, err := s.repairFromPeer(repairConfig{Peer: peer})
	if err != nil {
		t.Fatal(err)
	}
	if stats.ManifestsRepaired != stats.BadManifests || len(stats.ManifestFailures) > 0 || stats.Unresolved != 0 || !stats.PostRepairOK {
		t.Fatalf("repair: manifests %d/%d failures %v unresolved %d post %v issues %v", stats.ManifestsRepaired, stats.BadManifests, stats.ManifestFailures, stats.Unresolved, stats.PostRepairOK, stats.PostRepairResult.Issues)
	}
	if bad := l.unreadable(s); bad != 0 {
		t.Fatalf("%d of %d roots unreadable after repair", bad, len(l.roots))
	}
	s.Close()
	s2, err := OpenStoreShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	again, err := s2.repairFromPeer(repairConfig{Peer: peer})
	if err != nil || again.BadManifests != 0 || again.BadChunks != 0 || !again.PostRepairOK {
		t.Fatalf("second repair: %+v %v", again, err)
	}
	return stats
}

func df120Packs(t *testing.T, dir string) []string {
	t.Helper()
	s, err := OpenStoreShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	files, err := listPackInventory(dir, s.formatSnapshot().StoreFormatVersion)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		rel, _ := filepath.Rel(dir, f.path)
		out = append(out, rel)
	}
	sort.Strings(out)
	return out
}

// TestDF120RepairEachLostPack: losing any one pack loses the inline manifest records it holds; repair must
// restore them by their recorded digests before it can name the chunks those roots need (F37 measured the
// incumbent failing every such case). Current, retained and snapshot roots all read back exactly.
func TestDF120RepairEachLostPack(t *testing.T) {
	l := newDF120Lab(t, 48, true)
	packs := df120Packs(t, l.dir)
	if len(packs) < 3 {
		t.Fatalf("fixture has %d packs", len(packs))
	}
	withManifests := 0
	for _, p := range packs {
		d := l.clone(t)
		if err := os.Remove(filepath.Join(d, p)); err != nil {
			t.Fatal(err)
		}
		stats := l.repairExact(t, d, l.peer)
		if stats.BadManifests > 0 {
			withManifests++
		}
	}
	if withManifests == 0 || l.repairExact(t, l.clone(t), l.peer).Scan != "deep" {
		t.Fatal("no pack held manifest records: the fixture does not exercise manifest repair")
	}
	// every pack at once
	d := l.clone(t)
	for _, p := range packs {
		os.Remove(filepath.Join(d, p))
	}
	if st := l.repairExact(t, d, l.peer); st.BadManifests == 0 {
		t.Fatal("losing every pack lost no manifest")
	}
}

// TestDF120RepairLostOpenSegment: manifests still in an unsealed segment are lost with it.
func TestDF120RepairLostOpenSegment(t *testing.T) {
	l := newDF120Lab(t, 24, false)
	d := l.clone(t)
	segs, _ := filepath.Glob(filepath.Join(d, "segments", "*"))
	removed := 0
	for _, p := range segs {
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && !strings.HasSuffix(p, ".lock") {
			os.Remove(p)
			removed++
		}
	}
	if removed == 0 {
		t.Skip("no open segment file in this layout")
	}
	if st := l.repairExact(t, d, l.peer); st.BadManifests == 0 {
		t.Fatal("no manifest was lost with the open segment")
	}
}

// TestDF120RepairCorruptManifestRecords: a damaged packed manifest record is replaced by a verified file;
// the damaged record is never trusted and the chunks stay as they were.
func TestDF120RepairCorruptManifestRecords(t *testing.T) {
	l := newDF120Lab(t, 24, true)
	d := l.clone(t)
	s, err := OpenStoreShared(d)
	if err != nil {
		t.Fatal(err)
	}
	damaged := 0
	for i, r := range l.roots {
		if i%3 != 0 {
			continue
		}
		if _, ok := s.packLookup(r.sha); ok {
			corruptPackedChunk(t, s, hex.EncodeToString(r.sha[:]))
			damaged++
		}
	}
	s.Close()
	if damaged == 0 {
		t.Fatal("no packed manifest record to damage")
	}
	st := l.repairExact(t, d, l.peer)
	if st.BadManifests == 0 || st.BadChunks != 0 {
		t.Fatalf("expected manifest-only damage: %+v", st)
	}
}

// TestDF120RepairLostManifestFiles: manifests that are files (loose layout, or too large for a record) are
// named by no digest on the peer; the repair request names the UUID so the peer can serve the file, still
// only when its bytes hash to the recorded digest.
func TestDF120RepairLostManifestFiles(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	l := newDF120Lab(t, 20, false)
	smallObjectSegments = old
	d := l.clone(t)
	n := 0
	for i, r := range l.roots {
		p := filepath.Join(d, "manifests", r.uuid+".json")
		switch i % 4 {
		case 0:
			if os.Remove(p) == nil {
				n++
			}
		case 1: // corrupt in place
			if b, err := os.ReadFile(p); err == nil {
				b[len(b)/2] ^= 1
				os.WriteFile(p, b, 0o644)
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no manifest files in the loose fixture")
	}
	if st := l.repairExact(t, d, l.peer); st.BadManifests != n {
		t.Fatalf("bad manifests %d, damaged %d", st.BadManifests, n)
	}
	// A peer that ignores the UUID (an older server) cannot serve a file manifest: honest failure.
	strip := df120Peer(t, l.dir, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("manifest") != "" { // an older server: the digest names no record
				writeSyncError(w, http.StatusNotFound, "NoSuchChunk", "not available")
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	d2 := l.clone(t)
	os.Remove(filepath.Join(d2, "manifests", l.roots[0].uuid+".json"))
	s, err := OpenStoreShared(d2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st, err := s.repairFromPeer(repairConfig{Peer: strip})
	if err != nil || st.ManifestsRepaired != 0 || len(st.ManifestFailures) != 1 || st.PostRepairOK {
		t.Fatalf("old peer: %+v %v", st, err)
	}
	if _, err := os.Stat(filepath.Join(d2, "manifests", l.roots[0].uuid+".json")); !os.IsNotExist(err) {
		t.Fatalf("a manifest was published without verified bytes: %v", err)
	}
}

// TestDF120RepairManifestPeerFaults: an empty peer and a peer answering wrong bytes leave the manifests
// reported, publish nothing, and the post-repair verify fails honestly; the store stays repairable.
func TestDF120RepairManifestPeerFaults(t *testing.T) {
	l := newDF120Lab(t, 16, true)
	packs := df120Packs(t, l.dir)
	lose := func() string {
		d := l.clone(t)
		for _, p := range packs {
			os.Remove(filepath.Join(d, p))
		}
		return d
	}
	_, srv, creds, region := newSyncTestServer(t)
	empty := httptest.NewServer(srv)
	defer empty.Close()
	liar := df120Peer(t, l.dir, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, zeros3SyncChunksPrefix) && r.Method == http.MethodGet {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, r)
				body := rec.Body.Bytes()
				if len(body) > 0 {
					body = append([]byte(nil), body...)
					body[0] ^= 0x20
				}
				w.WriteHeader(rec.Code)
				w.Write(body)
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	for _, tc := range []struct {
		name string
		peer syncClientConfig
	}{{"empty", mustPeerConfig(empty, creds, region)}, {"wrong-bytes", liar}} {
		d := lose()
		s, err := OpenStoreShared(d)
		if err != nil {
			t.Fatal(err)
		}
		st, err := s.repairFromPeer(repairConfig{Peer: tc.peer})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if st.BadManifests == 0 || st.ManifestsRepaired != 0 || len(st.ManifestFailures) != st.BadManifests || st.PostRepairOK {
			t.Fatalf("%s: %+v", tc.name, st)
		}
		if ents, _ := os.ReadDir(filepath.Join(d, "manifests")); len(ents) != 0 {
			t.Fatalf("%s: %d manifest files published from a faulty peer", tc.name, len(ents))
		}
		if bad := l.unreadable(s); bad == 0 {
			t.Fatalf("%s: damage vanished without repair", tc.name)
		}
		s.Close()
		l.repairExact(t, d, l.peer) // the honest failure left the store repairable
	}
}

// TestDF120RepairManifestInterrupted: a repair cut after the manifests were published (peer fails every
// chunk request, or the process stops after the manifest step) leaves a consistent store that a later repair
// completes; the restored manifests are not fetched again.
func TestDF120RepairManifestInterrupted(t *testing.T) {
	g1CDCSpecific(t, "layout") // the removed packs must hold CDC data chunks for the cut chunk step
	l := newDF120Lab(t, 24, true)
	packs := df120Packs(t, l.dir)
	var chunkGets atomic.Int64
	flaky := df120Peer(t, l.dir, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/_zeros3/") && r.URL.Query().Get("manifest") == "" && r.URL.Path != zeros3SyncInfoPath {
				chunkGets.Add(1)
				writeSyncError(w, http.StatusServiceUnavailable, "Unavailable", "cut")
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	d := l.clone(t)
	for _, p := range packs {
		os.Remove(filepath.Join(d, p))
	}
	s, err := OpenStoreShared(d)
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.repairFromPeer(repairConfig{Peer: flaky})
	if err != nil {
		t.Fatal(err)
	}
	if st.BadManifests == 0 || st.ManifestsRepaired != st.BadManifests || st.Unresolved == 0 || st.PostRepairOK || chunkGets.Load() == 0 {
		t.Fatalf("cut repair: %+v gets %d", st, chunkGets.Load())
	}
	s.Close()
	again := l.repairExact(t, d, l.peer)
	if again.BadManifests != 0 || again.BadChunks == 0 {
		t.Fatalf("resumed repair refetched manifests or found no chunks: %+v", again)
	}
	// process stop right after the manifest step: reopen and repair
	d2 := l.clone(t)
	for _, p := range packs {
		os.Remove(filepath.Join(d2, p))
	}
	s2, err := OpenStoreShared(d2)
	if err != nil {
		t.Fatal(err)
	}
	_, _, unread, err := s2.repairScan(false, false)
	if err != nil || len(unread) == 0 {
		t.Fatalf("scan: %v %d", err, len(unread))
	}
	if fixed, fails := s2.repairManifestsFromPeer(repairConfig{Peer: l.peer}, unread); fixed != len(unread) || len(fails) != 0 {
		t.Fatalf("manifest step: %d %v", fixed, fails)
	}
	s2.Close()
	l.repairExact(t, d2, l.peer)
}

// TestDF120LostManifestKeepsDeletionClosed: while a live manifest is unreadable its chunks are unknown, so
// maintenance must not delete anything; after repair the same chunks are still present.
func TestDF120LostManifestKeepsDeletionClosed(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false // manifests are files; chunks stay loose and survive the manifest loss
	l := newDF120Lab(t, 12, false)
	smallObjectSegments = old
	d := l.clone(t)
	os.Remove(filepath.Join(d, "manifests", l.roots[0].uuid+".json"))
	before := treeDigest(t, filepath.Join(d, "chunks"))
	if _, err := gcCollect(d, true); err == nil {
		t.Log("gc reported success with a lost manifest")
	}
	if after := treeDigest(t, filepath.Join(d, "chunks")); after != before {
		t.Fatal("gc deleted chunks while a live manifest was unreadable")
	}
	l.repairExact(t, d, l.peer)
}

// TestDF120RepairedStoreUnchangedFormat: manifest repair writes only the native manifest-file form older
// readers already fall back to; FORMAT.json is not touched.
func TestDF120RepairedStoreUnchangedFormat(t *testing.T) {
	l := newDF120Lab(t, 16, true)
	d := l.clone(t)
	before, _ := os.ReadFile(filepath.Join(d, "FORMAT.json"))
	for _, p := range df120Packs(t, d) {
		os.Remove(filepath.Join(d, p))
	}
	l.repairExact(t, d, l.peer)
	after, _ := os.ReadFile(filepath.Join(d, "FORMAT.json"))
	if !bytes.Equal(before, after) {
		t.Fatal("repair changed FORMAT.json")
	}
	if keep := os.Getenv("DF120_KEEP_REPAIRED"); keep != "" { // evidence: verified by an unpatched binary
		if out, err := exec.Command("cp", "-a", d+"/.", keep).CombinedOutput(); err != nil {
			t.Fatalf("cp: %v %s", err, out)
		}
	}
}

// TestDF120RepairManifestAuthorityClosure: on a store whose contents are served by authoritative bodies
// (deltas and pins over shared components), losing manifests and one component at once is repaired in
// dependency order: manifests by digest first, then the closure the restored roots name.
func TestDF120RepairManifestAuthorityClosure(t *testing.T) {
	l := authMigratedLab(t)
	l.reclaim()
	l.close()
	peer := df120Peer(t, l.dir, nil)
	l.open()
	damaged := 0
	var victim string
	for key := range l.want {
		_, m := repManifestOf(t, l.s, "b", key)
		cur, err := l.s.snapshotNamespace()
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range cur {
			if o.key != key || o.entry.manifestUUID != m.ManifestUUID {
				continue
			}
			sha := o.entry.manifestSHA256
			if _, ok := l.s.packLookup(sha); ok {
				corruptPackedChunk(t, l.s, hex.EncodeToString(sha[:]))
			} else if err := os.Remove(filepath.Join(l.dir, "manifests", m.ManifestUUID+".json")); err != nil {
				t.Fatal(err)
			}
			damaged++
		}
		if victim == "" {
			if osha, err := decodeHexSHA256(m.ObjectSHA256); err == nil {
				if rec, _ := l.s.authLoad(osha); rec != nil && rec.Form == authFormDelta && len(rec.Pieces) > 0 {
					victim = hex.EncodeToString(rec.Pieces[0].SHA[:])
				}
			}
		}
	}
	if damaged == 0 || victim == "" {
		t.Fatalf("fixture: %d manifests damaged, component %q", damaged, victim)
	}
	l.close()
	vsum, _ := decodeHexSHA256(victim)
	{
		s, err := OpenStore(l.dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := s.packLookup(vsum); ok {
			corruptPackedChunk(t, s, victim)
		} else if err := os.Remove(s.chunkPath(vsum)); err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
	l.open()
	st, err := l.s.repairFromPeer(repairConfig{Peer: peer})
	if err != nil || st.BadManifests != damaged || st.ManifestsRepaired != damaged || st.BadChunks == 0 || st.Unresolved != 0 || !st.PostRepairOK {
		t.Fatalf("repair: %+v err=%v", st, err)
	}
	t.Logf("manifests %d chunks %d repaired %d objects %d", st.BadManifests, st.BadChunks, st.Repaired, st.ObjectsRepaired)
	l.exact("manifests-and-component-repaired")
	l.verifyOK("manifests-and-component-repaired")
}

// TestDF120RepairPackIndexLost: a pack whose footer index is cut off is unreadable as a whole, records and
// manifests alike; repair restores every root without trusting it. The damaged pack itself stays (nothing
// removes an unopenable pack) and is the only issue the post-repair verify still reports.
func TestDF120RepairPackIndexLost(t *testing.T) {
	g1CDCSpecific(t, "layout") // the truncated pack must hold CDC data chunks as well as manifests
	l := newDF120Lab(t, 32, true)
	for _, p := range df120Packs(t, l.dir) {
		d := l.clone(t)
		path := filepath.Join(d, p)
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, fi.Size()-min(fi.Size()/4, 4096)); err != nil {
			t.Fatal(err)
		}
		s, err := OpenStoreShared(d)
		if err != nil {
			t.Fatal(err)
		}
		st, err := s.repairFromPeer(repairConfig{Peer: l.peer})
		if err != nil || st.ManifestsRepaired != st.BadManifests || st.Unresolved != 0 || st.BadChunks == 0 {
			t.Fatalf("%s: %+v %v", p, st, err)
		}
		if bad := l.unreadable(s); bad != 0 {
			t.Fatalf("%s: %d roots unreadable", p, bad)
		}
		is := st.PostRepairResult.Issues
		if len(is) != 1 || !strings.HasPrefix(is[0].Subject, "pack ") {
			t.Fatalf("%s: post-repair issues %v", p, is)
		}
		s.Close()
	}
}

// TestDF120RepairPresenceThenDeep: damage is located by a presence scan first. Silent corruption alone is
// invisible to it, so the deep scan runs as before; lost packs together with silent corruption elsewhere
// are repaired in two rounds, the second from the post-repair deep verify's own findings. Either way success
// means a full deep verify passed after the last write.
func TestDF120RepairPresenceThenDeep(t *testing.T) {
	g1CDCSpecific(t, "corruption") // corrupts packed CDC data chunks in place
	l := newDF120Lab(t, 40, true)
	packs := df120Packs(t, l.dir)
	corruptData := func(d string, skipPack string) int {
		s, err := OpenStoreShared(d)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		man := map[[32]byte]bool{}
		for _, r := range l.roots {
			man[r.sha] = true
		}
		n := 0
		for _, r := range l.roots {
			m, err := s.readVerifiedManifest(r.uuid, r.sha)
			if err != nil {
				continue
			}
			for _, c := range m.Chunks {
				sum, _ := decodeHexSHA256(c.SHA256)
				loc, ok := s.packLookup(sum)
				if !ok || man[sum] || strings.Contains(s.packSnap().packs[loc.pack].path, skipPack) {
					continue
				}
				corruptPackedChunk(t, s, c.SHA256)
				n++
				break
			}
			if n == 2 {
				break
			}
		}
		return n
	}
	// corruption only
	d := l.clone(t)
	if n := corruptData(d, "\x00"); n == 0 {
		t.Fatal("no packed data chunk to corrupt")
	}
	if st := l.repairExact(t, d, l.peer); st.BadChunks == 0 || st.BadManifests != 0 || st.Scan != "deep" {
		t.Fatalf("corrupt only: %+v", st)
	}
	// a lost pack plus corruption in another pack
	d = l.clone(t)
	lost := packs[0]
	if n := corruptData(d, filepath.Base(lost)); n == 0 {
		t.Fatal("no packed data chunk outside the lost pack")
	}
	os.Remove(filepath.Join(d, lost))
	st := l.repairExact(t, d, l.peer)
	if st.BadChunks < 2 || st.Scan != "presence+verify" {
		t.Fatalf("mixed: %+v", st)
	}
}

// TestDF120RepairBatchCrashCuts: repair publishes each bulk batch of peer chunks behind one barrier (staged
// files fsynced, renamed, each touched directory fsynced once). The repair process is SIGKILLed at every
// boundary of that barrier; the store must open, a restarted repair must complete, and every root must read
// its exact bytes under the full deep verify.
func TestDF120RepairBatchCrashCuts(t *testing.T) {
	g1CDCSpecific(t, "layout") // the removed packs must hold CDC data chunks for the bulk batch barrier
	l := newDF120Lab(t, 48, true)
	packs := df120Packs(t, l.dir)
	serve := func(dir string) string {
		peerDir := t.TempDir()
		if out, err := exec.Command("cp", "-a", dir+"/.", peerDir).CombinedOutput(); err != nil {
			t.Fatalf("cp: %v %s", err, out)
		}
		p, err := OpenStore(peerDir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { p.Close() })
		ts := httptest.NewServer(NewServer(p, authHelperCreds, "us-east-1"))
		t.Cleanup(ts.Close)
		return ts.URL
	}
	peerURL := serve(l.dir)
	for _, c := range []struct {
		point string
		occ   int
	}{{hookCASBeforeStageSync, 1}, {hookCASAfterStageSync, 1}, {hookCASBeforeRename, 1}, {hookCASAfterFirstRename, 1},
		{hookCASBeforeDirSync, 1}, {hookCASAfterDirSync, 1}, {hookCASAfterFlush, 1}} {
		d := l.clone(t)
		for _, p := range packs {
			os.Remove(filepath.Join(d, p))
		}
		killed, _ := authRunRepair(t, d, peerURL, c.point, c.occ)
		if !killed {
			t.Fatalf("%s#%d never reached", c.point, c.occ)
		}
		if killed, out := authRunRepair(t, d, peerURL, "", 0); killed || out.Unresolved != 0 || !out.PostRepairOK || out.Err != "" {
			t.Fatalf("restart after %s#%d: %+v", c.point, c.occ, out)
		}
		s, err := OpenStoreShared(d)
		if err != nil {
			t.Fatal(err)
		}
		if bad := l.unreadable(s); bad != 0 {
			t.Fatalf("after %s#%d: %d of %d roots unreadable", c.point, c.occ, bad, len(l.roots))
		}
		if v, err := s.Verify(true); err != nil || !v.OK() {
			t.Fatalf("after %s#%d: deep verify %v %v", c.point, c.occ, err, v.Issues)
		}
		s.Close()
	}
}
