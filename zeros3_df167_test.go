package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df167OneObject makes offloads stage one object after the other.
func df167OneObject(t *testing.T) {
	old := remoteOffloadObjects
	remoteOffloadObjects = 1
	t.Cleanup(func() { remoteOffloadObjects = old })
}

// df167Link relays to the endpoint, counts body bytes, and breaks as told.
type df167Link struct {
	upstream  string
	puts      atomic.Int64 // object and part uploads
	sent, got atomic.Int64
	cut       atomic.Int64 // > 0: the link is dead once so many body bytes passed (sent and got)
	drop      atomic.Int64 // > 0: a response body breaks after so many bytes, once per request
	whole     atomic.Bool  // ranges are ignored
	noLists   atomic.Bool  // multipart listings are refused
	busyPart  atomic.Int64 // > 0: this part is answered 503
}

func (l *df167Link) dead() bool { c := l.cut.Load(); return c > 0 && l.sent.Load()+l.got.Load() >= c }

func (l *df167Link) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if l.dead() {
		panic(http.ErrAbortHandler)
	}
	if r.Method == http.MethodPut {
		l.puts.Add(1)
		l.sent.Add(int64(len(body)))
	}
	if n := l.busyPart.Load(); n > 0 && r.URL.Query().Get("partNumber") == strconv.FormatInt(n, 10) {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if l.noLists.Load() && r.Method == http.MethodGet && r.URL.Query().Has("uploadId") {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	out, _ := http.NewRequest(r.Method, l.upstream+r.URL.RequestURI(), bytes.NewReader(body))
	out.Header, out.Host = r.Header.Clone(), r.Host
	if l.whole.Load() {
		out.Header.Del("Range")
	}
	resp, err := http.DefaultTransport.RoundTrip(out)
	if err != nil {
		panic(http.ErrAbortHandler)
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	buf, n := make([]byte, 32<<10), int64(0)
	for {
		k, err := resp.Body.Read(buf)
		if r.Method == http.MethodGet {
			l.got.Add(int64(k))
		}
		if d := l.drop.Load(); l.dead() || d > 0 && n+int64(k) > d {
			panic(http.ErrAbortHandler)
		}
		w.Write(buf[:k])
		if n += int64(k); err != nil {
			return
		}
	}
}

// df167Store is a store of cold packs behind a link: singles of 2.5 MB, and
// bundles of up to three packs of 1.2 MB when below is above their size.
func df167Store(t *testing.T, objects, size int, managed bool) (string, map[string][]byte, *df167Link, *df22Remote) {
	t.Helper()
	r := newDF22Remote(t)
	l := &df167Link{upstream: r.url}
	srv := httptest.NewServer(l)
	t.Cleanup(srv.Close)
	dir, bodies := df22Store(t, objects, size)
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: r.bucket, Prefix: "df167", Region: "us-east-1"}))
	if managed {
		df38Manage(t, dir)
	}
	return dir, bodies, l, r
}

func df167Opt() RemoteOffloadOptions {
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	return opt
}

func df167Open(t *testing.T, dir string) *Store {
	t.Helper()
	closeRemoteStore(dir)
	s, err := OpenStore(dir)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func df167Exact(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	mustOK(t, s.reloadPacks())
	df22ReadAll(t, s, bodies)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %+v %v", res, err)
	}
}

func df167Staging(t *testing.T, dir string) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(tierTmpDir(dir, tierCold), "*"))
	mustOK(t, err)
	return left
}

