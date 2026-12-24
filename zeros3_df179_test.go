package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df179Take(t *testing.T, s *Store, series string, ms ...CaptureMember) *CaptureResult {
	t.Helper()
	req := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7(), Members: ms}
	if series == "" {
		req.Series, req.New, req.Name = newUUIDv7(), true, "app"
	}
	r, err := s.CaptureTake(req, nil)
	mustOK(t, err)
	return r
}

func df179Session(t *testing.T, s *Store, vol string) *volHandle {
	t.Helper()
	h, err := s.volHandleOpen(volOpenRequest{Volume: vol, Mode: "write", TTL: 60})
	mustOK(t, err)
	t.Cleanup(func() { s.volHandles.close(h) })
	return h
}

func df179Volume(t *testing.T, s *Store, size int64) string {
	t.Helper()
	v, err := s.VolumeCreate(size, VolumeGeometry{4096, 16})
	mustOK(t, err)
	return v.Volume
}

// One writer walks through all members, each write after the last was acknowledged; nothing is flushed. Every capture
// must show a state between two of its writes. One volume checkpoints all the time, and others write beside it.
func TestDF179OneInstant(t *testing.T) {
	layer := volLayerBytes
	volLayerBytes = 256 << 10
	defer func() { volLayerBytes = layer }()
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	va, vb := df179Volume(t, s, 8<<20), df179Volume(t, s, 8<<20)
	a, b := df179Session(t, s, va).sess, df179Session(t, s, vb).sess
	w := df150New(t, s)
	df150Put(t, w, "n", make([]byte, 8))
	tree := df150Commit(t, w).Tree
	put := func(n uint64) error {
		_, err := s.PutObject("b", "app/n", binary.BigEndian.AppendUint64(nil, n), "", nil)
		return err
	}
	mustOK(t, put(0))

	var stop atomic.Bool
	var wg sync.WaitGroup
	fail := func(err error) {
		if err != nil && !stop.Swap(true) {
			t.Error(err)
		}
	}
	wg.Go(func() {
		for n := uint64(1); !stop.Load(); n++ {
			p := binary.BigEndian.AppendUint64(nil, n)
			_, err := a.WriteAt(p, 5000)
			fail(err)
			_, err = b.WriteAt(p, 4090) // across two blocks
			fail(err)
			fail(put(n))
			if h, err := w.OpenFile("n", os.O_RDWR, 0); err != nil {
				fail(err)
			} else {
				_, err = h.WriteAt(p, 0)
				fail(errors.Join(err, h.Close()))
				_, err = w.Commit()
				fail(err)
			}
		}
	})
	wg.Go(func() {
		rng := rand.New(rand.NewPCG(179, 1))
		for !stop.Load() {
			_, err := a.WriteAt(df150Bytes(rng, 60_000), 1<<20+rng.Int64N(6<<20))
			fail(err)
		}
	})
	members := []CaptureMember{{Name: "a", Kind: "volume", ID: va}, {Name: "docs", Kind: "snapshot", Bucket: "b", Prefix: "app"},
		{Name: "conf", Kind: "tree", ID: tree}, {Name: "b", Kind: "volume", ID: vb}}
	first := df179Take(t, s, "", members...)
	all := []*CaptureResult{first}
	for i := 0; i < 40 && !stop.Load(); i++ {
		all = append(all, df179Take(t, s, first.Series))
	}
	stop.Store(true)
	wg.Wait()
	tries, seen := 0, map[uint64]bool{}
	for _, c := range all {
		var n [4]uint64
		for i := range c.Members {
			m := &c.Members[i]
			p := make([]byte, 8)
			var err error
			switch m.Name {
			case "a", "b":
				rd, oerr := s.VolumeOpenReader(m.ID, m.Generation)
				mustOK(t, oerr)
				_, err = rd.ReadAt(p, map[string]int64{"a": 5000, "b": 4090}[m.Name])
				rd.Close()
			case "docs":
				f, oerr := s.SnapshotOpenFile(m.ID, "app/n")
				mustOK(t, oerr)
				_, err = f.ReadAt(p, 0)
			case "conf":
				rd, oerr := s.FileTreeOpenReader(m.ID, m.Generation)
				mustOK(t, oerr)
				f, oerr := rd.Open("n")
				mustOK(t, oerr)
				_, err = f.ReadAt(p, 0)
				rd.Close()
			}
			mustOK(t, err)
			n[map[string]int{"a": 0, "b": 1, "docs": 2, "conf": 3}[m.Name]] = binary.BigEndian.Uint64(p)
		}
		if n[0] < n[1] || n[1] < n[2] || n[2] < n[3] || n[0] > n[3]+1 {
			t.Fatalf("capture %d shows %v: no such state ever was", c.Generation, n)
		}
		tries, seen[n[0]] = max(tries, c.Tries), true
	}
	if len(seen) < 5 {
		t.Fatalf("only %d different states in %d captures", len(seen), len(all))
	}
	t.Logf("%d captures, %d states, at most %d tries", len(all), len(seen), tries)
	df145Verify(t, s)
}

