package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// DF38: managed remote repository and protected backups. Every test uses the
// in-process DF22 remote (a second ZeroS3 store over signed HTTP) and never
// ambient credentials (newDF22Remote sets the ZEROS3_REMOTE_* pair).

func df38Manage(t *testing.T, dir string) {
	t.Helper()
	if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
}

// df38Store builds a store of n keys (one version each, ~1.2 MB, a shared
// run across every third key) in cold packs.
func df38Store(t *testing.T, n int) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(38, uint64(n)))
	shared := make([]byte, 600_000)
	for i := range shared {
		shared[i] = byte(rng.IntN(256))
	}
	bodies := map[string][]byte{}
	for i := range n {
		body := make([]byte, 1_200_000)
		for k := range body {
			body[k] = byte(rng.IntN(256))
		}
		if i%3 == 0 {
			copy(body[300_000:], shared)
		}
		key := fmt.Sprintf("k%03d", i)
		if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		bodies[key] = body
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if authCommitHook != nil && !g1Exempt.Load() { // the live body pieces are loose: pack them so they are offloaded (as df22Store)
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	return dir, bodies
}

// df38Setup builds a managed store with n objects offloaded (below: bundle
// packs smaller than this; 0: one object per pack).
func df38Setup(t *testing.T, r *df22Remote, prefix string, n int, below int64) (string, map[string][]byte) {
	t.Helper()
	dir, bodies := df38Store(t, n)
	df22Init(t, dir, r, prefix)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.ignoreCohorts = true, below, below > 0
	if rep, err := s.remoteOffload(opt); err != nil || rep.Packs < 2 {
		t.Fatalf("offload: %+v %v", rep, err)
	}
	return dir, bodies
}

func df38PayloadKeys(t *testing.T, dir string) []string {
	t.Helper()
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	objs, err := rs.list(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, o := range objs {
		if remoteObjectKeyOK(o.Key) {
			keys = append(keys, o.Key)
		}
	}
	slices.Sort(keys)
	return keys
}

// df38Read opens dir in a fresh process-like state (no remote client, no
// disk cache) and reads every body exactly.
func df38Read(t *testing.T, dir string, bodies map[string][]byte) {
	t.Helper()
	closeRemoteStore(dir)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close(); closeRemoteStore(dir) }()
	df22ReadAll(t, s, bodies)
}

// df38Churn deletes n keys, prunes every old version and runs local GC, so
// the deleted keys' packs retire their stubs.
func df38Churn(t *testing.T, dir string, bodies map[string][]byte, n int) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Keys k000, k003, ... share a chunk run; deleting the others retires
	// exactly one pack per key.
	var victims []string
	for _, key := range slices.Sorted(maps.Keys(bodies)) {
		var i int
		if _, err := fmt.Sscanf(key, "k%d", &i); err == nil && i%3 != 0 && len(victims) < n {
			victims = append(victims, key)
		}
	}
	if len(victims) != n {
		t.Fatalf("churn: only %d of %d deletable keys", len(victims), n)
	}
	for _, key := range victims {
		if err := s.DeleteObject("b", key); err != nil {
			t.Fatal(err)
		}
		delete(bodies, key)
	}
	s.Close()
	zero := 0
	if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
}

func df38Collect(t *testing.T, dir string) (RemoteCollectReport, error) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	return s.remoteCollect(0, true)
}

func df38Backup(t *testing.T, dir, dest string) RemoteBackupReport {
	t.Helper()
	rep, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func df38Restore(t *testing.T, artifact, dest, mode string) RemoteRestoreReport {
	t.Helper()
	rep, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: artifact, Dest: dest, Mode: mode, PreviousOwnerStopped: true})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// putRemoteMeta writes a metadata object of dir's repository behind the
// engine's back (as an administrator or a foreign process could).
func df38PutMeta(t *testing.T, r *df22Remote, dir, key string, data []byte) {
	t.Helper()
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	if data == nil {
		if err := r.store.DeleteObject(r.bucket, rs.fullKey(key)); err != nil {
			t.Fatal(err)
		}
		return
	}
	if _, err := r.store.PutObject(r.bucket, rs.fullKey(key), data, "application/octet-stream", nil); err != nil {
		t.Fatal(err)
	}
}

func df38GetMeta(t *testing.T, dir, key string) []byte {
	t.Helper()
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	data, _, err := rs.getMeta(context.Background(), key, remoteRootMaxBytes)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// C1: the F8 E2 sequence with a managed backup. The original deletes keys,
// prunes, collects garbage and runs remote collect at grace 0; the restored
// backup reads every acknowledged object exactly.
func TestDF38ManagedBackupSurvivesCollect(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c1", 6, 0)
	acked := maps.Clone(bodies)
	art := filepath.Join(t.TempDir(), "backup")
	b := df38Backup(t, dir, art)
	if b.Objects < 2 || b.VerifiedBytes != b.ObjectBytes || b.Remote.Puts != 2 || b.Remote.PutBytes > b.ManifestBytes+remoteRegistryMaxBytes {
		t.Fatalf("create: %+v (want one manifest PUT, one registry PUT, no payload upload)", b)
	}
	before := df38PayloadKeys(t, dir)
	df38Churn(t, dir, bodies, 2)
	c, err := df38Collect(t, dir)
	if err != nil || len(c.Deleted) != 0 || c.KeptProtected == 0 || c.ProtectedRoots != 1 {
		t.Fatalf("collect: %+v %v", c, err)
	}
	if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
		t.Fatalf("protected objects deleted: %d -> %d", len(before), len(after))
	}
	df38Read(t, dir, bodies)
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
	reader := filepath.Join(t.TempDir(), "reader")
	df38Restore(t, art, reader, remoteRoleReader)
	df38Read(t, reader, acked)
	local := filepath.Join(t.TempDir(), "local")
	if rep := df38Restore(t, art, local, "local"); rep.RecalledPacks == 0 {
		t.Fatalf("local restore recalled nothing: %+v", rep)
	}
	// The local restore needs no remote at all.
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "")
	df38Read(t, local, acked)
	if _, err := os.Stat(filepath.Join(local, remoteConfigName)); !os.IsNotExist(err) {
		t.Fatalf("local restore kept %s", remoteConfigName)
	}
}

