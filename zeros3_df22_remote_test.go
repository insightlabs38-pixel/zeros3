package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df22Remote is an in-process ZeroS3 server used as a generic S3-compatible
// endpoint for offloaded bodies.
type df22Remote struct {
	url    string
	store  *Store
	bucket string
}

func newDF22Remote(t *testing.T) *df22Remote {
	t.Helper()
	// DF22's tests measure remote reads; DF23's disk cache would serve them.
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	t.Cleanup(func() { remoteDiskCacheBytes = oldDisk })
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("remote-packs"); err != nil {
		t.Fatal(err)
	}
	creds := Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}
	ts := httptest.NewServer(NewServer(store, creds, "us-east-1"))
	t.Cleanup(ts.Close)
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	return &df22Remote{url: ts.URL, store: store, bucket: "remote-packs"}
}

// df22Store builds a store whose objects live in cold packs (one small
// arrival pack per medium object version) and returns the current body of
// each key.
func df22Store(t *testing.T, objects int, size int) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(22, 1))
	shared := make([]byte, size/2)
	for i := range shared {
		shared[i] = byte(rng.IntN(256))
	}
	bodies := map[string][]byte{}
	for i := range objects {
		body := make([]byte, size)
		for k := range body {
			body[k] = byte(rng.IntN(256))
		}
		if i%3 == 0 {
			copy(body[size/4:], shared) // cross-object duplicate chunks
		}
		// Four versions per key: a key's historical versions share one prune
		// cohort, so offload can bundle them.
		key := "obj-" + strings.Repeat("x", i/4%3) + string(rune('a'+i/4%26)) + "-" + time.Duration(i/4).String()
		if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		bodies[key] = body
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	// Under the retire-everything hook the live data are body pieces, written loose; pack them, as maintenance
	// would, so the remote lanes hold live data in authority mode too (DF39: they held only dead CDC packs).
	if authCommitHook != nil && !g1Exempt.Load() {
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
	}
	// Medium objects arrive in packs of their own, hot; move them all cold.
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	return dir, bodies
}

func df22ReadAll(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	for key, want := range bodies {
		entry, sm, err := s.headServed("b", key)
		if err != nil {
			t.Fatal(err)
		}
		rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
		var got []byte
		for {
			d, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				rd.close()
				t.Fatalf("%s: %v", key, err)
			}
			got = append(got, d...)
		}
		rd.close()
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: read back %d bytes that differ from the %d written", key, len(got), len(want))
		}
	}
}

func df22Init(t *testing.T, dir string, r *df22Remote, prefix string) {
	t.Helper()
	if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: prefix, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	df38Manage(t, dir) // collection needs a managed repository (DF38)
}

func TestDF22RemoteOffloadReadRecallCollect(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 16, 1_200_000)
	df22Init(t, dir, r, "stores/one")

	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	rep, err := s.remoteOffload(opt)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Packs < 8 || rep.Bundles == 0 || rep.Objects >= rep.Packs || rep.VerifyBytes != rep.ObjectBytes {
		t.Fatalf("offload report: %+v", rep)
	}
	t.Logf("offload: %+v", rep)
	if !strings.Contains(strings.Join(s.formatSnapshot().Features, ","), remotePackFeature) {
		t.Fatal("offload did not raise the remotepack feature")
	}
	df22ReadAll(t, s, bodies)
	s.Close()

	// Reopen: the stubs carry the index, so opening makes no remote request.
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := rs.snapshot()
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d := remoteStatsDelta(rs.snapshot(), before); d.Gets+d.Heads+d.Lists != 0 {
		t.Fatalf("open made remote requests: %+v", d)
	}
	st := s.remoteStatus()
	if st.RemotePacks != rep.Packs || st.LocalCold != rep.KeptMetadata {
		t.Fatalf("status after reopen: %+v", st)
	}
	df22ReadAll(t, s, bodies)
	if d := remoteStatsDelta(rs.snapshot(), before); d.Gets == 0 {
		t.Fatal("reads after reopen fetched nothing remotely")
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %+v %v", res, err)
	}

	// Recall brings every pack back and retires the sidecars; collection
	// deletes the objects only after the grace period.
	if _, err := s.remoteRecall(nil, true); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadPacks(); err != nil {
		t.Fatal(err)
	}
	if st := s.remoteStatus(); st.RemotePacks != 0 || st.Retired != rep.Packs {
		t.Fatalf("status after recall: %+v", st)
	}
	df22ReadAll(t, s, bodies)
	kept, err := s.remoteCollect(time.Hour, true)
	if err != nil || len(kept.Deleted) != 0 || kept.Kept != rep.Objects {
		t.Fatalf("collect within grace: %+v %v", kept, err)
	}
	gone, err := s.remoteCollect(0, true)
	if err != nil || len(gone.Deleted) != rep.Objects || gone.RetiredSidecars != rep.Packs {
		t.Fatalf("collect after grace: %+v %v", gone, err)
	}
	left, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.remote*"))
	if len(left) != 0 {
		t.Fatalf("sidecars left: %v", left)
	}
	s.Close()
}