// What a crash left in a flush log is in a capture, and a checkpoint that a capture names is not removed by a later one.
func TestDF179KeepsGenerations(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	vol := df179Volume(t, s, 1<<20)
	h := df179Session(t, s, vol)
	write := func(d *VolumeSession, x string) {
		_, err := d.WriteAt([]byte(x), 100)
		mustOK(t, err)
	}
	write(h.sess, "one")
	h.sess.mu.Lock()
	f := h.sess.freeze(true) // a checkpoint of the engine's own
	for !f.done {
		h.sess.cond.Wait()
	}
	h.sess.mu.Unlock()
	c := df179Take(t, s, "", CaptureMember{Name: "v", Kind: "volume", ID: vol})
	if again := df179Take(t, s, c.Series); again.Members[0].Commitment != c.Members[0].Commitment || !again.Members[0].Made {
		t.Fatalf("a volume at rest was captured as another generation: %+v, %+v", c.Members[0], again.Members[0])
	}
	for _, x := range []string{"two", "six"} {
		write(h.sess, x)
		h.sess.mu.Lock()
		f = h.sess.freeze(true)
		for !f.done {
			h.sess.cond.Wait()
		}
		h.sess.mu.Unlock()
		h.sess.bg.Wait()
	}
	write(h.sess, "ten")
	mustOK(t, h.sess.Flush())
	mustOK(t, s.captureHas(&c.Members[0]))

	// The process dies: the last edit is only in the log.
	copyDir := t.TempDir()
	mustOK(t, os.CopyFS(filepath.Join(copyDir, "s"), os.DirFS(dir)))
	s2 := df163Open(t, filepath.Join(copyDir, "s"))
	c2 := df179Take(t, s2, c.Series)
	for i, want := range map[*CaptureResult]string{c: "one", c2: "ten"} {
		rd, err := s2.VolumeOpenReader(vol, i.Members[0].Generation)
		mustOK(t, err)
		p := make([]byte, 3)
		_, err = rd.ReadAt(p, 100)
		mustOK(t, err)
		rd.Close()
		if string(p) != want {
			t.Fatalf("capture %d has %q, want %q", i.Generation, p, want)
		}
	}
	d, err := s2.VolumeOpenSession(vol, 0, [16]byte{1})
	mustOK(t, err)
	write(d, "end")
	mustOK(t, d.Close())
	mustOK(t, s2.captureHas(&c2.Members[0]))

	// The same over a head that is not a checkpoint.
	d, err = s2.VolumeOpenSession(vol, 0, [16]byte{2})
	mustOK(t, err)
	write(d, "log")
	mustOK(t, d.Flush())
	mustOK(t, os.CopyFS(filepath.Join(copyDir, "s3"), os.DirFS(filepath.Join(copyDir, "s"))))
	mustOK(t, d.Close())
	s3 := df163Open(t, filepath.Join(copyDir, "s3"))
	rd, err := s3.VolumeOpenReader(vol, df179Take(t, s3, c.Series).Members[0].Generation)
	mustOK(t, err)
	defer rd.Close()
	p := make([]byte, 3)
	if _, err = rd.ReadAt(p, 100); err != nil || string(p) != "log" {
		t.Fatalf("%q %v", p, err)
	}
}

// df179App is an application with all kinds of members, and what its files are.
type df179App struct {
	s       *Store
	vol     string
	tree    string
	members []CaptureMember
}

func df179Make(t *testing.T, s *Store, rng *rand.Rand) *df179App {
	t.Helper()
	x := &df179App{s: s}
	mustOK(t, s.CreateBucket("b"))
	x.vol = df179Volume(t, s, 3<<20)
	w := df150New(t, s)
	mustOK(t, w.Mkdir("etc", 0o750))
	mustOK(t, w.Mkdir("etc/empty", 0o500))
	mustOK(t, w.Symlink("etc/a", "link"))
	df150Put(t, w, "etc/a", []byte("inline"))
	mustOK(t, w.Link("etc/a", "etc/z"))
	df150Put(t, w, "etc/ro", df150Bytes(rng, 150_000))
	mode := uint32(0o400)
	mustOK(t, w.SetAttr("etc/ro", FileTreeAttr{Mode: &mode}))
	x.tree = df150Commit(t, w).Tree
	mustOK(t, w.Close())
	x.members = []CaptureMember{{Name: "disk", Kind: "volume", ID: x.vol}, {Name: "docs", Kind: "snapshot", Bucket: "b", Prefix: "app"}, {Name: "conf", Kind: "tree", ID: x.tree}}
	for i := range 40 {
		_, err := s.PutObject("b", fmt.Sprintf("app/d%d/%02d", i%3, i), df150Bytes(rng, 10+i*i*300), "text/x", map[string]string{"n": fmt.Sprint(i)})
		mustOK(t, err)
	}
	_, err := s.PutObject("b", "elsewhere", []byte("not of the application"), "", nil)
	mustOK(t, err)
	x.step(t, rng)
	return x
}

// step changes a part of every member.
func (x *df179App) step(t *testing.T, rng *rand.Rand) {
	t.Helper()
	w, err := x.s.VolumeOpenWriter(x.vol, 0)
	mustOK(t, err)
	_, err = w.WriteAt(df150Bytes(rng, 300_000), int64(rng.IntN(2<<20)))
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	f, err := x.s.FileTreeOpen(x.tree, 0)
	mustOK(t, err)
	df150Put(t, f, fmt.Sprintf("etc/n%d", rng.IntN(1000)), df150Bytes(rng, 90_000))
	df150Commit(t, f)
	mustOK(t, f.Close())
	for range 3 {
		_, err := x.s.PutObject("b", fmt.Sprintf("app/d1/%02d", rng.IntN(60)), df150Bytes(rng, 50_000), "", nil)
		mustOK(t, err)
	}
}