// Packs that come back from the remote and leave again are found there: single
// packs under their id, bundled ones in their old bundle, alone or together.
func TestDF167ReturningPacksAreNotSentAgain(t *testing.T) {
	dir, bodies, l, r := df167Store(t, 16, 1_200_000, true)
	s := df167Open(t, dir)
	first, err := s.remoteOffload(df167Opt())
	if err != nil || first.Bundles == 0 || first.Objects == first.Bundles || first.ReusedObjects != 0 {
		t.Fatalf("offload: %+v %v", first, err)
	}
	mustOK(t, s.reloadPacks())
	_, err = s.remoteRecall(nil, true)
	mustOK(t, err)
	df167Exact(t, s, bodies)
	l.puts.Store(0)
	again, err := s.remoteOffload(df167Opt())
	if err != nil || l.puts.Load() != 0 || again.ReusedObjects != first.Objects || again.Objects != first.Objects || again.VerifyBytes != first.ObjectBytes {
		t.Fatalf("offload after recall: %d PUTs, %+v %v", l.puts.Load(), again, err)
	}
	mustOK(t, s.reloadPacks())

	// One member of a bundle comes back while the others stay.
	member := func() (id, key string) {
		for _, p := range s.packSnap().packs {
			if b := remoteBodyAt(p.path); b != nil && strings.HasPrefix(b.side.Key, "bundles/") && b.side.Offset > 0 {
				return p.id, b.side.Key
			}
		}
		t.Fatal("no bundled pack")
		return
	}
	id, key := member()
	_, err = s.remoteRecall([]string{id}, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	one, err := s.remoteOffload(df167Opt())
	if err != nil || one.Packs != 1 || one.ReusedObjects != 1 || l.puts.Load() != 0 {
		t.Fatalf("one member back into its bundle: %+v %v", one, err)
	}
	mustOK(t, s.reloadPacks())
	if side, err := readRemoteSidecar(filepath.Join(tierPackDir(dir, tierCold), id+remoteSidecarSuffix)); err != nil || side.Key != key || side.Offset == 0 {
		t.Fatalf("sidecar %+v %v", side, err)
	}
	c, err := s.remoteCollect(0, true)
	if err != nil || len(c.Deleted) != 0 || c.LiveObjects != first.Objects {
		t.Fatalf("collect: %+v %v", c, err)
	}
	df167Exact(t, s, bodies)

	// A bundle that lost a pack for good is not kept alive for the rest.
	id, key = member()
	_, err = s.remoteRecall(nil, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	opt := df167Opt()
	for _, p := range s.packSnap().packs {
		if p.tier == tierCold && p.id != id {
			opt.IDs = append(opt.IDs, p.id)
		}
	}
	rest, err := s.remoteOffload(opt)
	if err != nil || rest.ReusedObjects != first.Objects-1 || l.puts.Load() == 0 {
		t.Fatalf("a bundle with a missing member: %+v %v", rest, err)
	}
	c, err = s.remoteCollect(0, true)
	if err != nil || !slices.Equal(c.Deleted, []string{key}) {
		t.Fatalf("collect: %+v %v", c, err)
	}
	df167Exact(t, s, bodies)

	// The member returns only to an object that is right as a whole: here the trailer is not.
	id, key = member()
	_, err = s.remoteRecall([]string{id}, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	size, err := rs.head(context.Background(), key)
	mustOK(t, err)
	obj := make([]byte, size)
	mustOK(t, rs.readAt(key, size, obj, 0, false))
	bad := bytes.Clone(obj)
	bad[len(bad)-1] ^= 1
	_, err = r.store.PutObject(r.bucket, rs.fullKey(key), bad, "", nil)
	mustOK(t, err)
	opt = df167Opt()
	opt.IDs = []string{id}
	if one, err = s.remoteOffload(opt); err != nil || one.Packs != 1 || one.ReusedObjects != 0 {
		t.Fatalf("back into a damaged bundle: %+v %v", one, err)
	}
	_, err = r.store.PutObject(r.bucket, rs.fullKey(key), obj, "", nil)
	mustOK(t, err)
	rs.invalidate(key, 0, size)
	df167Exact(t, s, bodies)
}

// An object found under the right name is believed no more than an upload: other
// bytes, another length or a vanished bundle are replaced, and nothing is
// published over an object that keeps reading back wrong.
func TestDF167FoundObjectsAreProven(t *testing.T) {
	dir, bodies, l, r := df167Store(t, 8, 1_200_000, true)
	s := df167Open(t, dir)
	rep, err := s.remoteOffload(df167Opt())
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	_, err = s.remoteRecall(nil, true)
	mustOK(t, err)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	objs, err := rs.list(context.Background(), "")
	mustOK(t, err)
	damaged, bundles := 0, 0
	for _, o := range objs {
		if !remoteObjectKeyOK(o.Key) {
			continue
		}
		bad := make([]byte, o.Size)
		if strings.HasPrefix(o.Key, "bundles/") {
			if bundles++; bundles == 2 {
				mustOK(t, rs.del(context.Background(), o.Key, ""))
				damaged++
				continue
			}
		} else if damaged%2 == 1 {
			bad = bad[:o.Size-1]
		}
		_, err := r.store.PutObject(r.bucket, rs.fullKey(o.Key), bad, "", nil)
		mustOK(t, err)
		damaged++
	}
	if damaged != rep.Objects || bundles == 0 {
		t.Fatalf("%d of %d objects damaged, %d bundles", damaged, rep.Objects, bundles)
	}
	l.puts.Store(0)
	again, err := s.remoteOffload(df167Opt())
	if err != nil || again.ReusedObjects != 0 || l.puts.Load() < int64(rep.Objects) {
		t.Fatalf("offload over damaged objects: %d PUTs, %+v %v", l.puts.Load(), again, err)
	}
	df167Exact(t, s, bodies)
}

// A pack with a damaged record stays local, whether its object has to be sent or
// is there from before, and the others leave.
func TestDF167DamagedPackStaysLocal(t *testing.T) {
	for _, there := range []bool{false, true} {
		dir, _, _, _ := df167Store(t, 8, 1_200_000, true)
		s := df167Open(t, dir)
		opt := df167Opt()
		if there {
			_, err := s.remoteOffload(opt)
			mustOK(t, err)
			mustOK(t, s.reloadPacks())
			_, err = s.remoteRecall(nil, true)
			mustOK(t, err)
			mustOK(t, s.reloadPacks())
		}
		all, err := s.remoteOffload(func() RemoteOffloadOptions { o := opt; o.Apply = false; return o }())
		mustOK(t, err)
		var bad packInfo
		for _, p := range s.packSnap().packs {
			if p.tier == tierCold && p.size > bad.size {
				one := opt
				one.Apply, one.IDs = false, []string{p.id}
				if rep, err := s.remoteOffload(one); err == nil && rep.Packs == 1 {
					bad = p
				}
			}
		}
		f, err := os.OpenFile(bad.path, os.O_RDWR, 0)
		mustOK(t, err)
		var b [1]byte
		_, err = f.ReadAt(b[:], bad.size/2)
		mustOK(t, err)
		b[0] ^= 1
		_, err = f.WriteAt(b[:], bad.size/2)
		mustOK(t, err)
		f.Close()
		_, err = s.remoteOffload(opt)
		if err == nil || !strings.Contains(err.Error(), "does not hash to its id") || remoteBodyAt(bad.path) != nil || isRemoteStub(bad.path) {
			t.Fatalf("there %v: a damaged pack of %d left: %v", there, all.Packs, err)
		}
		if left := df167Staging(t, dir); len(left) != 0 {
			t.Fatalf("staging left: %v", left)
		}
	}
}

// A cut at any step of an offload with several objects under way loses nothing,
// and the next run sends only what the remote does not hold.
func TestDF167CutsKeepFinishedSteps(t *testing.T) {
	for _, point := range []string{hookRemoteAfterUpload, hookRemoteVerified, hookRemoteAfterSidecar, hookRemoteAfterStub} {
		t.Run(point, func(t *testing.T) {
			// Installed before the endpoint starts and removed after it stops: it reads the hook too.
			var armed atomic.Bool
			var n atomic.Int64
			old := testHook
			t.Cleanup(func() { testHook = old })
			testHook = func(p string) {
				if p == point && armed.Load() && n.Add(1) == 2 {
					panic(simulatedCrash{point: p})
				}
			}
			dir, bodies, l, _ := df167Store(t, 12, 1_200_000, true)
			s := df167Open(t, dir)
			armed.Store(true)
			func() {
				defer func() {
					if _, ok := recover().(simulatedCrash); !ok {
						t.Fatal("no cut")
					}
				}()
				s.remoteOffload(df167Opt())
			}()
			armed.Store(false)
			sent := l.puts.Load()
			s.Close()
			s = df167Open(t, dir)
			df167Exact(t, s, bodies)
			rep, err := s.remoteOffload(df167Opt())
			if err != nil || rep.ReusedObjects < 1 || sent < 2 {
				t.Fatalf("rerun after %d PUTs: %+v %v", sent, rep, err)
			}
			mustOK(t, s.reloadPacks())
			if st := s.remoteStatus(); st.LocalCold != rep.KeptMetadata {
				t.Fatalf("after the rerun: %+v", st)
			}
			if left := df167Staging(t, dir); len(left) != 0 {
				t.Fatalf("staging left: %v", left)
			}
			df167Exact(t, s, bodies)
			c, err := s.remoteCollect(0, true)
			if err != nil || c.LiveObjects == 0 {
				t.Fatalf("collect: %+v %v", c, err)
			}
			df167Exact(t, s, bodies)
		})
	}
}

// A takeover while several objects are staged publishes none of them.
func TestDF167FenceCoversTheBatch(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "df167f", 4, 0)
	art := filepath.Join(t.TempDir(), "art")
	df38Backup(t, dir, art)
	for i := range 3 {
		df142LateWrite(t, dir, "late"+string(rune('a'+i)), df142Body(uint64(i+10), 1_100_000))
	}
	owner := filepath.Join(t.TempDir(), "owner")
	var once sync.Once
	var verified atomic.Int64
	withTestHook(t, func(point string) {
		if point == hookRemoteVerified {
			verified.Add(1)
			once.Do(func() { df38Restore(t, art, owner, remoteRoleOwner) })
		}
	})
	rep, err := df142Offload(t, dir)
	withTestHook(t, nil)
	if err == nil || !strings.Contains(err.Error(), "ownership moved") || verified.Load() < 1 || rep.StubBytes != 0 {
		t.Fatalf("offload across a takeover: %d verified, %+v %v", verified.Load(), rep, err)
	}
	for i := range 3 {
		df142Expect(t, dir, "late"+string(rune('a'+i)), df142Body(uint64(i+10), 1_100_000))
	}
	if left := df167Staging(t, dir); len(left) != 0 {
		t.Fatalf("staging left: %v", left)
	}
}

// A broken multipart upload goes on with the parts the endpoint lists and that
// have the right bytes; without a listing, or without a collector, it starts over.
func TestDF167UploadGoesOn(t *testing.T) {
	old := remotePartBytes
	remotePartBytes = 5 << 20
	t.Cleanup(func() { remotePartBytes = old })
	for _, c := range []struct {
		name             string
		managed, noLists bool
		badPart, busy    bool
		resumed          int64
	}{{"managed", true, false, false, false, 10 << 20}, {"wrong part", true, false, true, false, 5 << 20}, {"no listing", true, true, false, false, 0},
		{"managed, busy", true, false, false, true, 10 << 20}, {"unmanaged, busy", false, false, false, true, 0}} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies, l, r := df167Store(t, 1, 14_000_000, c.managed)
			oldParts := remoteUploadParts
			remoteUploadParts = 1
			t.Cleanup(func() { remoteUploadParts = oldParts })
			s := df167Open(t, dir)
			opt := df167Opt()
			dry := opt
			dry.Apply = false
			for _, p := range s.packSnap().packs { // one pack of three parts
				if dry.IDs = []string{p.id}; p.tier == tierCold && p.size > 10<<20 && len(opt.IDs) == 0 {
					if rep, err := s.remoteOffload(dry); err == nil && rep.Packs == 1 {
						opt.IDs = dry.IDs
					}
				}
			}
			l.sent.Store(0)
			l.got.Store(0)
			if c.busy {
				l.busyPart.Store(3)
			} else {
				l.cut.Store(10 << 20)
			}
			rep, err := s.remoteOffload(opt)
			if err == nil || rep.Objects != 1 || rep.StubBytes != 0 {
				t.Fatalf("offload over a dead link: %+v %v", rep, err)
			}
			l.cut.Store(0)
			l.busyPart.Store(0)
			l.noLists.Store(c.noLists)
			rs, err := remoteStoreFor(dir)
			mustOK(t, err)
			ups, err := rs.openUploads(context.Background())
			mustOK(t, err)
			if want := map[bool]int{true: 1}[c.managed]; len(ups) != want { // nothing collects in an unmanaged repository
				t.Fatalf("%d uploads open, want %d", len(ups), want)
			}
			if c.badPart {
				if _, err := r.store.UploadPart(r.bucket, rs.fullKey(ups[0].key), ups[0].id, 1, make([]byte, 5<<20)); err != nil {
					t.Fatal(err)
				}
			}
			l.sent.Store(0)
			rep, err = s.remoteOffload(opt)
			if err != nil || rep.ResumedBytes != c.resumed || l.sent.Load() != rep.ObjectBytes-c.resumed {
				t.Fatalf("rerun sent %d: %+v %v", l.sent.Load(), rep, err)
			}
			df167Exact(t, s, bodies)
		})
	}
}