// C2 and C7 (unmanaged): a store whose repository is not managed never
// collects, through the CLI path or online maintenance.
func TestDF38UnmanagedRefusesCollect(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Store(t, 6)
	if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "legacy", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow = true, 0
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err) // legacy offload still works
	}
	s.Close()
	before := df38PayloadKeys(t, dir)
	df38Churn(t, dir, bodies, 2)
	if c, err := df38Collect(t, dir); !errors.Is(err, errRemoteUnmanaged) || len(c.Deleted) != 0 {
		t.Fatalf("unmanaged collect: %+v %v", c, err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	var pr PlacementReport
	s.maintRemote(context.Background(), &pr)
	if pr.CollectDisabled == "" || pr.Collect != nil || pr.CollectError != "" {
		t.Fatalf("maintenance on an unmanaged store: %+v", pr)
	}
	if st := s.remoteStatus(); st.Managed == nil || st.Managed.Role != "unmanaged" || !strings.Contains(st.Managed.Collect, "not managed") {
		t.Fatalf("status: %+v", st.Managed)
	}
	s.Close()
	if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
		t.Fatalf("unmanaged store deleted objects")
	}
}

// C3/C4: overlapping roots over churn; releasing one keeps the others; the
// final release lets the collector reclaim everything no stub names.
func TestDF38OverlappingRootsRelease(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c3", 12, 0)
	snap1 := maps.Clone(bodies)
	art1 := filepath.Join(t.TempDir(), "b1")
	b1 := df38Backup(t, dir, art1)
	df38Churn(t, dir, bodies, 3)
	snap2 := maps.Clone(bodies)
	art2 := filepath.Join(t.TempDir(), "b2")
	b2 := df38Backup(t, dir, art2)
	df38Churn(t, dir, bodies, 3)
	if c, err := df38Collect(t, dir); err != nil || len(c.Deleted) != 0 || c.ProtectedRoots != 2 {
		t.Fatalf("collect with two roots: %+v %v", c, err)
	}
	lst, err := RemoteBackupList(dir)
	if err != nil || len(lst.Roots) != 2 || lst.PhysicalObjects >= lst.LogicalObjects || lst.PhysicalObjects != b1.Objects {
		t.Fatalf("list: %+v %v (b1 %d objects, b2 %d)", lst, err, b1.Objects, b2.Objects)
	}
	if _, err := RemoteBackupRelease(dir, b1.Backup, true); err != nil {
		t.Fatal(err)
	}
	c, err := df38Collect(t, dir)
	if err != nil || len(c.Deleted) != 3 || c.ProtectedRoots != 1 {
		t.Fatalf("collect after releasing b1: %+v %v", c, err)
	}
	r2 := filepath.Join(t.TempDir(), "r2")
	df38Restore(t, art2, r2, remoteRoleReader)
	df38Read(t, r2, snap2)
	df38Read(t, dir, bodies)
	if _, err := RemoteBackupVerify(art1, true); err == nil {
		t.Fatal("a released backup still verifies as protected")
	}
	if _, err := RemoteBackupRelease(dir, b2.Backup, true); err != nil {
		t.Fatal(err)
	}
	if _, err := df38Collect(t, dir); err != nil {
		t.Fatal(err)
	}
	live, err := liveSidecarKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := df38PayloadKeys(t, dir); len(got) != len(live) {
		t.Fatalf("after the final release %d payload objects remain, %d live", len(got), len(live))
	}
	if objs, _ := mustRS(t, dir).list(context.Background(), remoteRootPrefix); len(objs) != 0 {
		t.Fatalf("released manifests remain: %v", objs)
	}
	df38Read(t, dir, bodies)
	_ = snap1
}