// df179Dir is everything below a directory, times of directories and the catalog's time of export left out.
func df179Dir(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		mustOK(t, err)
		fi, err := d.Info()
		mustOK(t, err)
		rel, _ := filepath.Rel(dir, p)
		switch {
		case d.Type() == fs.ModeSymlink:
			to, err := os.Readlink(p)
			mustOK(t, err)
			out[rel] = "to " + to
		case d.IsDir():
			out[rel] = fi.Mode().String()
		default:
			b, err := os.ReadFile(p)
			mustOK(t, err)
			if d.Name() == snapViewCatalogName {
				var c map[string]any
				mustOK(t, json.Unmarshal(b, &c))
				delete(c, "exported")
				b, _ = json.Marshal(c)
			}
			links := ""
			if q := filepath.Join(filepath.Dir(p), "z"); d.Name() == "a" {
				o, err := os.Stat(q)
				links = fmt.Sprint(err == nil && os.SameFile(o, fi))
			}
			at := fi.ModTime()
			if rel == captureFile || d.Name() == snapViewCatalogName || strings.HasSuffix(rel, ".img") {
				at = time.Time{}
			}
			out[rel] = fmt.Sprintf("%v %v %x %s", fi.Mode(), at, sha256.Sum256(b), links)
		}
		return nil
	}))
	return out
}

// A series goes to a second server capture by capture, against a server that also has the content as optimized bodies,
// with connections that break and collections in between. Nothing is sent twice, the record comes last, and once the
// first store is gone the second one restores every capture exactly.
func TestDF179Send(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 3))
	dirA := t.TempDir()
	a, err := openStoreWith(dirA, true, true, true)
	mustOK(t, err)
	b := df163Open(t, t.TempDir())
	ca := df145Serve(t, a)
	srv, signer := newTestServerAndSignerFor(t, b)
	var between func(r *http.Request) bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if between != nil && between(r) {
			w.WriteHeader(http.StatusForbidden) // final: the client does not try again
			return
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	cb := ca
	cb.Endpoint, cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	x := df179Make(t, a, rng)
	host := t.TempDir()
	collect := func() {
		for range 2 {
			_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			mustOK(t, err)
		}
	}
	send := func(series string, gen uint64) (CaptureSent, error) {
		return sendCapture(rootTransferConfig{Source: ca, Dest: cb, ID: series, Generation: gen, Workers: 3})
	}
	series := ""
	var want []map[string]string
	for round := range 4 {
		c := df179Take(t, a, series, x.members[:len(x.members)*(1-min(round, 1))]...)
		series = c.Series
		dir := filepath.Join(host, fmt.Sprint("a", round))
		_, err := a.CaptureRestore(series, c.Generation, dir, nil, false)
		mustOK(t, err)
		want = append(want, df179Dir(t, dir))

		switch round {
		case 0: // requests fail for good, until one attempt after the other has brought everything
			n, sent := 0, 0
			var mu sync.Mutex
			for try := 0; ; try++ {
				between = func(r *http.Request) bool {
					mu.Lock()
					n++
					bad, sweep := n > 5 && rng.IntN(15) == 0, strings.HasPrefix(r.RequestURI, zeros3RootSnapPath+"?import=manifests") && rng.IntN(3) == 0
					mu.Unlock()
					if sweep {
						collect()
					}
					return bad
				}
				res, err := send(series, 0)
				if sent += res.Chunks; err == nil {
					break
				}
				if _, err := b.CaptureAt(series, 0, false); !errors.Is(err, errNoSuchFileTree) {
					t.Fatalf("an incomplete capture has a record: %v", err)
				}
				if try > 100 {
					t.Fatal(err)
				}
			}
			between = nil
			t.Logf("%d chunks sent in all attempts", sent)
		default:
			lack := int64(0)
			for _, m := range c.Members[:1] {
				_, n := df163Lack(t, a, b, volumeKind, m.ID, m.Generation)
				lack += n
			}
			res, err := send(series, 0)
			mustOK(t, err)
			if res.Status != "imported" || res.Members[0].Bytes != lack || res.Bytes > 1_500_000 || res.Members[1].Manifests > 3 {
				t.Fatalf("round %d: %+v", round, res)
			}
		}
		if res, err := send(series, 0); err != nil || res.Status != "present" || res.Chunks != 0 || res.Members[1].Manifests != 0 {
			t.Fatalf("again: %+v %v", res, err)
		}
		got, err := b.CaptureVerify(series, c.Generation)
		mustOK(t, err)
		if got.Commitment != c.Commitment || len(got.Missing) > 0 {
			t.Fatalf("%+v is not %+v", got, c)
		}
		x.step(t, rng)
	}

	// A member that is gone at the source: refused before anything is sent.
	last := df179Take(t, a, series)
	mustOK(t, a.deleteSnapshot(last.Members[1].ID))
	if _, err := send(series, 0); err == nil || !strings.Contains(err.Error(), "no longer has all") {
		t.Fatalf("%v", err)
	}
	mustOK(t, a.Close())
	mustOK(t, os.RemoveAll(dirA))
	collect()
	for i := range want {
		dir := filepath.Join(host, fmt.Sprint("b", i))
		_, err := b.CaptureRestore(series, uint64(i+1), dir, nil, false)
		mustOK(t, err)
		if got := df179Dir(t, dir); !equalMaps(got, want[i]) {
			t.Fatalf("capture %d is restored differently", i+1)
		}
	}
	df145Verify(t, b)
}