// A whole-object read whose answers break goes on where each stopped; an
// endpoint without ranges makes it start over; bytes are never delivered twice.
func TestDF167ReadGoesOn(t *testing.T) {
	dir, _, l, r := df167Store(t, 1, 1000, false)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	data := df142Body(5, 9_000_000)
	_, err = r.store.PutObject(r.bucket, rs.fullKey("packs/x"), data, "", nil)
	mustOK(t, err)
	read := func() ([]byte, int, error) {
		var out *bytes.Buffer
		starts := 0
		err := rs.stream(context.Background(), "packs/x", int64(len(data)), func() io.Writer { starts++; out = new(bytes.Buffer); return out })
		if out == nil {
			out = new(bytes.Buffer)
		}
		return out.Bytes(), starts, err
	}
	l.drop.Store(1_300_000) // seven answers, more than one request may retry
	l.got.Store(0)
	if got, starts, err := read(); err != nil || starts != 1 || !bytes.Equal(got, data) || l.got.Load() > int64(len(data))+8*(1<<20) {
		t.Fatalf("broken answers: %d bytes, %d starts, %d on the link, %v", len(got), starts, l.got.Load(), err)
	}
	l.whole.Store(true)
	if _, starts, err := read(); err == nil || starts < 2 {
		t.Fatalf("no ranges and broken answers: %d starts, %v", starts, err)
	}
	l.drop.Store(0)
	if got, _, err := read(); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("no ranges: %v", err)
	}
	l.whole.Store(false)
	for _, n := range []int64{int64(len(data)) - 1, int64(len(data)) + 1} {
		if err := rs.stream(context.Background(), "packs/x", n, func() io.Writer { return io.Discard }); err == nil {
			t.Fatalf("an object of another length passed as %d bytes", n)
		}
	}
}