func mustRS(t *testing.T, dir string) *remoteStore {
	t.Helper()
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// C6: every way the protection state can be missing, damaged, foreign or
// stale stops collection before any deletion.
func TestDF38CollectFailsClosed(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	for _, c := range []struct {
		name        string
		damage      func(t *testing.T, dir, id string) (undo func())
		wantRefusal string
	}{
		{"registry-missing", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			df38PutMeta(t, r, dir, remoteRegistryKey, nil)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "registry is missing"},
		{"registry-corrupt", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			bad := bytes.Clone(old)
			bad[len(bad)/2] ^= 1
			df38PutMeta(t, r, dir, remoteRegistryKey, bad)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "registry"},
		{"registry-rolled-back", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			g, _ := decodeRemoteRegistry(old)
			g.Generation--
			g.Roots = []remoteRootRef{}
			if g.Generation == 1 {
				g.Prev = ""
			}
			data, err := g.encode()
			if err != nil {
				t.Fatal(err)
			}
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "behind"},
		{"registry-emptied-same-generation", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			g, _ := decodeRemoteRegistry(old)
			g.Roots = []remoteRootRef{}
			data, _ := g.encode()
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "differs"},
		{"registry-advanced-by-another-writer", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			g, _ := decodeRemoteRegistry(old)
			n := g.next(g.Sum)
			n.Roots = []remoteRootRef{}
			data, _ := n.encode()
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "ahead"},
		{"registry-foreign-repository", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			g, _ := decodeRemoteRegistry(old)
			g.Repository = randomHex(16)
			data, _ := g.encode()
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "repository"},
		{"owner-epoch-moved", func(t *testing.T, dir, _ string) func() {
			old := df38GetMeta(t, dir, remoteRegistryKey)
			g, _ := decodeRemoteRegistry(old)
			g.OwnerEpoch++
			g.Instance = randomHex(16)
			data, _ := g.encode()
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			return func() { df38PutMeta(t, r, dir, remoteRegistryKey, old) }
		}, "ownership moved"},
		{"manifest-missing", func(t *testing.T, dir, id string) func() {
			key := remoteRootPrefix + id + remoteRootSuffix
			old := df38GetMeta(t, dir, key)
			df38PutMeta(t, r, dir, key, nil)
			return func() { df38PutMeta(t, r, dir, key, old) }
		}, "missing"},
		{"manifest-corrupt", func(t *testing.T, dir, id string) func() {
			key := remoteRootPrefix + id + remoteRootSuffix
			old := df38GetMeta(t, dir, key)
			bad := bytes.Clone(old)
			bad[len(bad)-40] ^= 0x80
			df38PutMeta(t, r, dir, key, bad)
			return func() { df38PutMeta(t, r, dir, key, old) }
		}, "differs from its registry entry"},
		{"local-state-damaged", func(t *testing.T, dir, _ string) func() {
			p := filepath.Join(dir, remoteManagedName)
			old, _ := os.ReadFile(p)
			os.WriteFile(p, bytes.Replace(old, []byte(`"owner"`), []byte(`"ownr"`), 1), 0o644)
			return func() { os.WriteFile(p, old, 0o644) }
		}, "REMOTE-MANAGED.json"},
		{"local-state-missing", func(t *testing.T, dir, _ string) func() {
			p := filepath.Join(dir, remoteManagedName)
			mustRename(t, p, p+".saved")
			return func() { mustRename(t, p+".saved", p) }
		}, "not managed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies := df38Setup(t, r, "c6/"+c.name, 6, 0)
			acked := maps.Clone(bodies)
			art := filepath.Join(t.TempDir(), "b")
			b := df38Backup(t, dir, art)
			df38Churn(t, dir, bodies, 2)
			before := df38PayloadKeys(t, dir)
			undo := c.damage(t, dir, b.Backup)
			col, err := df38Collect(t, dir)
			if err == nil || len(col.Deleted) != 0 || !strings.Contains(err.Error(), c.wantRefusal) {
				t.Fatalf("collect with %s: %+v %v; want a refusal (%q) that deletes nothing", c.name, col, err, c.wantRefusal)
			}
			if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
				t.Fatalf("objects deleted: %d -> %d", len(before), len(after))
			}
			t.Logf("refused: %v", err)
			undo()
			if col, err := df38Collect(t, dir); err != nil || len(col.Deleted) != 0 || col.KeptProtected != 2 {
				t.Fatalf("collect after undo: %+v %v", col, err)
			}
			rd := filepath.Join(t.TempDir(), "r")
			df38Restore(t, art, rd, remoteRoleReader)
			df38Read(t, rd, acked)
		})
	}
}

// C6 (remote faults): list or registry/manifest GET failures stop collection.
func TestDF38CollectRemoteFaults(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	for _, c := range []struct {
		name string
		hit  func(req *http.Request) bool
		code int
	}{
		{"registry-403", func(q *http.Request) bool {
			return strings.HasSuffix(q.URL.Path, remoteRegistryKey) && q.Method == http.MethodGet
		}, http.StatusForbidden},
		{"registry-503", func(q *http.Request) bool {
			return strings.HasSuffix(q.URL.Path, remoteRegistryKey) && q.Method == http.MethodGet
		}, http.StatusServiceUnavailable},
		{"manifest-404", func(q *http.Request) bool {
			return strings.Contains(q.URL.Path, "/"+remoteRootPrefix) && q.Method == http.MethodGet
		}, http.StatusNotFound},
		{"manifest-500", func(q *http.Request) bool {
			return strings.Contains(q.URL.Path, "/"+remoteRootPrefix) && q.Method == http.MethodGet
		}, http.StatusInternalServerError},
		{"list-403", func(q *http.Request) bool { return q.URL.Query().Get("list-type") == "2" }, http.StatusForbidden},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies := df38Setup(t, r, "faults/"+c.name, 6, 0)
			b := df38Backup(t, dir, filepath.Join(t.TempDir(), "b"))
			df38Churn(t, dir, bodies, 2)
			before := df38PayloadKeys(t, dir)
			var on atomic.Bool
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if on.Load() && c.hit(q) {
					w.WriteHeader(c.code)
					return
				}
				df38Forward(w, q, r.url)
			}))
			defer proxy.Close()
			df38Repoint(t, dir, proxy.URL)
			on.Store(true)
			col, err := df38Collect(t, dir)
			on.Store(false)
			if err == nil || len(col.Deleted) != 0 {
				t.Fatalf("collect under %s: %+v %v", c.name, col, err)
			}
			if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
				t.Fatal("objects deleted under a remote fault")
			}
			if col, err := df38Collect(t, dir); err != nil || col.KeptProtected != 2 {
				t.Fatalf("collect after the fault: %+v %v (backup %s)", col, err, b.Backup)
			}
		})
	}
}