func equalMaps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// A snapshot whose objects the destination holds only as optimized bodies is imported without its content.
func TestDF179SnapshotOfBodies(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 4))
	a, l := df163Open(t, t.TempDir()), newAuthLab(t)
	b := l.s
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	old := df150Bytes(rng, 900_000)
	next := slices.Concat(old[:400_000], []byte("edit"), old[400_000:])
	third := slices.Concat(next[:100_000], df150Bytes(rng, 50), next[100_000:])
	mustOK(t, a.CreateBucket("b"))
	for _, v := range [][]byte{old, next} {
		_, err := a.PutObject("b", "k", v, "", nil)
		mustOK(t, err)
	}
	sum1, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Snapshot: true, ID: df140Snap(t, a, "b"), Workers: 2})
	mustOK(t, err)
	if sum1.Status != "imported" || sum1.Manifests != 1 {
		t.Fatalf("%+v", sum1)
	}
	for i, v := range [][]byte{old, next} { // the destination has both and keeps one as an edit
		l.put(fmt.Sprint("mine", i), v)
	}
	if rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"}); rep.Failed != 0 {
		t.Fatalf("%+v", rep.Changes)
	}
	l.reclaim()
	b = l.s
	cb = df145Serve(t, b)
	gone := 0
	for _, c := range l.man("mine0").Chunks {
		if sum, _ := decodeHexSHA256(c.SHA256); !b.knownPresent(sum, int(c.Length)) {
			gone++
		}
	}
	if gone == 0 {
		t.Fatal("every chunk of the older object is still there")
	}
	_, err = a.PutObject("b", "again", next, "", nil)
	mustOK(t, err)
	mixed := slices.Concat(old, df150Bytes(rng, 1000)) // needs chunks of the older object that only its body holds
	for _, x := range []struct {
		k string
		b []byte
	}{{"third", third}, {"older", old}, {"mixed", mixed}} {
		_, err = a.PutObject("b", x.k, x.b, "", nil)
		mustOK(t, err)
	}
	id := df140Snap(t, a, "b")
	res, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Snapshot: true, ID: id, Workers: 2, WireMbit: 100})
	mustOK(t, err)
	if res.Bytes > 400_000 || res.Manifests != 4 {
		t.Fatalf("%+v", res)
	}
	for k, v := range map[string][]byte{"k": next, "again": next, "third": third, "older": old, "mixed": mixed} {
		f, err := b.SnapshotOpenFile(id, k)
		mustOK(t, err)
		p := make([]byte, f.Size)
		_, err = f.ReadAt(p, 0)
		if (err != nil && f.Size > 0 && !bytes.Equal(p, v)) || !bytes.Equal(p, v) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	df145Verify(t, b)

	// Refusals: another descriptor under the ID, an entry that does not agree with its manifest, a damaged message.
	d, frame, err := a.readSnapshotFrame(id)
	mustOK(t, err)
	d.Entries[0].Size++
	bad, err := encodeSnapshotDescriptor(d)
	mustOK(t, err)
	if _, err := b.SnapshotImport(bad); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("%v", err)
	}
	d.SnapshotID = newUUIDv7()
	bad, err = encodeSnapshotDescriptor(d)
	mustOK(t, err)
	if _, err := b.SnapshotImport(bad); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("%v", err)
	}
	if _, err := b.SnapshotImport(frame[:len(frame)-1]); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("%v", err)
	}
	msg, err := a.snapshotManifests(id, [][2]int{{0, 1}})
	mustOK(t, err)
	msg[len(msg)-1] ^= 1
	for _, m := range [][]byte{msg, msg[:len(msg)-1], msg[:50]} {
		if _, err := b.SnapshotManifests(m); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("%v", err)
		}
	}
	if _, err := a.snapshotManifests(id, [][2]int{{2, 9}}); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("%v", err)
	}
}