// df22Fault wraps the remote endpoint and damages the next n ranged GETs.
type df22Fault struct {
	upstream string
	mu       sync.Mutex
	mode     string
	n        int
	served   atomic.Int64
}

func (f *df22Fault) set(mode string, n int) {
	f.mu.Lock()
	f.mode, f.n = mode, n
	f.mu.Unlock()
}

func (f *df22Fault) take(r *http.Request) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method != http.MethodGet || r.Header.Get("Range") == "" || f.n == 0 {
		return ""
	}
	f.n--
	return f.mode
}

func (f *df22Fault) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mode := f.take(r)
	body, _ := io.ReadAll(r.Body)
	out, _ := http.NewRequest(r.Method, f.upstream+r.URL.RequestURI(), bytes.NewReader(body))
	out.Header = r.Header.Clone()
	out.Host = r.Host
	if mode == "ignore" {
		out.Header.Del("Range")
	}
	resp, err := http.DefaultTransport.RoundTrip(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	f.served.Add(1)
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	switch mode {
	case "429", "500", "416":
		code, _ := strconv.Atoi(mode)
		w.WriteHeader(code)
		return
	case "badrange":
		var a, b, size int64
		fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &a, &b, &size)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", a+1, b+1, size))
	case "short":
		w.WriteHeader(resp.StatusCode)
		w.Write(data[:len(data)/2])
		panic(http.ErrAbortHandler) // drop the connection mid-body
	case "long":
		w.Header().Del("Content-Length")
		data = append(data, "trailing garbage"...)
	case "corrupt":
		data = bytes.Clone(data)
		data[len(data)/2] ^= 0x5a
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(data)
}

func TestDF22RemoteRangeFaults(t *testing.T) {
	r := newDF22Remote(t)
	fault := &df22Fault{upstream: r.url}
	proxy := httptest.NewServer(fault)
	t.Cleanup(proxy.Close)
	dir, bodies := df22Store(t, 6, 1_200_000)
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err)
	}
	rs, _ := remoteStoreFor(dir)
	var b *remoteBody
	for _, p := range s.packSnap().packs {
		if b = remoteBodyAt(p.path); b != nil {
			break
		}
	}
	if b == nil {
		t.Fatal("no remote pack")
	}
	key, size := b.side.Key, b.side.ObjectSize
	whole := make([]byte, size)
	if err := rs.readAt(key, size, whole, 0, false); err != nil {
		t.Fatal(err)
	}
	read := func(off, n int64) ([]byte, error) {
		p := make([]byte, n)
		return p, rs.readAt(key, size, p, off, false)
	}
	for _, c := range []struct {
		mode    string
		n       int
		ok      bool
		message string
	}{
		{"ignore", 1, false, "ignored the Range"},
		{"badrange", 1, false, "does not answer"},
		{"long", 1, false, "longer than"},
		{"416", 1, false, "not satisfiable"},
		{"short", 1, true, ""},
		{"429", 2, true, ""},
		{"500", 2, true, ""},
		{"500", 99, false, "status 500"},
	} {
		fault.set(c.mode, c.n)
		retries := rs.stats.Retries.Load()
		got, err := read(1000, 70_000)
		fault.set("", 0)
		if c.ok {
			if err != nil || !bytes.Equal(got, whole[1000:71_000]) {
				t.Fatalf("%s: %v", c.mode, err)
			}
			if rs.stats.Retries.Load() == retries {
				t.Fatalf("%s: succeeded without a retry", c.mode)
			}
		} else if err == nil || !strings.Contains(err.Error(), c.message) {
			t.Fatalf("%s: want error %q, got %v", c.mode, c.message, err)
		}
	}
	// A corrupt body is only bytes to the range reader; the record digest
	// refuses it, so the object read fails and never returns other bytes.
	fault.set("corrupt", 1<<20)
	for key, want := range bodies {
		entry, sm, _ := s.headServed("b", key)
		rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
		var got []byte
		var rerr error
		for {
			d, err := rd.next()
			if err != nil {
				if err != io.EOF {
					rerr = err
				}
				break
			}
			got = append(got, d...)
		}
		rd.close()
		if rerr == nil || bytes.Equal(got, want) && rerr == nil {
			t.Fatalf("%s: corrupt remote body read without error", key)
		}
	}
	fault.set("", 0)
}