// df38Forward proxies one request to the remote unchanged (headers, body,
// signature: the Host header is the proxy's, which SigV4 signed).
func df38Forward(w http.ResponseWriter, q *http.Request, to string) {
	req, err := http.NewRequest(q.Method, to+q.URL.RequestURI(), q.Body)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	req.Header = q.Header.Clone()
	req.Host = q.Host
	req.ContentLength = q.ContentLength
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	buf := make([]byte, 32<<10)
	for {
		n, err := resp.Body.Read(buf)
		w.Write(buf[:n])
		if err != nil {
			return
		}
	}
}

// df38Repoint changes only the endpoint of a managed store (as the owner may).
func df38Repoint(t *testing.T, dir, endpoint string) {
	t.Helper()
	cfg, err := readRemoteConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Endpoint = endpoint
	if err := RemoteInit(dir, cfg); err != nil {
		t.Fatal(err)
	}
}

// C7: protected readers and artifacts have no remote write or delete
// authority, and a reader's server refuses writes; a copied owner directory
// refuses destructive work until it takes over, after which the original
// refuses.
func TestDF38RolesAndCopies(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c7", 6, 0)
	art := filepath.Join(t.TempDir(), "b")
	df38Backup(t, dir, art)
	reader := filepath.Join(t.TempDir(), "reader")
	df38Restore(t, art, reader, remoteRoleReader)
	for _, d := range []string{reader, filepath.Join(art, backupImageDir)} {
		s, err := OpenStore(d)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.remoteCollect(0, true); err == nil || !strings.Contains(err.Error(), "protected") {
			t.Fatalf("%s collect: %v", d, err)
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		if _, err := s.remoteOffload(opt); err == nil || !strings.Contains(err.Error(), "protected") {
			t.Fatalf("%s offload: %v", d, err)
		}
		var pr PlacementReport
		if s.maintRemote(context.Background(), &pr); pr.RemoteError == "" {
			t.Fatalf("%s maintenance remote step ran: %+v", d, pr)
		}
		s.Close()
		if _, err := RemoteBackupCreate(d, RemoteBackupOptions{Dest: filepath.Join(t.TempDir(), "x")}); err == nil {
			t.Fatalf("%s backup create allowed", d)
		}
		if _, err := RemoteManage(d, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err == nil {
			t.Fatalf("%s manage init allowed", d)
		}
		cfg, _ := readRemoteConfig(d)
		if err := RemoteInit(d, cfg); err == nil {
			t.Fatalf("%s remote init allowed", d)
		}
	}
	// A reader's server serves reads and refuses writes.
	s, err := OpenStore(reader)
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(s, Credentials{AccessKeyID: "AKIADF38READER000001", SecretAccessKey: "DF38ReaderSecretKeyForTests0123456789"}, "us-east-1")
	if srv.readOnly == "" {
		t.Fatal("reader server is writable")
	}
	s.Close()
	// cp -a of the owner directory: not the owner until it takes over.
	cp := filepath.Join(t.TempDir(), "copy")
	if out, err := exec.Command("cp", "-a", dir, cp).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	if _, err := df38Collect(t, cp); err == nil || !strings.Contains(err.Error(), "copied") {
		t.Fatalf("copy collect: %v", err)
	}
	if _, err := RemoteManage(cp, RemoteManageOptions{Takeover: true, Apply: true}); err == nil {
		t.Fatal("takeover without -previous-owner-stopped")
	}
	if _, err := RemoteManage(cp, RemoteManageOptions{Takeover: true, PreviousOwnerStopped: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := df38Collect(t, cp); err != nil {
		t.Fatalf("new owner collect: %v", err)
	}
	if _, err := df38Collect(t, dir); err == nil || !strings.Contains(err.Error(), "ownership moved") {
		t.Fatalf("previous owner collect: %v", err)
	}
	if _, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: filepath.Join(t.TempDir(), "y")}); err == nil {
		t.Fatal("previous owner created a backup")
	}
	df38Read(t, cp, bodies)
}

// C8: a bundle one protected root needs stays whole after the store stops
// naming it (recall and re-offload as single packs), until released.
func TestDF38BundleRetainedWhole(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c8", 8, 4<<20)
	acked := maps.Clone(bodies)
	keys0 := df38PayloadKeys(t, dir)
	if !slices.ContainsFunc(keys0, func(k string) bool { return strings.HasPrefix(k, "bundles/") }) {
		t.Fatalf("no bundle offloaded: %v", keys0)
	}
	art := filepath.Join(t.TempDir(), "b")
	b := df38Backup(t, dir, art)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.remoteRecall(nil, true); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if c, err := df38Collect(t, dir); err != nil || len(c.Deleted) != 0 {
		t.Fatalf("collect after recall: %+v %v", c, err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow = true, 0
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err)
	}
	s.Close()
	c, err := df38Collect(t, dir)
	if err != nil || len(c.Deleted) != 0 || c.KeptProtected == 0 {
		t.Fatalf("collect: %+v %v", c, err)
	}
	for _, k := range keys0 {
		if !slices.Contains(df38PayloadKeys(t, dir), k) {
			t.Fatalf("protected object %s deleted", k)
		}
	}
	rd := filepath.Join(t.TempDir(), "r")
	df38Restore(t, art, rd, remoteRoleReader)
	df38Read(t, rd, acked)
	df38Read(t, dir, bodies)
	if _, err := RemoteBackupRelease(dir, b.Backup, true); err != nil {
		t.Fatal(err)
	}
	c, err = df38Collect(t, dir)
	if err != nil || len(c.Deleted) == 0 {
		t.Fatalf("collect after release: %+v %v", c, err)
	}
	for _, k := range df38PayloadKeys(t, dir) {
		if strings.HasPrefix(k, "bundles/") {
			t.Fatalf("released bundle %s kept", k)
		}
	}
	df38Read(t, dir, bodies)
}

// C9: an owner restore takes the repository over, protects roots created
// after its backup, and fences the previous owner out.
func TestDF38OwnerRestore(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c9", 8, 0)
	snapA := maps.Clone(bodies)
	artA := filepath.Join(t.TempDir(), "a")
	df38Backup(t, dir, artA)
	df38Churn(t, dir, bodies, 3)
	snapB := maps.Clone(bodies)
	artB := filepath.Join(t.TempDir(), "bb")
	df38Backup(t, dir, artB)
	df38Churn(t, dir, bodies, 2)
	owner := filepath.Join(t.TempDir(), "owner")
	rep := df38Restore(t, artA, owner, remoteRoleOwner)
	if rep.OwnerEpoch != 2 {
		t.Fatalf("owner restore: %+v", rep)
	}
	if _, err := df38Collect(t, dir); err == nil {
		t.Fatal("the previous owner still collects")
	}
	if c, err := df38Collect(t, owner); err != nil || c.ProtectedRoots != 2 {
		t.Fatalf("new owner collect: %+v %v", c, err)
	}
	df38Read(t, owner, snapA)
	rb := filepath.Join(t.TempDir(), "rb")
	df38Restore(t, artB, rb, remoteRoleReader)
	df38Read(t, rb, snapB)
	if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: artA, Dest: filepath.Join(t.TempDir(), "o2"), Mode: remoteRoleOwner}); err == nil {
		t.Fatal("owner restore without -previous-owner-stopped")
	}
}