// An interrupted restore goes on with what is right, whatever happened to the files in between, and ends with the same
// result. A part of a member can be restored alone, and an archive of a capture restores it without a store.
func TestDF179Restore(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 5))
	dir, host := t.TempDir(), t.TempDir()
	s := df163Open(t, dir)
	x := df179Make(t, s, rng)
	c := df179Take(t, s, "", x.members...)
	full := filepath.Join(host, "full")
	first, err := s.CaptureRestore(c.Series, 0, full, nil, false)
	mustOK(t, err)
	want := df179Dir(t, full)
	if first.Kept != 0 || len(first.Members) != 3 || first.Members[1].Files != c.Members[1].Files {
		t.Fatalf("%+v", first)
	}
	if _, err := s.CaptureRestore(c.Series, 0, full, nil, false); err == nil {
		t.Fatal("restored over a directory")
	}
	arc := filepath.Join(host, "app.tar")
	roots := []archiveRoot{{Kind: "tree", ID: c.Series, Generation: c.Generation}}
	for i := range c.Members {
		roots = append(roots, c.Members[i].root())
	}
	mustOK(t, writeStream(arc, func(w io.Writer) error {
		_, err := writeArchive(s, nil, roots, w, archiveOptions{codec: archGzip})
		return err
	}))
	from, err := openBundles([]string{arc}, false)
	mustOK(t, err)
	defer closeBundles(from)

	// A finished restore is taken back to what an interruption can leave: each member is a .part with files missing,
	// cut, altered, or whole.
	out := filepath.Join(host, "again")
	crash := errors.New("crash")
	func() {
		defer func() {
			testHook = nil
			if r := recover(); r != crash {
				t.Fatalf("%v", r)
			}
		}()
		n := 0
		testHook = func(p string) {
			if n++; p == hookCaptureRestored && n == 3 {
				panic(crash)
			}
		}
		_, err := from.CaptureRestore(c.Series, 0, out, nil, false)
		mustOK(t, err)
	}()
	stages, err := filepath.Glob(out + ".restoring-*")
	mustOK(t, err)
	if _, err := os.Lstat(out); len(stages) != 1 || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%v, %v", stages, err)
	}
	at := func(n string) string { return filepath.Join(stages[0], n) }
	for _, n := range []string{"disk.img", "docs", "conf"} {
		mustOK(t, os.Rename(at(n), at("."+n+".part")))
	}
	disk, err := os.ReadFile(at(".disk.img.part"))
	mustOK(t, err)
	mustOK(t, os.Truncate(at(".disk.img.part"), 2<<20))
	f, err := os.OpenFile(at(".disk.img.part"), os.O_WRONLY, 0)
	mustOK(t, err)
	k := 0
	for disk[k] == 0 {
		k++
	}
	_, err = f.WriteAt([]byte{^disk[k+100]}, int64(k+100))
	mustOK(t, errors.Join(err, f.Close()))
	big := ""
	mustOK(t, filepath.WalkDir(at(".docs.part"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != snapViewCatalogName {
			switch rng.IntN(4) {
			case 0:
				return os.Remove(p)
			case 1:
				b, err := os.ReadFile(p)
				mustOK(t, err)
				b[len(b)/2] ^= 1
				return os.WriteFile(p, b, 0o644)
			case 2:
				big = p
			}
		}
		return err
	}))
	mustOK(t, os.Truncate(at(".conf.part/etc/ro"), 100_000))
	ro, err := os.ReadFile(at(".conf.part/etc/ro"))
	mustOK(t, err)
	mustOK(t, os.Chmod(at(".conf.part/etc/ro"), 0o600))
	ro[10] ^= 1
	mustOK(t, os.WriteFile(at(".conf.part/etc/ro"), ro, 0))
	mustOK(t, os.Remove(at(".conf.part/link")))
	if big == "" {
		t.Fatal("no file was left")
	}
	second, err := from.CaptureRestore(c.Series, 0, out, nil, false)
	mustOK(t, err)
	if got := df179Dir(t, out); !equalMaps(got, want) {
		t.Fatal("the restore that went on differs")
	}
	for i, m := range second.Members {
		if m.Kept == 0 || m.Written == 0 || m.Kept+m.Written != first.Members[i].Written {
			t.Fatalf("member %s: %+v, at first %+v", m.Name, m, first.Members[i])
		}
	}
	if left, _ := filepath.Glob(out + ".restoring-*"); len(left) != 0 {
		t.Fatalf("%v is left", left)
	}

	// Parts.
	some := filepath.Join(host, "some")
	res, err := from.CaptureRestore(c.Series, 0, some, []CapturePart{{"docs", "d2/"}, {"conf", "etc"}}, false)
	mustOK(t, err)
	part := df179Dir(t, some)
	if part["conf/ro"] != want["conf/etc/ro"] || part["docs/02"] != want["docs/d2/02"] || part["docs/02"] == "" || len(res.Members) != 2 || part["disk.img"] != "" {
		t.Fatalf("%v", part)
	}
	for _, bad := range [][]CapturePart{{{"nothing", ""}}, {{"disk", "x"}}, {{"docs", "a"}, {"docs", "b"}}, {{"conf", "../x"}}} {
		if _, err := from.CaptureRestore(c.Series, 0, filepath.Join(host, "bad"), bad, false); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("%v: %v", bad, err)
		}
	}

	// The archive gives a new store the series back, which goes on from there.
	dir2 := filepath.Join(host, "store")
	_, err = importArchiveFiles(dir2, []string{arc}, nil)
	mustOK(t, err)
	s2 := df163Open(t, dir2)
	r2, err := s2.CaptureVerify(c.Series, 0)
	mustOK(t, err)
	if r2.Commitment != c.Commitment || len(r2.Missing) > 0 {
		t.Fatalf("%+v", r2)
	}
	mustOK(t, s2.CreateBucket("b"))
	if n := df179Take(t, s2, c.Series); n.Generation != c.Generation+1 || n.Members[0].Commitment != c.Members[0].Commitment {
		t.Fatalf("%+v", n)
	}
}