// df22Crash runs fn and expects it to stop at hook point (its count-th firing).
func df22Crash(t *testing.T, point string, count int, fn func()) {
	t.Helper()
	old := testHook
	defer func() { testHook = old }()
	n := 0
	testHook = func(p string) {
		if p == point {
			if n++; n == count {
				panic(simulatedCrash{point: p})
			}
		}
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s was never reached", point)
		} else if _, ok := r.(simulatedCrash); !ok {
			panic(r)
		}
	}()
	fn()
}

func TestDF22RemoteOffloadCrashes(t *testing.T) {
	df167OneObject(t) // the counts below are those of the object the cut hits
	r := newDF22Remote(t)
	for _, c := range []struct {
		point          string
		count          int
		remote, orphan int // packs left remote; objects collect deletes as unreferenced
		pending        int
	}{
		{hookRemoteAfterUpload, 1, 0, 1, 0},
		{hookRemoteVerified, 1, 0, 1, 0},
		{hookRemoteAfterSidecar, 1, 0, 1, 1},
		{hookRemoteAfterStub, 2, 2, 0, 0}, // two members of the first bundle published
	} {
		t.Run(c.point, func(t *testing.T) {
			dir, bodies := df22Store(t, 8, 1_200_000)
			df22Init(t, dir, r, "crash/"+strings.ReplaceAll(c.point, "-", ""))
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
			df22Crash(t, c.point, c.count, func() { s.remoteOffload(opt) })
			s.Close()
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if st := s.remoteStatus(); st.RemotePacks != c.remote {
				t.Fatalf("remote packs after crash: %+v", st)
			}
			df22ReadAll(t, s, bodies)
			rep, err := s.remoteCollect(0, true)
			if err != nil || len(rep.Deleted) != c.orphan || rep.PendingCleared != c.pending {
				t.Fatalf("collect: %+v %v", rep, err)
			}
			// The interrupted offload completes on the next run.
			again, err := s.remoteOffload(opt)
			if err != nil {
				t.Fatal(err)
			}
			s.reloadPacks()
			if st := s.remoteStatus(); st.LocalCold != again.KeptMetadata {
				t.Fatalf("after rerun: %+v", st)
			}
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %+v %v", res, err)
			}
		})
	}
}