// Migration: a legacy repository is held until its unmanaged copy is
// adopted as a managed backup; then the copy survives collection.
func TestDF38LegacyAdoption(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	dir, bodies := df38Store(t, 6)
	if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "legacy", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow = true, 0
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err)
	}
	s.Close()
	acked := maps.Clone(bodies)
	cp := filepath.Join(t.TempDir(), "copy")
	if out, err := exec.Command("cp", "-a", dir, cp).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	rep, err := RemoteManage(dir, RemoteManageOptions{Init: true, Apply: true})
	if err != nil || rep.CollectHold == "" || rep.PayloadObject == 0 {
		t.Fatalf("legacy init: %+v %v", rep, err)
	}
	df38Churn(t, dir, bodies, 2)
	if _, err := df38Collect(t, dir); err == nil || !strings.Contains(err.Error(), "hold") {
		t.Fatalf("collect on hold: %v", err)
	}
	art := filepath.Join(t.TempDir(), "adopted")
	b, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: art, From: cp})
	if err != nil || b.Source != "adopted-copy" {
		t.Fatalf("adopt: %+v %v", b, err)
	}
	if _, err := RemoteManage(dir, RemoteManageOptions{ReleaseHold: true, Apply: true}); err == nil {
		t.Fatal("hold released without confirmation")
	}
	if _, err := RemoteManage(dir, RemoteManageOptions{ReleaseHold: true, ConfirmNoCopies: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	if c, err := df38Collect(t, dir); err != nil || c.KeptProtected != 2 || len(c.Deleted) != 0 {
		t.Fatalf("collect after adoption: %+v %v", c, err)
	}
	rd := filepath.Join(t.TempDir(), "r")
	df38Restore(t, art, rd, remoteRoleReader)
	df38Read(t, rd, acked)
	// A second init never recreates the registry.
	if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err == nil {
		t.Fatal("second init accepted")
	}
	os.Rename(filepath.Join(dir, remoteManagedName), filepath.Join(dir, "x"))
	if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err == nil || !strings.Contains(err.Error(), "never recreated") {
		t.Fatalf("init over an existing registry with lost local state: %v", err)
	}
}

// C5: a crash at every create transition; the rerun either completes the
// same committed backup or starts over, and collection never deletes a
// committed root's body.
func TestDF38CreateCrashTable(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	for _, c := range []struct {
		point     string
		committed bool
	}{
		{hookBackupCaptured, false},
		{hookBackupStaged, false},
		{hookBackupManifest, false},
		{hookManagedIntent, false},
		{hookManagedRegistryPut, true},
		{hookManagedFenced, true},
		{hookBackupCommitted, true},
	} {
		t.Run(c.point, func(t *testing.T) {
			dir, bodies := df38Setup(t, r, "crash/"+c.point, 6, 0)
			acked := maps.Clone(bodies)
			art := filepath.Join(t.TempDir(), "b")
			df22Crash(t, c.point, 1, func() { RemoteBackupCreate(dir, RemoteBackupOptions{Dest: art}) })
			// What a collector would do between the crash and the rerun.
			col, err := df38Collect(t, dir)
			if c.committed {
				if err != nil || col.ProtectedRoots != 1 {
					t.Fatalf("collect after a committed crash: %+v %v", col, err)
				}
			} else if err == nil && col.ProtectedRoots != 0 {
				t.Fatalf("an uncommitted backup is protected: %+v", col)
			}
			b, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: art})
			if err != nil {
				t.Fatal(err)
			}
			if c.committed != (b.Resumed || b.AlreadyDone) {
				t.Fatalf("rerun: %+v (committed %v)", b, c.committed)
			}
			lst, err := RemoteBackupList(dir)
			if err != nil || len(lst.Roots) != 1 || lst.Roots[0].ID != b.Backup {
				t.Fatalf("list after rerun: %+v %v", lst, err)
			}
			again, err := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: art})
			if err != nil || !again.AlreadyDone || again.Backup != b.Backup {
				t.Fatalf("second rerun: %+v %v", again, err)
			}
			df38Churn(t, dir, bodies, 2)
			if col, err := df38Collect(t, dir); err != nil || col.KeptProtected != 2 {
				t.Fatalf("collect: %+v %v", col, err)
			}
			if _, err := RemoteBackupVerify(art, true); err != nil {
				t.Fatal(err)
			}
			rd := filepath.Join(t.TempDir(), "r")
			df38Restore(t, art, rd, remoteRoleReader)
			df38Read(t, rd, acked)
		})
	}
}