// An application's own list of files decides whether a capture is complete.
func TestDF179Expected(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 6))
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	body := map[string][]byte{"one": df150Bytes(rng, 70_000), "sub/two": []byte("2"), "a b": nil}
	list, pg := "# made by the application\n", "{ \"PostgreSQL-Backup-Manifest-Version\": 1,\n\"Files\": [\n"
	w := df150New(t, s)
	mustOK(t, w.MkdirAll("data/sub", 0o755))
	for i, k := range []string{"one", "sub/two", "a b"} {
		b := body[k]
		_, err := s.PutObject("b", "app/data/"+k, b, "", nil)
		mustOK(t, err)
		df150Put(t, w, "data/"+k, b)
		list += fmt.Sprintf("%x  %s\n", sha256.Sum256(b), k)
		crc := binary.LittleEndian.AppendUint32(nil, crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)))
		name := fmt.Sprintf("\"Path\": %q", k)
		if i == 2 {
			name = fmt.Sprintf("\"Encoded-Path\": \"%x\"", k)
		}
		pg += fmt.Sprintf("{ %s, \"Size\": %d, \"Checksum-Algorithm\": \"CRC32C\", \"Checksum\": \"%x\" }%s\n", name, len(b), crc, map[bool]string{true: ","}[i < 2])
	}
	pg += "],\n"
	pg += fmt.Sprintf("\"Manifest-Checksum\": \"%x\"}\n", sha256.Sum256([]byte(pg)))
	_, err := s.PutObject("b", "app/data/SUMS", []byte(list), "", nil)
	mustOK(t, err)
	df150Put(t, w, "data/backup_manifest", []byte(pg))
	tree := df150Commit(t, w).Tree
	ms := []CaptureMember{{Name: "docs", Kind: "snapshot", Bucket: "b", Prefix: "app", Expect: "data/SUMS", Exact: true},
		{Name: "pg", Kind: "tree", ID: tree, Expect: "data/backup_manifest", Exact: true}}
	c := df179Take(t, s, "", ms...)
	if x := c.Members[0].Expected; x == nil || x.Files != 3 || x.Weak != 0 || x.Others != 0 {
		t.Fatalf("%+v", x)
	}
	if x := c.Members[1].Expected; x == nil || x.Files != 3 || x.Weak != 3 {
		t.Fatalf("%+v", x)
	}
	out := filepath.Join(t.TempDir(), "r")
	r, err := s.CaptureRestore(c.Series, 0, out, nil, false)
	mustOK(t, err)
	if *r.Members[0].Expected != *c.Members[0].Expected || *r.Members[1].Expected != *c.Members[1].Expected {
		t.Fatalf("%+v", r)
	}
	refuse := func(what, part string) {
		t.Helper()
		snaps, err := s.listSnapshotSummaries()
		mustOK(t, err)
		_, err = s.CaptureTake(CaptureRequest{Version: 1, Series: c.Series, Operation: newUUIDv7()}, nil)
		if err == nil || !strings.Contains(err.Error(), part) {
			t.Fatalf("%s: %v, want %q", what, err, part)
		}
		if now, _ := s.listSnapshotSummaries(); len(now) != len(snaps) {
			t.Fatalf("%s: a refused capture left its snapshot", what)
		}
		if h, err := s.CaptureAt(c.Series, 0, false); err != nil || h.Generation != c.Generation {
			t.Fatalf("%s: %+v %v", what, h, err)
		}
	}
	set := func(k string, b []byte) {
		_, err := s.PutObject("b", "app/data/"+k, b, "", nil)
		mustOK(t, err)
	}
	set("one", df150Bytes(rng, 70_000))
	refuse("other bytes", "one has another digest")
	set("one", body["one"])
	set("more", nil)
	refuse("a file too many", "not in the list")
	mustOK(t, s.DeleteObject("b", "app/data/more"))
	mustOK(t, s.DeleteObject("b", "app/data/sub/two"))
	refuse("a file too few", "sub/two is missing")
	set("sub/two", body["sub/two"])
	df150Put(t, w, "data/backup_manifest", []byte(strings.Replace(pg, "\"Size\": 1", "\"Size\": 2", 1)))
	df150Commit(t, w)
	refuse("a damaged manifest", "its own checksum")
	df150Put(t, w, "data/backup_manifest", []byte(pg))
	df150Put(t, w, "data/one", df150Bytes(rng, 70_000))
	df150Commit(t, w)
	refuse("other bytes", "one has another digest")
	df150Put(t, w, "data/one", body["one"])
	df150Commit(t, w)
	df179Take(t, s, c.Series)

	for _, bad := range []string{"", "x", "\n", strings.Repeat("0", 64) + " x", strings.Repeat("0", 64) + "  ../x", strings.Repeat("g", 64) + "  a\n" + strings.Repeat("g", 64) + "  a", "{}", "{\"PostgreSQL-Backup-Manifest-Version\": 3}"} {
		if l, err := parseCaptureList([]byte(bad)); err == nil {
			t.Fatalf("%q was read as %v", bad, l)
		}
	}
}