// A recall goes on behind what it had written, takes what the caches hold, and
// survives either being wrong. A cut before the rename costs no byte twice.
func TestDF167RecallGoesOn(t *testing.T) {
	old := remoteScanWindow
	remoteScanWindow = 256 << 10
	t.Cleanup(func() { remoteScanWindow = old })
	dir, bodies, l, _ := df167Store(t, 1, 6_000_000, true)
	s := df167Open(t, dir)
	_, err := s.remoteOffload(df167Opt())
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	p := df80RemotePack(t, s)
	stage := s.recallStaging(p)
	cut := func() int64 {
		l.got.Store(0)
		l.sent.Store(0)
		l.cut.Store(p.size / 2)
		if _, err := s.remoteRecall([]string{p.id}, true); err == nil {
			t.Fatal("recall over a dead link")
		}
		l.cut.Store(0)
		l.got.Store(0)
		fi, err := os.Stat(stage)
		if err != nil || fi.Size() < p.size/8 {
			t.Fatalf("stage %v %v", fi, err)
		}
		return fi.Size()
	}
	back := func(what string, atMost int64) {
		t.Helper()
		if _, err := s.remoteRecall([]string{p.id}, true); err != nil || l.got.Load() > atMost {
			t.Fatalf("%s: fetched %d, at most %d: %v", what, l.got.Load(), atMost, err)
		}
		if left := df167Staging(t, dir); len(left) != 0 {
			t.Fatalf("%s: staging left: %v", what, left)
		}
		df167Exact(t, s, bodies)
		if _, err := s.remoteOffload(df167Opt()); err != nil {
			t.Fatal(err)
		}
		mustOK(t, s.reloadPacks())
		l.got.Store(0)
	}
	had := cut()
	back("after a cut", p.size-had+4096)

	had = cut()
	f, err := os.OpenFile(stage, os.O_RDWR, 0)
	mustOK(t, err)
	_, err = f.WriteAt(make([]byte, 4096), had-4096)
	mustOK(t, err)
	f.Close()
	back("a torn stage", 2*p.size)

	mustOK(t, os.WriteFile(stage, make([]byte, p.size+1), 0o600))
	back("a stage longer than the pack", p.size+4096)

	b := remoteBodyAt(p.path)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	rs.invalidate(b.side.Key, 0, b.side.ObjectSize)
	half := make([]byte, 3<<20)
	mustOK(t, rs.readAt(b.side.Key, b.side.ObjectSize, half, 0, false))
	rs.seed(b.side.Key, b.side.ObjectSize, 0, half)
	l.got.Store(0)
	back("cached pages", p.size-(3<<20)+remotePageBytes)

	half[1<<20] ^= 1
	rs.invalidate(b.side.Key, 0, b.side.ObjectSize)
	rs.seed(b.side.Key, b.side.ObjectSize, 0, half)
	l.got.Store(0)
	back("a wrong cached page", 2*p.size)

	whole := make([]byte, p.size)
	f, err = os.Open(p.path)
	mustOK(t, err)
	_, err = remoteBodyAt(p.path).readAt(f, whole, 0, false)
	mustOK(t, err)
	f.Close()
	mustOK(t, os.WriteFile(stage, whole, 0o600))
	l.got.Store(0)
	back("a cut before the rename", 0)
}