// C5: crashes inside release and init converge on rerun.
func TestDF38ReleaseAndInitCrashes(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	for _, point := range []string{hookManagedIntent, hookManagedRegistryPut, hookManagedFenced, hookBackupReleased} {
		t.Run("release/"+point, func(t *testing.T) {
			dir, bodies := df38Setup(t, r, "rcrash/"+point, 6, 0)
			b := df38Backup(t, dir, filepath.Join(t.TempDir(), "b"))
			df38Churn(t, dir, bodies, 2)
			df22Crash(t, point, 1, func() { RemoteBackupRelease(dir, b.Backup, true) })
			col, err := df38Collect(t, dir)
			released := point != hookManagedIntent
			switch {
			case err != nil:
				t.Fatalf("collect after crash: %v", err)
			case released && col.KeptProtected != 0, !released && col.KeptProtected != 2:
				t.Fatalf("collect after crash at %s: %+v", point, col)
			}
			if !released {
				if _, err := RemoteBackupRelease(dir, b.Backup, true); err != nil {
					t.Fatal(err)
				}
			} else if rep, err := RemoteBackupRelease(dir, b.Backup, true); err != nil || !rep.AlreadyReleased {
				// DF55 (F24-006): a retry after a lost acknowledgement is recognised as already
				// released and changes nothing; before, it failed "lists no backup".
				t.Fatalf("retried release: %+v %v", rep, err)
			} else if again, err := RemoteBackupRelease(dir, b.Backup, true); err != nil || again.Generation != rep.Generation {
				t.Fatalf("a retried release changed the registry: %+v -> %+v %v", rep, again, err)
			}
			if _, err := df38Collect(t, dir); err != nil {
				t.Fatal(err)
			}
			live, _ := liveSidecarKeys(dir)
			if n := len(df38PayloadKeys(t, dir)); n != len(live) {
				t.Fatalf("%d objects, %d live", n, len(live))
			}
			df38Read(t, dir, bodies)
		})
	}
	for _, point := range []string{hookManagedIntent, hookManagedRegistryPut} {
		t.Run("init/"+point, func(t *testing.T) {
			dir, _ := df38Store(t, 4)
			if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "icrash/" + point, Region: "us-east-1"}); err != nil {
				t.Fatal(err)
			}
			df22Crash(t, point, 1, func() { RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}) })
			if point == hookManagedIntent {
				if _, err := df38Collect(t, dir); err == nil {
					t.Fatal("collect before the registry exists")
				}
			}
			// The rerun resumes: a fresh start before the write, the fence of
			// the written registry after it.
			if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err != nil {
				t.Fatal(err)
			}
			if _, err := df38Collect(t, dir); err != nil {
				t.Fatal(err)
			}
			if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err == nil {
				t.Fatal("init ran twice")
			}
		})
	}
}

// C11: artifacts with damaged files, inventory or records are refused.
func TestDF38ArtifactTamper(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "tamper", 4, 0)
	art := filepath.Join(t.TempDir(), "b")
	df38Backup(t, dir, art)
	for _, c := range []struct {
		name string
		do   func(t *testing.T, a string)
	}{
		{"file-content", func(t *testing.T, a string) {
			p := filepath.Join(a, backupImageDir, "FORMAT.json")
			d, _ := os.ReadFile(p)
			d[3] ^= 1
			os.WriteFile(p, d, 0o644)
		}},
		{"file-missing", func(t *testing.T, a string) { os.Remove(filepath.Join(a, backupImageDir, remoteConfigName)) }},
		{"inventory-line", func(t *testing.T, a string) {
			p := filepath.Join(a, backupInventoryName)
			d, _ := os.ReadFile(p)
			os.WriteFile(p, append(d, []byte("dir 0 extra\n")...), 0o644)
		}},
		{"record", func(t *testing.T, a string) {
			p := filepath.Join(a, backupRecordName)
			d, _ := os.ReadFile(p)
			os.WriteFile(p, bytes.Replace(d, []byte(`"files":`), []byte(`"files":1`), 1), 0o644)
		}},
		{"root", func(t *testing.T, a string) {
			p := filepath.Join(a, backupRootName)
			d, _ := os.ReadFile(p)
			d[len(d)-1] ^= 1
			os.WriteFile(p, d, 0o644)
		}},
		{"sidecar-removed", func(t *testing.T, a string) {
			m, _ := filepath.Glob(filepath.Join(a, backupImageDir, "tiers", "cold", "packs", "*"+remoteSidecarSuffix))
			os.Remove(m[0])
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := filepath.Join(t.TempDir(), "a")
			if out, err := exec.Command("cp", "-a", art, a).CombinedOutput(); err != nil {
				t.Fatalf("cp: %v %s", err, out)
			}
			c.do(t, a)
			if _, err := RemoteBackupVerify(a, false); err == nil {
				t.Fatal("tampered artifact verifies")
			}
			if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: a, Dest: filepath.Join(t.TempDir(), "r"), Mode: remoteRoleReader}); err == nil {
				t.Fatal("tampered artifact restores")
			}
		})
	}
}