// Retried requests, wrong ones, retention, and members that disappear.
func TestDF179Series(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 7))
	s := df163Open(t, t.TempDir())
	x := df179Make(t, s, rng)
	cs := df145Serve(t, s)
	take := func(req CaptureRequest) (*CaptureResult, error) {
		r := &CaptureResult{}
		return r, captureCall(cs, http.MethodPost, nil, req, r)
	}
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app", Members: x.members, Declared: "stopped"}
	c, err := take(req)
	mustOK(t, err)
	if again, err := take(req); err != nil || !again.Present || again.Commitment != c.Commitment {
		t.Fatalf("%+v %v", again, err)
	}
	req.Operation = newUUIDv7()
	if _, err := take(req); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Fatalf("%v", err)
	}
	for what, ms := range map[string][]CaptureMember{
		"no bucket":  {{Name: "a", Kind: "snapshot", Bucket: "zz"}},
		"no volume":  {{Name: "a", Kind: "volume", ID: newUUIDv7()}},
		"twice":      {x.members[0], x.members[0]},
		"image":      {{Name: "a.IMG", Kind: "volume", ID: x.vol}},
		"record":     {{Name: "Capture.json", Kind: "volume", ID: x.vol}},
		"kind":       {{Name: "a", Kind: "disk", ID: x.vol}},
		"volume has": {{Name: "a", Kind: "volume", ID: x.vol, Expect: "SUMS"}},
		"list":       {{Name: "a", Kind: "tree", ID: x.tree, Expect: "../SUMS"}},
	} {
		if r, err := take(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "bad", Members: ms}); err == nil {
			t.Fatalf("%s: %+v", what, r)
		}
	}
	if _, err := captureGet(cs, x.tree, 0, false); err == nil || !strings.Contains(err.Error(), "not a series") {
		t.Fatalf("%v", err)
	}

	// Five more, one of a volume in use, two of nothing new; another series names what the third one made.
	h := df179Session(t, s, x.vol)
	for i := range 5 {
		if i < 3 {
			_, err := h.sess.WriteAt(df150Bytes(rng, 5000), int64(i)*4096)
			mustOK(t, err)
		}
		c, err = take(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7()})
		mustOK(t, err)
	}
	var recs []*CaptureResult
	for g := uint64(1); g <= 6; g++ {
		r, err := captureGet(cs, req.Series, g, true)
		mustOK(t, err)
		if len(r.Missing) > 0 {
			t.Fatalf("%+v", r)
		}
		recs = append(recs, r)
	}
	other := *recs[2]
	mine := df179Take(t, s, "", x.members[0])
	fake := &CaptureRecord{Format: captureFormat, Version: 1, Name: "x", Series: mine.Series, Generation: 2, Operation: newUUIDv7(), Members: other.Members}
	raw, err := json.Marshal(fake)
	mustOK(t, err)
	w, err := s.FileTreeOpen(mine.Series, 0)
	mustOK(t, err)
	df150Put(t, w, captureFile, raw)
	df150Commit(t, w)
	mustOK(t, w.Close())
	var gone CapturePruned
	prune := func(keep string) {
		t.Helper()
		mustOK(t, captureCall(cs, http.MethodPost, map[string][]string{"series": {req.Series}, "prune": {keep}}, nil, &gone))
	}
	v, err := s.SnapshotOpenView(recs[0].Members[1].ID)
	mustOK(t, err)
	prune("2")
	if gone.Captures != 3 || gone.Kept != 1 {
		t.Fatalf("%+v", gone)
	}
	mustOK(t, v.Close())
	prune("2")
	if gone.Captures != 1 || gone.Kept != 0 {
		t.Fatalf("%+v", gone)
	}
	for i := range recs {
		_, err := s.CaptureAt(req.Series, uint64(i+1), false)
		if kept := i >= 4; kept != (err == nil) {
			t.Fatalf("capture %d: %v", i+1, err)
		}
		for k := range recs[i].Members {
			m := &recs[i].Members[k]
			// The application's own generations stay; the two last volume captures name what the fourth made.
			want := i >= 4 || i == 2 || m.Kind == "tree" || m.Kind == "volume" && (i == 0 || i == 3)
			if err := s.captureHas(m); (err == nil) != want {
				t.Fatalf("capture %d, %s: %v", i+1, m.Name, err)
			}
		}
	}
	mustOK(t, s.deleteSnapshot(c.Members[1].ID))
	r, err := captureGet(cs, req.Series, 0, true)
	mustOK(t, err)
	if len(r.Missing) != 1 || !strings.HasPrefix(r.Missing[0], "docs: ") {
		t.Fatalf("%v", r.Missing)
	}
	if _, err := s.CaptureRestore(req.Series, 0, filepath.Join(t.TempDir(), "x"), nil, false); err == nil {
		t.Fatal("restored without a member")
	}
	var l []*CaptureResult
	mustOK(t, captureCall(cs, http.MethodGet, nil, nil, &l))
	if len(l) != 2 {
		t.Fatalf("%d series", len(l))
	}
}