func TestDF22RemoteRetireThroughGC(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1_200_000)
	df22Init(t, dir, r, "gc")
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow = true, 0 // one object per pack
	rep, err := s.remoteOffload(opt)
	if err != nil {
		t.Fatal(err)
	}
	var dead []string
	for key := range bodies {
		if len(dead) < 3 {
			if err := s.DeleteObject("b", key); err != nil {
				t.Fatal(err)
			}
			dead = append(dead, key)
			delete(bodies, key)
		}
	}
	s.Close()
	zero := 0
	if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); err != nil {
		t.Fatal(err)
	}
	res, err := gcCollect(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("gc: %+v", res)
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st := s.remoteStatus()
	if st.Retired == 0 || st.RemotePacks+st.Retired != rep.Packs {
		t.Fatalf("after gc: %+v", st)
	}
	df22ReadAll(t, s, bodies)
	c, err := s.remoteCollect(0, true)
	if err != nil || len(c.Deleted) != st.Retired || c.LiveObjects != st.RemotePacks {
		t.Fatalf("collect: %+v %v", c, err)
	}
	df22ReadAll(t, s, bodies)
}

func TestDF22RemoteMultipartAndCredentials(t *testing.T) {
	df167OneObject(t) // one upload is interrupted, the others never start
	r := newDF22Remote(t)
	old := remotePartBytes
	remotePartBytes = 5 << 20
	t.Cleanup(func() { remotePartBytes = old })
	dir, bodies := df22Store(t, 8, 2_500_000) // three historical 2.5 MB versions per key: one 7.5 MB bundle each
	df22Init(t, dir, r, "mp")
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 4<<20, 12<<20
	// An upload interrupted before completion is aborted by collect.
	df22Crash(t, hookRemoteBeforeComplete, 1, func() { s.remoteOffload(opt) })
	if n, err := s.remoteCollect(0, false); err != nil || n.AbortedUploads != 1 {
		t.Fatalf("stale upload not found: %+v %v", n, err)
	}
	rep, err := s.remoteOffload(opt)
	// The rerun completes the interrupted upload from the parts it holds (DF167).
	if err != nil || rep.Remote.Posts != 1 || rep.ResumedBytes <= remotePartBytes {
		t.Fatalf("multipart offload: %+v %v", rep, err)
	}
	df22ReadAll(t, s, bodies)
	s.Close()

	// Without credentials the store still opens; remote reads fail closed.
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "")
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for key := range bodies {
		entry, sm, err := s.headServed("b", key)
		if err != nil {
			t.Fatal(err)
		}
		rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
		_, err = rd.next()
		rd.close()
		if err == nil || !strings.Contains(err.Error(), "ZEROS3_REMOTE") {
			t.Fatalf("read without credentials: %v", err)
		}
		break
	}
}

// FuzzDF22ContentRange: only the exact interval and size are accepted.
func FuzzDF22ContentRange(f *testing.F) {
	f.Add("bytes 0-99/100", int64(0), int64(100), int64(100))
	f.Add("bytes 10-19/100", int64(10), int64(10), int64(100))
	f.Add("bytes 10-19/*", int64(10), int64(10), int64(100))
	f.Add("bytes 010-19/100", int64(10), int64(10), int64(100))
	f.Fuzz(func(t *testing.T, h string, off, n, size int64) {
		err := checkContentRange(h, off, n, size)
		if err == nil && h != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, size) {
			t.Fatalf("accepted %q for %d+%d/%d", h, off, n, size)
		}
	})
}

// FuzzDF22Sidecar: a sidecar that validates names a well-formed key and an
// extent inside its object.
func FuzzDF22Sidecar(f *testing.F) {
	id := strings.Repeat("ab", 32)
	f.Add(`{"version":1,"id":"` + id + `","key":"packs/` + id + `.pack","offset":0,"size":200,"index_offset":16,"object_size":200}`)
	f.Add(`{"version":1,"id":"` + id + `","key":"bundles/` + id + `.zrb","offset":100,"size":200,"index_offset":120,"object_size":300}`)
	f.Fuzz(func(t *testing.T, data string) {
		var c remoteSidecar
		if json.Unmarshal([]byte(data), &c) != nil || c.validate() != nil {
			return
		}
		if !remoteObjectKeyOK(c.Key) || c.Offset < 0 || c.Offset+c.Size > c.ObjectSize || c.IndexOffset < packHeaderSize ||
			c.IndexOffset > c.Size-packFooterSize || strings.Contains(c.Key, "..") {
			t.Fatalf("invalid sidecar accepted: %+v", c)
		}
	})
}