// Conditional writes: an endpoint that ignores If-None-Match cannot host a
// managed repository.
func TestDF38ProbeRefusesUnconditionalEndpoint(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Store(t, 2)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		q.Header.Del("If-None-Match") // unsigned header: stripping keeps the signature valid only if unsigned
		df38Forward(w, q, r.url)
	}))
	defer proxy.Close()
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Prefix: "probe", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	_, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true})
	if err == nil {
		t.Fatal("managed repository on an endpoint without conditional writes")
	}
	t.Logf("refused: %v", err)
	if m, _ := readRemoteManaged(dir); m != nil {
		t.Fatalf("local managed state written: %+v", m)
	}
	_ = time.Second
}

// C1 (online maintenance): with a backup registered, `serve`'s maintenance
// retires the deleted keys' stubs and collects with zero grace, yet keeps every
// protected object; after the release the same maintenance reclaims them.
func TestDF38OnlineMaintenanceCollect(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c1online", 6, 0)
	acked := maps.Clone(bodies)
	art := filepath.Join(t.TempDir(), "backup")
	b := df38Backup(t, dir, art)
	before := df38PayloadKeys(t, dir)
	oldGrace := remoteGrace
	t.Cleanup(func() { remoteGrace = oldGrace })
	remoteGrace = 0
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	passes := func(s *Store) (deleted, keptProtected int, disabled string) {
		for range 10 {
			rep, err := s.maintainOnline(context.Background(), opt)
			if err != nil {
				t.Fatalf("pass: %v", err)
			}
			p := rep.Placement
			if p == nil || p.RemoteError != "" || p.CollectError != "" || p.OffloadError != "" {
				t.Fatalf("placement: %+v", p)
			}
			if p.CollectDisabled != "" {
				disabled = p.CollectDisabled
			}
			if c := p.Collect; c != nil {
				deleted += len(c.Deleted)
				keptProtected = c.KeptProtected
				if len(c.Deleted) == 0 && c.Kept == 0 && rep.Deferred == "" {
					return
				}
			}
		}
		return
	}
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"k001", "k002", "k004"} {
		if err := s.DeleteObject("b", key); err != nil {
			t.Fatal(err)
		}
		delete(bodies, key)
	}
	s.maintPruneHistory(1)
	deleted, kept, disabled := passes(s)
	s.Close()
	if deleted != 0 || kept == 0 || disabled != "" {
		t.Fatalf("online collect under a protected root: deleted %d kept-protected %d disabled %q", deleted, kept, disabled)
	}
	if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
		t.Fatalf("online maintenance deleted protected objects: %d -> %d", len(before), len(after))
	}
	df38Read(t, dir, bodies)
	reader := filepath.Join(t.TempDir(), "reader")
	df38Restore(t, art, reader, remoteRoleReader)
	df38Read(t, reader, acked)

	// A protected reader's maintenance never collects (reported once).
	rs, err := openStoreWith(reader, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	var pr PlacementReport
	rs.maintRemote(context.Background(), &pr)
	rs.Close()
	if pr.RemoteError == "" || pr.Collect != nil {
		t.Fatalf("reader maintenance: %+v", pr)
	}

	if _, err := RemoteBackupRelease(dir, b.Backup, true); err != nil {
		t.Fatal(err)
	}
	s, err = openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	s.remoteCollected = time.Time{}
	deleted, _, _ = passes(s)
	s.Close()
	if after := df38PayloadKeys(t, dir); deleted == 0 || len(after) != len(before)-deleted {
		t.Fatalf("after release: deleted %d, objects %d -> %d", deleted, len(before), len(after))
	}
	df38Read(t, dir, bodies)
}