// Small packs a user recalled stay local under an online offload as long as new
// ones would, then return to their bundle.
func TestDF167RecalledSmallPacksAreHeld(t *testing.T) {
	dir, bodies, l, _ := df167Store(t, 8, 1_200_000, true)
	s := df167Open(t, dir)
	opt := df167Opt()
	opt.BundleTarget = 8 << 20
	rep, err := s.remoteOffload(opt)
	if err != nil || rep.Bundles == 0 {
		t.Fatalf("offload: %+v %v", rep, err)
	}
	mustOK(t, s.reloadPacks())
	var ids []string
	var key string
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && strings.HasPrefix(b.side.Key, "bundles/") && (key == "" || key == b.side.Key) {
			key, ids = b.side.Key, append(ids, p.id)
		}
	}
	_, err = s.remoteRecall(ids, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	opt.online, opt.ctx = true, context.Background()
	l.puts.Store(0)
	held, err := s.remoteOffload(opt)
	if err != nil || held.HeldPacks != len(ids) || held.Packs != 0 || held.heldDue.Before(time.Now()) {
		t.Fatalf("held: %+v %v", held, err)
	}
	late := maintNow
	maintNow = func() time.Time { return time.Now().Add(remoteBundleHold + time.Minute) }
	t.Cleanup(func() { maintNow = late })
	due, err := s.remoteOffload(opt)
	if err != nil || due.Packs != len(ids) || due.ReusedObjects != 1 || l.puts.Load() != 0 {
		t.Fatalf("due: %+v %v", due, err)
	}
	df167Exact(t, s, bodies)
}

// The stream proof accepts exactly the pack's bytes, however they are cut.
func TestDF167StreamProof(t *testing.T) {
	dir, _ := df22Store(t, 1, 1_200_000)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for _, p := range s.packSnap().packs {
		data, err := os.ReadFile(p.path)
		mustOK(t, err)
		try := func(b []byte, step int) bool {
			proof, _, err := newPackStreamProof(bytes.NewReader(data), p.size, p.id)
			mustOK(t, err)
			for len(b) > 0 {
				n := min(step, len(b))
				proof.Write(b[:n])
				b = b[n:]
			}
			return proof.ok()
		}
		for _, step := range []int{1000, 65537, len(data)} {
			if !try(data, step) {
				t.Fatalf("the pack itself refused at %d", step)
			}
		}
		for _, at := range []int{0, packHeaderSize, len(data) / 2, len(data) - packFooterSize - 1, len(data) - packFooterSize, len(data) - 1} {
			bad := bytes.Clone(data)
			bad[at] ^= 1
			if try(bad, 65537) {
				t.Fatalf("a changed byte %d passed", at)
			}
		}
		if try(data[:len(data)-1], 65537) || try(append(bytes.Clone(data), 0), 65537) {
			t.Fatal("another length passed")
		}
	}
}