// A crash at any step of a capture leaves the series as it was; the next one goes through. The same for an import of a
// snapshot, whose manifests wait for the descriptor.
func TestDF179Crash(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 8))
	dir, host := t.TempDir(), t.TempDir()
	s := OpenStoreT(t, dir)
	x := df179Make(t, s, rng)
	c := df179Take(t, s, "", x.members...)
	x.step(t, rng)
	id := df140Snap(t, s, "b")
	refs, err := s.planBundleSnapshot(id)
	mustOK(t, err)
	mustOK(t, s.Close())
	crash := errors.New("crash")
	cut := func(s *Store, point string, nth int, fn func(s *Store) error) (cut bool) {
		defer func() {
			if testHook = nil; cut {
				if r := recover(); r != crash {
					t.Fatalf("%s: %v", point, r)
				}
			}
		}()
		testHook = func(p string) {
			if p == point {
				if nth--; nth == 0 {
					cut = true
					panic(crash)
				}
			}
		}
		if err := fn(s); err != nil {
			t.Fatalf("%s: %v", point, err)
		}
		return false
	}
	take := func(s *Store) error {
		_, err := s.CaptureTake(CaptureRequest{Version: 1, Series: c.Series, Operation: newUUIDv7()}, nil)
		return err
	}
	for i, p := range []struct {
		point string
		nth   int
	}{{hookBundleSnapshotWritten, 1}, {hookCaptureMembers, 1}, {hookVolumeRootStaged, 1}, {hookVolumeRootRenamed, 1}} {
		at := filepath.Join(host, fmt.Sprint(i))
		mustOK(t, os.CopyFS(at, os.DirFS(dir)))
		if !cut(OpenStoreT(t, at), p.point, p.nth, take) {
			t.Fatalf("%s was not reached", p.point)
		}
		s := OpenStoreT(t, at)
		h, err := s.CaptureVerify(c.Series, 0)
		mustOK(t, err)
		if done := p.point == hookVolumeRootRenamed; h.Generation != c.Generation+map[bool]uint64{true: 1}[done] || len(h.Missing) > 0 {
			t.Fatalf("%s: %+v", p.point, h)
		}
		mustOK(t, take(s))
		df145Verify(t, s)
		mustOK(t, s.Close())
	}

	s = OpenStoreT(t, dir)
	msg, err := s.snapshotManifests(id, [][2]int{{0, len(refs.refs)}})
	mustOK(t, err)
	give := func(d *Store) error {
		for {
			o, err := d.SnapshotManifests(msg)
			if err != nil || o.Status != "missing" {
				return err
			}
			for _, m := range o.Missing {
				sum, _ := decodeHexSHA256(m.SHA256)
				b, _, err := s.casReadOrVirtual(sum) // as a server hands out chunks
				if err == nil {
					_, err = d.casWrite(b)
				}
				if err != nil {
					return err
				}
			}
		}
	}
	for i, p := range []string{hookBundleChunksDone, hookBundleManifestsDone, hookBundleBeforeSnapshot, hookBundleSnapshotWritten} {
		at := filepath.Join(host, fmt.Sprint("to", i))
		if !cut(OpenStoreT(t, at), p, 1, func(d *Store) error {
			if err := give(d); err != nil {
				return err
			}
			_, err := d.SnapshotImport(refs.frame)
			return err
		}) {
			t.Fatalf("%s was not reached", p)
		}
		d := OpenStoreT(t, at)
		o, err := d.SnapshotImport(refs.frame)
		mustOK(t, err)
		if o.Status == "manifests" {
			mustOK(t, give(d))
			o, err = d.SnapshotImport(refs.frame)
			mustOK(t, err)
		}
		if o.Status != "imported" && o.Status != "present" {
			t.Fatalf("%s: %+v", p, o)
		}
		if p, err := d.planBundleSnapshot(id); err != nil || p.uniqueBytes != refs.uniqueBytes {
			t.Fatalf("%+v %v", p.uniqueBytes, err)
		}
		df145Verify(t, d)
		mustOK(t, d.Close())
	}
}

func FuzzDF179Parsers(f *testing.F) {
	sum := strings.Repeat("0a", 32)
	f.Add([]byte(sum + "  a/b\n\\" + sum + " *c\\\\d\n"))
	pg := "{ \"PostgreSQL-Backup-Manifest-Version\": 2,\n\"Files\": [{\"Encoded-Path\":\"61\",\"Size\":1,\"Checksum-Algorithm\":\"SHA224\",\"Checksum\":\"" + sum[:56] + "\"}],\n"
	f.Add([]byte(pg + fmt.Sprintf("\"Manifest-Checksum\": \"%x\"}\n", sha256.Sum256([]byte(pg)))))
	f.Add(appendSnapManifest(nil, bundleManifestRef{uuid: newUUIDv7()}, []byte("{}")))
	f.Add([]byte(`{"format":"zeros3-capture","version":1,"members":[{"name":"a","kind":"tree","id":"01a2aa04-8dd7-726d-bfc8-7ee2e4b1b234","generation":1,"commitment":"` + sum + `"}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if l, err := parseCaptureList(b); err == nil {
			for _, x := range l {
				if p := filepath.Join("/top", x.path); !strings.HasPrefix(p, "/top/") || x.path == "" {
					t.Fatalf("%q leaves its directory", x.path)
				}
			}
		}
		parseSnapManifests(b, func(r bundleManifestRef, data []byte) error {
			parseBundleManifest(r.uuid, data, r.sha)
			return nil
		})
		if r, err := parseCaptureRecord(b); err == nil && len(r.Members) == 0 {
			t.Fatal("a record without members")
		}
	})
}