// C11/C12: a registry that carries a correct digest but breaks the format's
// rules is refused by every reader, and `backup verify` reports it.
func TestDF38RegistryValidation(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "c12reg", 6, 0)
	art := filepath.Join(t.TempDir(), "b")
	df38Backup(t, dir, art)
	good, err := decodeRemoteRegistry(df38GetMeta(t, dir, remoteRegistryKey))
	if err != nil {
		t.Fatal(err)
	}
	dup := good.Roots[0]
	for name, bend := range map[string]func(g *remoteRegistry){
		"future-format":     func(g *remoteRegistry) { g.Format++ },
		"roots-missing":     func(g *remoteRegistry) { g.Roots = nil },
		"released-missing":  func(g *remoteRegistry) { g.Released = nil },
		"root-duplicated":   func(g *remoteRegistry) { g.Roots = append(g.Roots, dup) },
		"root-bad-id":       func(g *remoteRegistry) { g.Roots[0].ID = "x" },
		"root-bad-manifest": func(g *remoteRegistry) { g.Roots[0].ManifestSHA256 = "" },
		"root-released":     func(g *remoteRegistry) { g.Released = []remoteReleased{{ID: dup.ID}} },
		"generation-zero":   func(g *remoteRegistry) { g.Generation = 0 },
		"chain-broken":      func(g *remoteRegistry) { g.Prev = "" },
		"instance-missing":  func(g *remoteRegistry) { g.Instance = "" },
	} {
		g := *good
		g.Roots, g.Released = slices.Clone(good.Roots), slices.Clone(good.Released)
		bend(&g)
		data, err := sealJSON(&g, &g.Sum)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := decodeRemoteRegistry(data); err == nil {
			t.Fatalf("%s: a sealed but invalid registry was accepted", name)
		}
		if name == "future-format" {
			df38PutMeta(t, r, dir, remoteRegistryKey, data)
			if rep, err := RemoteBackupVerify(art, true); err == nil || rep.Registered {
				t.Fatalf("verify against a future-format registry: %+v %v", rep, err)
			}
			old, _ := good.encode()
			df38PutMeta(t, r, dir, remoteRegistryKey, old)
		}
	}
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
}

// C6/C12 (F14-001 on a managed store): an unprotected live object whose stub
// and sidecar are both lost locally is never collected.
func TestDF38CollectLostUnprotectedStub(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "c6lost", 6, 0)
	cold := tierPackDir(dir, tierCold)
	sides, _ := filepath.Glob(filepath.Join(cold, "*"+remoteSidecarSuffix))
	if len(sides) < 2 {
		t.Fatalf("sidecars: %v", sides)
	}
	id := liveRemoteStub(t, dir, sides)
	aside := t.TempDir()
	for _, n := range []string{id + packFileSuffix, id + remoteSidecarSuffix} {
		mustRename(t, filepath.Join(cold, n), filepath.Join(aside, n))
	}
	before := df38PayloadKeys(t, dir)
	c, err := df38Collect(t, dir)
	if err == nil || len(c.Deleted) != 0 || !strings.Contains(err.Error(), "live data is missing") {
		t.Fatalf("collect with a lost unprotected stub: %+v %v", c, err)
	}
	if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
		t.Fatalf("objects deleted: %d -> %d", len(before), len(after))
	}
	for _, n := range []string{id + packFileSuffix, id + remoteSidecarSuffix} {
		mustRename(t, filepath.Join(aside, n), filepath.Join(cold, n))
	}
	if c, err := df38Collect(t, dir); err != nil || len(c.Deleted) != 0 {
		t.Fatalf("collect after repair: %+v %v", c, err)
	}
	df38Read(t, dir, bodies)
	g1Cover(t, "remote-collect-protects-live")
}

// C5 (takeover): a crash at each step of a takeover leaves exactly one owner
// able to collect (the old one until the registry names the new epoch, then
// neither until the rerun fences the new one); protected bodies survive and
// the rerun converges.
func TestDF38TakeoverCrashes(t *testing.T) {
	g1CDCSpecific(t, "accounting") // DF39: asserts exact reclaim or remote object counts; the hook's records retire CDC chunks between the counted steps
	r := newDF22Remote(t)
	for _, point := range []string{hookManagedIntent, hookManagedRegistryPut, hookManagedFenced} {
		t.Run(point, func(t *testing.T) {
			dir, bodies := df38Setup(t, r, "tcrash/"+point, 6, 0)
			b := df38Backup(t, dir, filepath.Join(t.TempDir(), "b"))
			df38Churn(t, dir, bodies, 2)
			moved := filepath.Join(t.TempDir(), "moved")
			if out, err := exec.Command("cp", "-a", dir, moved).CombinedOutput(); err != nil {
				t.Fatalf("cp: %v %s", err, out)
			}
			before := df38PayloadKeys(t, dir)
			df22Crash(t, point, 1, func() {
				RemoteManage(moved, RemoteManageOptions{Takeover: true, PreviousOwnerStopped: true, Apply: true})
			})
			col, err := df38Collect(t, dir)
			if point == hookManagedIntent {
				if err != nil || len(col.Deleted) != 0 || col.KeptProtected != 2 {
					t.Fatalf("old owner before the takeover's write: %+v %v", col, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "ownership moved") {
				t.Fatalf("old owner after the takeover's write: %+v %v", col, err)
			}
			if point == hookManagedFenced {
				// The fence was written: the new owner already holds it.
				if _, err := df38Collect(t, moved); err != nil {
					t.Fatal(err)
				}
			} else if _, err := RemoteManage(moved, RemoteManageOptions{Takeover: true, PreviousOwnerStopped: true, Apply: true}); err != nil {
				t.Fatalf("takeover rerun: %v", err)
			}
			if _, err := df38Collect(t, dir); err == nil {
				t.Fatal("the previous owner still collects")
			}
			col, err = df38Collect(t, moved)
			if err != nil || len(col.Deleted) != 0 || col.KeptProtected != 2 {
				t.Fatalf("new owner collect: %+v %v", col, err)
			}
			if after := df38PayloadKeys(t, dir); !slices.Equal(after, before) {
				t.Fatalf("objects deleted: %d -> %d", len(before), len(after))
			}
			df38Read(t, moved, bodies)
			if _, err := RemoteBackupRelease(moved, b.Backup, true); err != nil {
				t.Fatal(err)
			}
		})
	}
}
