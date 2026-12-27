package main

// Protected metadata generations (DF156, section 16j2): a store rebuilt from its domains alone, the cut beside
// writers, what a generation pins, interruption, refusal, and the formats.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df156Noise(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(156, seed))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// df156Init protects the store at root over n new domain directories.
func df156Init(t *testing.T, root string, n, k, m int) (doms []string) {
	t.Helper()
	base := t.TempDir()
	for i := range n {
		doms = append(doms, filepath.Join(base, fmt.Sprintf("d%d", i)))
	}
	mustOK(t, protectInit(root, protInitOptions{K: k, M: m, Domains: doms, SharedDevice: true}))
	return doms
}

func df156Sync(t *testing.T, root string) protSyncReport {
	t.Helper()
	s, err := OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	rep, err := s.protectSync(context.Background(), 0, nil, nil)
	mustOK(t, err)
	return rep
}

func df156Restore(t *testing.T, doms []string) (string, protRestoreReport) {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "restored")
	rep, vr, err := protectRestore(context.Background(), doms, "", dest)
	if err != nil || !vr.OK() {
		t.Fatalf("restore: %v\n%+v\n%+v", err, vr.Issues, rep)
	}
	return dest, rep
}

// df156State reads everything a user can reach: objects, versions, uploads, snapshots, volume generations and
// trees, by name, as digests of the bytes read.
func df156State(t *testing.T, s *Store) map[string]string {
	t.Helper()
	m := map[string]string{}
	put := func(k string, b []byte) { m[k] = fmt.Sprintf("%d %x", len(b), sha256.Sum256(b)) }
	for _, r := range df120Roots(t, s) {
		m["object "+r.key+"@"+r.version] = fmt.Sprintf("%x", r.want)
	}
	ups, err := s.ListMultipartUploads("b", "", "", "", "", 1000)
	mustOK(t, err)
	b, _ := json.Marshal(ups)
	put("uploads", b)
	snaps, err := s.listSnapshots()
	mustOK(t, err)
	for _, d := range snaps {
		v, err := s.SnapshotOpenView(d.SnapshotID)
		mustOK(t, err)
		for i := range v.d.Entries {
			f, err := v.open(&v.d.Entries[i])
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			mustOK(t, err)
			put("snapshot "+d.SnapshotID+" "+f.Key, b)
		}
		v.Close()
	}
	vols, err := s.Volumes()
	mustOK(t, err)
	for _, vol := range vols {
		gens, err := s.VolumeGenerations(vol)
		mustOK(t, err)
		for _, g := range gens {
			r, err := s.VolumeOpenReader(vol, g)
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(r, 0, r.Size()))
			mustOK(t, err)
			put(fmt.Sprintf("volume %s@%d", vol, g), b)
			r.Close()
		}
	}
	trees, err := s.FileTrees()
	mustOK(t, err)
	for _, id := range trees {
		r, err := s.FileTreeOpenReader(id, 0)
		mustOK(t, err)
		for p, b := range df151TreeModel(t, r) {
			put("tree "+id+" "+p, []byte(b))
		}
		r.Close()
	}
	return m
}

func df156Same(t *testing.T, what string, want, got map[string]string) {
	t.Helper()
	for k := range want {
		if want[k] != got[k] {
			t.Errorf("%s: %s is %q, want %q", what, k, got[k], want[k])
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: %s should not be there", what, k)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

// df156Rich is a store with every kind of root: objects small and large, retained versions, a deletion, an open
// upload, a snapshot of what later changed, a volume with a published generation and flushed edits over it, a
// file tree, sealed packs, loose chunks and an open segment. It returns the bytes a session must read from the volume.
func df156Rich(t *testing.T, root string) (vol string, image []byte, upload, etag string) {
	t.Helper()
	s := b4OpenMaint(t, root)
	mustOK(t, s.CreateBucket("b"))
	put := func(k string, b []byte) {
		_, err := s.PutObject("b", k, b, "text/x", map[string]string{"x-amz-meta-k": k})
		mustOK(t, err)
	}
	for i := range 40 {
		put(fmt.Sprintf("s/%02d", i), df156Noise(uint64(i), 200+i*900))
	}
	put("big", df156Noise(100, 3<<20))
	put("gone", df156Noise(101, 70_000))
	df140Snap(t, s, "b")
	mustOK(t, s.DeleteObject("b", "gone"))
	s.sealSegments()
	for i := range 10 {
		put(fmt.Sprintf("s/%02d", i), df156Noise(uint64(200+i), 5000))
	}
	var err error
	upload, err = s.CreateMultipartUpload("b", "mp", "text/x", nil)
	mustOK(t, err)
	etag, err = s.UploadPart("b", "mp", upload, 1, df156Noise(102, 6<<20))
	mustOK(t, err)

	image = append(df156Noise(103, 700_000), make([]byte, 3<<20)...)
	image = image[:len(image)/4096*4096]
	r, err := s.VolumeImport(bytes.NewReader(image), int64(len(image)), VolumeGeometry{})
	mustOK(t, err)
	vol = r.Volume
	sess, err := s.VolumeOpenSession(vol, 0, [16]byte{1})
	mustOK(t, err)
	copy(image[5000:], df156Noise(104, 100_000))
	_, err = sess.WriteAt(image[5000:105_000], 5000)
	mustOK(t, err)
	_, _, err = sess.Publish()
	mustOK(t, err)
	copy(image[1<<20:], "flushed and in no generation")
	_, err = sess.WriteAt(image[1<<20:1<<20+100], 1<<20)
	mustOK(t, err)
	mustOK(t, sess.Flush())

	host := t.TempDir()
	mustOK(t, os.MkdirAll(filepath.Join(host, "a/b"), 0o755))
	for i := range 6 {
		mustOK(t, os.WriteFile(filepath.Join(host, "a/b", fmt.Sprint(i)), df156Noise(uint64(300+i), 1000+i*30_000), 0o644))
	}
	w, err := s.fileTreeNew()
	mustOK(t, err)
	_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())

	// The flushed edits must still be only in the log: take the store away as a crash would.
	crash := root + ".crash"
	mustOK(t, os.CopyFS(crash, os.DirFS(root)))
	sess.Close()
	s.Close()
	mustOK(t, os.RemoveAll(root))
	mustOK(t, os.Rename(crash, root))
	return vol, image, upload, etag
}

func df156CheckSession(t *testing.T, s *Store, vol string, image []byte) {
	t.Helper()
	sess, err := s.VolumeOpenSession(vol, 0, [16]byte{2})
	mustOK(t, err)
	defer sess.Close()
	b := make([]byte, len(image))
	if _, err := sess.ReadAt(b, 0); err != nil && err != io.EOF || !bytes.Equal(b, image) {
		t.Fatalf("the volume does not hold its flushed edits: %v", err)
	}
}

// TestDF156RestoreFromDomainsAlone: with the store and any two of five domains gone, the other three give back every
// root and byte: each file that was covered is the same file, and everything a user can reach reads as before. The
// uploads can be completed, the flush log is replayed, and one more lost domain is refused with a list and no
// directory.
func TestDF156RestoreFromDomainsAlone(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	vol, image, upload, etag := df156Rich(t, root)
	doms := df156Init(t, root, 5, 3, 2)
	rep := df156Sync(t, root)
	if m := rep.Meta; m == nil || !m.Published || m.Seq != 1 || m.Deferred != "" || len(rep.Bad) != 0 {
		t.Fatalf("first generation: %+v %+v", rep, rep.Meta)
	}
	st, err := protectStatus(root)
	mustOK(t, err)
	if m := st.Metadata; m == nil || m.Seq != 1 || m.RootCopies != 5 || m.Covered["journal"].Files == 0 || m.Covered["volumes"].Files < 3 ||
		m.Covered["snapshots"].Files == 0 || m.Covered["filetrees"].Files == 0 || m.Covered["FORMAT.json"].Files != 1 || m.StorePacks.Files != st.Packs || m.LeftOut["journal/visibility.ack"] == "" {
		t.Fatalf("status: %+v", st.Metadata)
	}
	var check protRepairReport
	mustOK(t, protectRepairFiles(context.Background(), root, nil, false, &check))
	if c := check.Meta; c == nil || c.RootCopies != 5 || len(c.Damaged)+len(c.Unavailable) != 0 {
		t.Fatalf("check: %+v", check.Meta)
	}
	files := df142Tree(t, root)
	src, err := OpenStoreShared(root)
	mustOK(t, err)
	want := df156State(t, src)
	src.Close()
	mustOK(t, os.RemoveAll(root))

	away := t.TempDir()
	lose := func(ds ...int) func() {
		for _, d := range ds {
			mustOK(t, os.Rename(doms[d], filepath.Join(away, fmt.Sprint(d))))
		}
		return func() {
			for _, d := range ds {
				mustOK(t, os.Rename(filepath.Join(away, fmt.Sprint(d)), doms[d]))
			}
		}
	}
	defer func() { testHook = nil }()
	n := 0
	for a := range 5 {
		for b := range a {
			back := lose(a, b)
			dest := filepath.Join(t.TempDir(), "R")
			var staged map[string]string
			testHook = func(p string) {
				if p == "protect-restore-staged" { // before the rebuilt store is opened for the first time
					es, err := filepath.Glob(dest + ".restoring-*")
					es = slices.DeleteFunc(es, func(p string) bool { return strings.Contains(p, ".restoring-tmp-") })
					if err != nil || len(es) != 1 {
						t.Errorf("staging: %v %v", es, err)
						return
					}
					staged = df142Tree(t, es[0])
				}
			}
			rr, vr, err := protectRestore(context.Background(), doms, "", dest)
			testHook = nil
			if err != nil || !vr.OK() || rr.Domains != 3 || rr.OfDomains != 5 {
				t.Fatalf("domains %d and %d lost: %v %+v", a, b, err, rr)
			}
			covered := 0
			for p, body := range files {
				why := ""
				for i := range strings.Split(p, "/") { // a directory's class holds for what is in it
					if w, _ := protMetaClass(strings.Join(strings.Split(p, "/")[:i+1], "/")); w != "" && !isPackFileName(filepath.Base(p)) {
						why = w
					}
				}
				if why != "" || body == "dir" {
					if why != "" && staged[p] != "" {
						t.Fatalf("%s is %s and came along", p, why)
					}
					continue
				}
				if covered++; strings.HasSuffix(p, volLogExt) && len(staged[p]) > 4000 && strings.HasPrefix(body, staged[p]) {
					continue // up to its last record; what follows is unused space
				}
				if staged[p] != body {
					t.Fatalf("domains %d and %d lost: %s differs", a, b, p)
				}
			}
			if covered < 15 {
				t.Fatalf("only %d files compared", covered)
			}
			if n++; n == 1 || n == 10 {
				s := b4OpenMaint(t, dest)
				df156Same(t, "restored", want, df156State(t, s))
				df156CheckSession(t, s, vol, image)
				if _, _, err := s.CompleteMultipartUpload("b", "mp", upload, []completedPart{{PartNumber: 1, ETag: etag}}); err != nil {
					t.Fatal(err)
				}
				_, man := repManifestOf(t, s, "b", "mp")
				if got, err := s.readManifestRange(man, byteRange{0, 6<<20 - 1}); err != nil || !bytes.Equal(got, df156Noise(102, 6<<20)) {
					t.Fatalf("the completed upload differs: %v", err)
				}
				_, err := s.maintainOnline(context.Background(), b4Opts())
				mustOK(t, err)
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("after maintenance: %v %+v", err, vr.Issues)
				}
				s.Close()
			}
			back()
		}
	}
	back := lose(0, 2, 4)
	parent := t.TempDir()
	rr, _, err := protectRestore(context.Background(), doms, "", filepath.Join(parent, "R"))
	if !errors.Is(err, errProtRestore) || len(rr.Unrecoverable) == 0 {
		t.Fatalf("three of five domains lost: %v %+v", err, rr)
	}
	if ents, _ := os.ReadDir(parent); len(ents) != 0 {
		t.Fatalf("a refused restore left %v", ents)
	}
	back()
}

// TestDF156GenerationBesideWriters: passes run while clients overwrite, append, snapshot and flush, with background
// checkpoints of the volume. Each generation restores alone and holds at least everything acknowledged before its pass began, and
// nothing that was never written.
func TestDF156GenerationBesideWriters(t *testing.T) {
	df149Small(t, 96<<10, 256<<10, 64<<10)
	old := segTargetBytes
	segTargetBytes = 256 << 10 // segments roll and seal all the time
	defer func() { segTargetBytes = old }()
	root := filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	doms := df156Init(t, root, 3, 2, 1)
	s = b4OpenMaint(t, root)
	const writers, volSize = 4, 1 << 20
	r, err := s.VolumeImport(bytes.NewReader(make([]byte, volSize)), volSize, VolumeGeometry{})
	mustOK(t, err)
	var acked [writers + 1]atomic.Int64 // the last acknowledged step of each writer; the volume's is the last
	body := func(w int, step int64) []byte {
		return append(fmt.Appendf(nil, "%d %d ", w, step), df156Noise(uint64(w)<<32|uint64(step), 1+int(step*977%20_000))...)
	}
	stop := make(chan struct{})
	checked := make(chan int)
	go func() { // `protect check` beside the server never calls a replaced generation damaged
		n := 0
		defer func() { checked <- n }()
		for ; ; n++ {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
			}
			var c protRepairReport
			if err := protectRepairFiles(context.Background(), root, nil, false, &c); err != nil {
				t.Error(err)
				return
			}
			if m := c.Meta; m.Seq > 0 && len(m.Damaged)+len(m.Unavailable) != 0 {
				t.Errorf("check beside the server: %+v", m)
				return
			}
		}
	}()
	var limit atomic.Int64 // steps a writer may take so far: the load follows the passes, not the speed of the machine
	more := func(step int64) bool {
		for step > limit.Load() {
			select {
			case <-stop:
				return false
			case <-time.After(time.Millisecond):
			}
		}
		select {
		case <-stop:
			return false
		default:
			return true
		}
	}
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for step := int64(1); more(step); step++ {
				if _, err := s.PutObject("b", fmt.Sprintf("w%d", w), body(w, step), "text/x", nil); err != nil {
					t.Error(err)
					return
				}
				acked[w].Store(step)
			}
		})
	}
	wg.Go(func() {
		sess, err := s.VolumeOpenSession(r.Volume, 0, [16]byte{1})
		if err != nil {
			t.Error(err)
			return
		}
		defer sess.Close()
		for step := int64(1); more(step); step++ {
			b := bytes.Repeat(fmt.Appendf(nil, "%015d\n", step), 512) // two blocks, written in one edit
			_, err := sess.WriteAt(b, step%100*8192)
			if err == nil {
				err = sess.Flush()
			}
			if err != nil {
				t.Error(err)
				return
			}
			acked[writers].Store(step)
		}
	})
	opt := b4Opts()
	published := 0
	for pass := range 6 {
		limit.Add(100)
		time.Sleep(20 * time.Millisecond)
		var low [writers + 1]int64
		for i := range low {
			low[i] = acked[i].Load()
		}
		if pass%3 == 0 {
			df140Snap(t, s, "b")
		}
		rep, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
		if rep.Deferred != "" {
			continue
		}
		if rep.Protect == nil || rep.Protect.Meta == nil || !rep.Protect.Meta.Published || len(rep.Protect.Bad) != 0 {
			t.Fatalf("pass %d: %+v %+v", pass, rep.Protect, rep.Protect.Meta)
		}
		published++
		if pass%2 == 1 {
			continue
		}
		dest, _ := df156Restore(t, doms[pass/2%2:][:2]) // any two of the three
		c := b4OpenMaint(t, dest)
		for w := range writers {
			_, man := repManifestOf(t, c, "b", fmt.Sprintf("w%d", w))
			got := repReadAll(t, c, man, byteRange{0, man.TotalLength - 1})
			var id int
			var step int64
			if _, err := fmt.Sscanf(string(got[:min(len(got), 40)]), "%d %d ", &id, &step); err != nil || id != w || step < low[w] || !bytes.Equal(got, body(w, step)) {
				t.Fatalf("pass %d: writer %d has step %d, acknowledged %d: %v", pass, w, step, low[w], err)
			}
		}
		sess, err := c.VolumeOpenSession(r.Volume, 0, [16]byte{9})
		mustOK(t, err)
		b := make([]byte, volSize)
		if _, err := sess.ReadAt(b, 0); err != nil && err != io.EOF {
			t.Fatal(err)
		}
		last := int64(0)
		for slot := range int64(100) {
			var step int64
			at := b[slot*8192:][:8192]
			fmt.Sscanf(string(at[:16]), "%d", &step)
			if step != 0 && (step%100 != slot || !bytes.Equal(at, bytes.Repeat(fmt.Appendf(nil, "%015d\n", step), 512))) {
				t.Fatalf("pass %d: slot %d is torn at step %d", pass, slot, step)
			}
			last = max(last, step)
		}
		for slot := range int64(100) { // the state after some edit: no older one is missing
			var step int64
			fmt.Sscanf(string(b[slot*8192:][:16]), "%d", &step)
			if want := last - (last-slot+100)%100; want > 0 && step != want {
				t.Fatalf("pass %d: slot %d holds step %d, want %d of %d", pass, slot, step, want, last)
			}
		}
		if last < low[writers] {
			t.Fatalf("pass %d: the volume ends at step %d, flushed %d", pass, last, low[writers])
		}
		mustOK(t, sess.Close())
		mustOK(t, c.Close())
		mustOK(t, os.RemoveAll(dest))
	}
	close(stop)
	wg.Wait()
	if n := <-checked; n < 5 {
		t.Errorf("only %d checks", n)
	}
	if s.Close(); published < 5 {
		t.Fatalf("only %d generations", published)
	}
}

// TestDF156CutOrder: what clients do between two steps of a capture. Between opening a volume's files and reading them, the
// flush log is retired and its file used for a later log. After the cut, a snapshot, a volume generation and an
// object appear whose records lie past it, and a segment is sealed. The generation is whole either way.
func TestDF156CutOrder(t *testing.T) {
	for _, hook := range []string{hookProtMetaOpened, hookProtMetaCut} {
		root := filepath.Join(t.TempDir(), "S")
		s, err := OpenStore(root)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		_, err = s.PutObject("b", "k", df156Noise(1, 5000), "text/x", nil)
		mustOK(t, err)
		image := df156Noise(2, 1<<20)
		r, err := s.VolumeImport(bytes.NewReader(image), int64(len(image)), VolumeGeometry{})
		mustOK(t, err)
		sess, err := s.VolumeOpenSession(r.Volume, 0, [16]byte{1})
		mustOK(t, err)
		write := func(i int) {
			b := df156Noise(uint64(10+i), 6000)
			copy(image[i*8192:], b)
			_, err := sess.WriteAt(b, int64(i*8192))
			mustOK(t, err)
			mustOK(t, sess.Flush())
		}
		write(1)
		_, _, err = sess.Publish()
		mustOK(t, err)
		write(2)
		doms := df156Init(t, root, 3, 2, 1)
		least := slices.Clone(image) // flushed before the pass
		fired := 0
		testHook = func(p string) {
			if p != hook {
				return
			}
			if fired++; fired > 1 {
				return
			}
			for i := range 4 {
				write(3 + i)
				_, _, err := sess.Publish()
				mustOK(t, err)
			}
			write(9)
			_, err := s.PutObject("b", "late", df156Noise(3, 9000), "text/x", nil)
			mustOK(t, err)
			df140Snap(t, s, "b")
			if hook == hookProtMetaCut {
				s.sealSegments()
			}
		}
		rep, err := s.protectSync(context.Background(), 0, nil, nil)
		testHook = nil
		if err != nil || !rep.Meta.Published || fired == 0 {
			t.Fatalf("%s: %v %+v", hook, err, rep.Meta)
		}
		dest, _ := df156Restore(t, doms[1:])
		c, err := OpenStore(dest)
		mustOK(t, err)
		_, man := repManifestOf(t, c, "b", "k")
		if !bytes.Equal(repReadAll(t, c, man, byteRange{0, 4999}), df156Noise(1, 5000)) {
			t.Fatalf("%s: the object differs", hook)
		}
		rs, err := c.VolumeOpenSession(r.Volume, 0, [16]byte{2})
		mustOK(t, err)
		b := make([]byte, len(image))
		if _, err := rs.ReadAt(b, 0); err != nil && err != io.EOF {
			t.Fatal(err)
		}
		if !bytes.Equal(b, least) && !bytes.Equal(b, image) {
			t.Fatalf("%s: the volume is neither what was flushed before the pass nor what came during it", hook)
		}
		mustOK(t, rs.Close())
		mustOK(t, c.Close())
		mustOK(t, sess.Close())
		mustOK(t, s.Close())
	}
}

// TestDF156RetentionPinsSets: a generation keeps the sets of packs that the store has since dropped, also while a domain is
// away and no newer generation can be published, and releases them with the next one.
func TestDF156RetentionPinsSets(t *testing.T) {
	g1CDCSpecific(t, "layout")
	root := filepath.Join(t.TempDir(), "S")
	s := b4OpenMaint(t, root)
	mustOK(t, s.CreateBucket("b"))
	for i := range 30 {
		_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), df156Noise(uint64(i), 40_000), "text/x", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	mustOK(t, s.Close())
	doms := df156Init(t, root, 4, 2, 2)
	if rep := df156Sync(t, root); !rep.Meta.Published {
		t.Fatalf("%+v", rep.Meta)
	}
	s = b4OpenMaint(t, root)
	want := df156State(t, s)
	zero := 0
	drop := func(ks ...int) {
		for _, i := range ks {
			mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%02d", i)))
		}
		plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&plan))
	}
	drop(1, 3, 5, 7, 9, 11, 13, 15, 17, 19)
	// The next generation cannot be published: an entry of the store is of a kind nobody knows.
	stray := filepath.Join(root, "stray")
	mustOK(t, os.WriteFile(stray, []byte("?"), 0o644))
	before := df120Packs(t, root)
	rep, err := s.maintainOnline(context.Background(), b4Opts())
	mustOK(t, err)
	if p := rep.Protect; p == nil || p.Meta.Published || !strings.Contains(p.Meta.Deferred, "stray") || p.Meta.Seq != 1 || p.Pinned == 0 || p.Retired != 0 {
		t.Fatalf("a pass that cannot publish: %+v %+v", rep.Protect, rep.Protect.Meta)
	}
	if after := df120Packs(t, root); slices.Equal(before, after) {
		t.Fatal("fixture: the pass repacked nothing")
	}
	dest, _ := df156Restore(t, doms[1:3])
	r, err := OpenStore(dest)
	mustOK(t, err)
	df156Same(t, "the pinned generation", want, df156State(t, r))
	r.Close()
	mustOK(t, os.Remove(stray))
	rep, err = s.maintainOnline(context.Background(), b4Opts())
	mustOK(t, err)
	if p := rep.Protect; !p.Meta.Published || p.Meta.Seq != 2 || p.Pinned != 0 || p.Retired == 0 {
		t.Fatalf("the next generation: %+v %+v", rep.Protect, rep.Protect.Meta)
	}
	want = df156State(t, s)
	mustOK(t, s.Close())
	dest, _ = df156Restore(t, []string{doms[0], doms[3]})
	r, err = OpenStore(dest)
	mustOK(t, err)
	df156Same(t, "the next generation", want, df156State(t, r))
	mustOK(t, r.Close())

	// A lost pack: the store is damaged, so the good generation stays, and a missing domain holds everything.
	pack := filepath.Join(root, df120Packs(t, root)[0])
	aside := filepath.Join(t.TempDir(), "p")
	mustOK(t, os.Rename(pack, aside))
	if rep := df156Sync(t, root); rep.Meta.Published || rep.Meta.Deferred == "" || rep.Meta.Seq != 2 || rep.Retired != 0 {
		t.Fatalf("a damaged store: %+v", rep.Meta)
	}
	mustOK(t, os.Rename(aside, pack))
	mustOK(t, os.Rename(doms[0], doms[0]+".away"))
	s, err = OpenStore(root)
	mustOK(t, err)
	_, err = s.PutObject("b", "more", []byte("more"), "text/x", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	if rep := df156Sync(t, root); rep.Meta.Published || rep.Meta.Deferred == "" || rep.Meta.Seq != 2 {
		t.Fatalf("a missing domain: %+v", rep.Meta)
	}
	mustOK(t, os.Rename(doms[0]+".away", doms[0]))
	if rep := df156Sync(t, root); !rep.Meta.Published || rep.Meta.Seq != 3 {
		t.Fatalf("the domain is back: %+v", rep.Meta)
	}
}

// TestDF156IncrementalAndBounded: a pass that changed nothing writes nothing, a small change writes little, a store's many small
// generations stay in few metadata packs with bounded garbage, and a reopened store goes on from the domains.
func TestDF156IncrementalAndBounded(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	df156Rich(t, root)
	racy := protMetaRacy
	protMetaRacy = 0
	defer func() { protMetaRacy = racy }()
	doms := df156Init(t, root, 4, 2, 2)
	s, err := OpenStore(root)
	mustOK(t, err)
	sync1 := func() protMetaReport {
		t.Helper()
		rep, err := s.protectSync(context.Background(), 0, nil, nil)
		mustOK(t, err)
		if len(rep.Bad) != 0 || rep.Meta.Deferred != "" {
			t.Fatalf("%+v %+v", rep, rep.Meta)
		}
		return *rep.Meta
	}
	first := sync1()
	if rep := sync1(); rep.Published || rep.Encoded.Written != 0 || rep.NewBytes != 0 || rep.Seq != 1 {
		t.Fatalf("nothing changed: %+v", rep)
	}
	size := func() (n int64) {
		for _, d := range doms {
			ms, _ := filepath.Glob(filepath.Join(d, protDomainSub, "*", protMetaDir, "*"))
			for _, p := range ms {
				n += allocatedBytes(p)
			}
		}
		return n
	}
	start, most, written := size(), 0, int64(0)
	for i := range 60 {
		_, err := s.PutObject("b", fmt.Sprintf("n%d", i%7), df156Noise(uint64(1000+i), 3000), "text/x", nil)
		mustOK(t, err)
		if i%20 == 10 { // the table comes from the domains again
			mustOK(t, s.Close())
			s, err = OpenStore(root)
			mustOK(t, err)
		}
		rep := sync1()
		if !rep.Published {
			t.Fatalf("change %d: %+v", i, rep)
		}
		most, written = max(most, rep.MetaPacks), written+rep.NewBytes
	}
	t.Logf("first %d bytes; 60 changes of 3000 bytes wrote %d, at most %d packs, %d bytes allocated then %d", first.NewBytes, written, most, start, size())
	if most > 14 || written > 60*first.NewBytes/8 || size() > 3*start {
		t.Fatal("generations are not incremental, or pile up")
	}
	want := df156State(t, s)
	mustOK(t, s.Close())
	dest, _ := df156Restore(t, doms[:2])
	r, err := OpenStore(dest)
	mustOK(t, err)
	defer r.Close()
	df156Same(t, "the last generation", want, df156State(t, r))
}

// TestDF156CrashCuts: a pass cut anywhere leaves the previous generation or the new one in every pair of domains, and the next
// pass finishes and leaves no other file behind.
func TestDF156CrashCuts(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	doms := df156Init(t, root, 3, 2, 1)
	defer func() { testHook = nil }()
	crash := errors.New("crash")
	for i, cut := range []struct {
		hook string
		n    int
	}{{hookProtMetaCaptured, 1}, {"protect-before-publish", 1}, {"protect-before-publish", 2}, {hookProtMetaEncoded, 1},
		{hookProtMetaRoot, 1}, {hookProtMetaRoot, 2}, {hookProtMetaPublished, 1}} {
		for j := range 8 {
			_, err := s.PutObject("b", fmt.Sprintf("k%d", j), df156Noise(uint64(i*10+j), 30_000), "text/x", nil)
			mustOK(t, err)
		}
		was := df156State(t, s)
		if rep, err := s.protectSync(context.Background(), 0, nil, nil); err != nil || !rep.Meta.Published {
			t.Fatalf("%v %+v", err, rep.Meta)
		}
		_, err := s.PutObject("b", "k0", df156Noise(uint64(i+900), 50_000), "text/x", nil)
		mustOK(t, err)
		s.sealSegments() // a pack to encode, too
		now := df156State(t, s)
		n := cut.n
		testHook = func(p string) {
			if p == cut.hook {
				if n--; n == 0 {
					panic(crash)
				}
			}
		}
		func() {
			defer func() {
				testHook = nil
				if r := recover(); r != crash {
					t.Fatalf("%s: recovered %v", cut.hook, r)
				}
			}()
			s.protectSync(context.Background(), 0, nil, nil)
		}()
		for _, pair := range [][]string{{doms[0], doms[1]}, {doms[1], doms[2]}, {doms[0], doms[2]}} {
			dest, _ := df156Restore(t, pair)
			r, err := OpenStore(dest)
			mustOK(t, err)
			if got := df156State(t, r); !maps.Equal(got, was) && !maps.Equal(got, now) {
				t.Fatalf("%s %d: neither the generation before nor the one after", cut.hook, cut.n)
			}
			r.Close()
		}
		rep, err := s.protectSync(context.Background(), 0, nil, nil)
		if err != nil || len(rep.Bad) != 0 || rep.Meta.Deferred != "" {
			t.Fatalf("%s: the next pass: %v %+v %+v", cut.hook, err, rep, rep.Meta)
		}
		var c protRepairReport
		mustOK(t, protectRepairFiles(context.Background(), root, nil, false, &c))
		if c.Meta.RootCopies != 3 || len(c.Meta.Damaged)+len(c.Meta.Unavailable) != 0 {
			t.Fatalf("%s: %+v", cut.hook, c.Meta)
		}
		for _, d := range doms {
			roots, _ := filepath.Glob(filepath.Join(d, protDomainSub, "*", protMetaDir, "gen-*"))
			sets, _ := filepath.Glob(filepath.Join(d, protDomainSub, "*", protMetaDir, "*"+protFileExt))
			tmp, _ := filepath.Glob(filepath.Join(d, protDomainSub, "*", protMetaDir, "tmp", "*"))
			if len(roots) != 1 || len(sets) > rep.Meta.MetaPacks || len(tmp) != 0 {
				t.Fatalf("%s: left in %s: %v %v %v", cut.hook, d, roots, sets, tmp)
			}
		}
	}
	mustOK(t, s.Close())
}

// TestDF156DomainReplaced: with a new directory in place of a lost domain, the next generation has its full strength
// again, also for the metadata that did not change: the new domain and any one other give the store back.
func TestDF156DomainReplaced(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	df156Rich(t, root)
	racy := protMetaRacy
	protMetaRacy = 0
	defer func() { protMetaRacy = racy }()
	doms := df156Init(t, root, 4, 2, 2)
	df156Sync(t, root)
	mustOK(t, os.RemoveAll(doms[1]))
	doms[1] += "-new"
	mustOK(t, protectInit(root, protInitOptions{K: 2, M: 2, Domains: doms, SharedDevice: true}))
	rep := df156Sync(t, root)
	if !rep.Meta.Published || rep.Uncovered+rep.Degraded+len(rep.Bad) != 0 {
		t.Fatalf("%+v %+v", rep, rep.Meta)
	}
	src, err := OpenStoreShared(root)
	mustOK(t, err)
	want := df156State(t, src)
	src.Close()
	for _, other := range []int{0, 2, 3} {
		dest, _ := df156Restore(t, []string{doms[1], doms[other]})
		r, err := OpenStore(dest)
		mustOK(t, err)
		df156Same(t, fmt.Sprintf("the new domain and domain %d", other), want, df156State(t, r))
		r.Close()
	}
}

// TestDF156DamageAndRefusals: damaged roots and metadata columns within the class are read around, found by check and
// written again by repair; beyond it a restore says what is missing and leaves nothing. Sets of two stores
// need a name, a destination is never replaced, and a store before DF156 or beside a remote is told what it lacks.
func TestDF156DamageAndRefusals(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	df156Rich(t, root)
	doms := df156Init(t, root, 4, 2, 2)
	df156Sync(t, root)
	s, err := OpenStore(root)
	mustOK(t, err)
	want := df156State(t, s)
	mustOK(t, s.Close())
	glob := func(d int, pat string) string {
		t.Helper()
		ms, _ := filepath.Glob(filepath.Join(doms[d], protDomainSub, "*", protMetaDir, pat))
		if len(ms) == 0 {
			t.Fatalf("no %s in domain %d", pat, d)
		}
		slices.SortFunc(ms, func(a, b string) int { return int(allocatedSize(b) - allocatedSize(a)) })
		return ms[0]
	}
	exact := func(what string) {
		t.Helper()
		dest, _ := df156Restore(t, doms)
		r, err := OpenStore(dest)
		mustOK(t, err)
		df156Same(t, what, want, df156State(t, r))
		r.Close()
	}
	df141Overwrite(t, glob(0, "gen-*"), 40, []byte("zz"))
	mustOK(t, os.Remove(glob(1, "gen-*")))
	col := glob(0, "*"+protFileExt)
	df141Overwrite(t, col, allocatedSize(col)/2, []byte("damaged"))
	df141Overwrite(t, glob(2, "*"+protFileExt), 9000, make([]byte, 5000))
	exact("damage within the class")
	var c protRepairReport
	mustOK(t, protectRepairFiles(context.Background(), root, nil, false, &c))
	if c.Meta.RootCopies != 2 || len(c.Meta.Damaged) < 3 || len(c.Meta.Unavailable) != 0 {
		t.Fatalf("check: %+v", c.Meta)
	}
	rep, vr, err := protectRepair(context.Background(), root, nil)
	if err != nil || !vr.OK() || rep.MetaRewritten == 0 {
		t.Fatalf("repair: %v %+v", err, rep)
	}
	c = protRepairReport{}
	mustOK(t, protectRepairFiles(context.Background(), root, nil, false, &c))
	if c.Meta.RootCopies != 4 || len(c.Meta.Damaged)+len(c.Meta.Unavailable) != 0 {
		t.Fatalf("check after the repair: %+v", c.Meta)
	}
	exact("after the repair")

	parent := t.TempDir()
	fails := func(what, why string, doms []string, set string, dest string) protRestoreReport {
		t.Helper()
		rr, _, err := protectRestore(context.Background(), doms, set, dest)
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Fatalf("%s: %v", what, err)
		}
		if ents, _ := os.ReadDir(parent); len(ents) != 0 {
			t.Fatalf("%s left %v", what, ents)
		}
		return rr
	}
	R := filepath.Join(parent, "R")
	fails("an existing destination", "exists", doms, "", root)
	fails("no domain", "no protection set", []string{parent}, "", R)
	fails("one of four domains", "do not hold enough", doms[:1], "", R)
	// Three of four copies of one stripe damaged: every column is there and too few are intact.
	for d := range 3 {
		col := glob(d, "*"+protFileExt)
		b := df141Read(t, col)
		m, err := readProtMeta(bytes.NewReader(b), int64(len(b)))
		mustOK(t, err)
		for off := m.g.metaLen(m.first, m.count, m.all); off < int64(len(b))-m.g.metaLen(m.first, m.count, m.all)-protTailBytes; off += 4000 {
			b[off] ^= 1
		}
		mustOK(t, os.WriteFile(col, b, 0o644))
	}
	if rr := fails("three damaged columns", "do not hold enough", doms, "", R); len(rr.Unrecoverable) == 0 {
		t.Fatalf("%+v", rr)
	}
	for d := range doms {
		df141Overwrite(t, glob(d, "gen-*"), 40, []byte("zz"))
	}
	fails("no intact root", "no intact metadata generation", doms, "", R)
	if rep := df156Sync(t, root); !rep.Meta.Published { // nothing readable to build on: all of it again
		t.Fatalf("over damaged roots: %+v", rep.Meta)
	}
	exact("rebuilt over damaged roots")

	// A second store in the same domains.
	other := filepath.Join(t.TempDir(), "O")
	o, err := OpenStore(other)
	mustOK(t, err)
	mustOK(t, o.CreateBucket("other"))
	mustOK(t, o.Close())
	mustOK(t, protectInit(other, protInitOptions{K: 2, M: 2, Domains: doms, SharedDevice: true}))
	df156Sync(t, other)
	fails("two stores", "choose one with -set", doms, "", R)
	cfg, err := readProtectConfig(other)
	mustOK(t, err)
	if rr, _, err := protectRestore(context.Background(), doms, cfg.Set, R); err != nil || rr.StoreID == "" || rr.Set != cfg.Set {
		t.Fatalf("by name: %v %+v", err, rr)
	}

	// A remote that does not validate is damage (DF233: a remote is covered): the pass keeps the last generation.
	mustOK(t, os.WriteFile(filepath.Join(other, remoteConfigName), []byte("{}"), 0o600))
	o, err = OpenStore(root)
	mustOK(t, err)
	defer o.Close()
	mustOK(t, os.WriteFile(filepath.Join(root, remoteConfigName), []byte("{}"), 0o600))
	sr, err := o.protectSync(context.Background(), 0, nil, nil)
	if err != nil || sr.Meta.Published || !strings.Contains(sr.Meta.Deferred, "REMOTE.json") {
		t.Fatalf("beside a remote: %v %+v", err, sr.Meta)
	}
}

// TestDF156LooseAndBodies: chunks and manifests that are files of their own, and authority bodies, come back; a loose chunk that no
// longer holds what its name says stops the next generation and leaves the last one.
func TestDF156LooseAndBodies(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	for i := range 20 {
		_, err := s.PutObject("b", fmt.Sprint(i), df156Noise(uint64(i), 100+i*20_000), "text/x", nil)
		mustOK(t, err)
	}
	df156Init(t, root, 3, 2, 1)
	want := df156State(t, s)
	mustOK(t, s.Close())
	if rep := df156Sync(t, root); !rep.Meta.Published {
		t.Fatalf("%+v", rep.Meta)
	}
	st, err := protectStatus(root)
	mustOK(t, err)
	kinds := st.Metadata.Covered
	if os.Getenv("ZEROS3_G1_RETIRE_ALL") == "1" && kinds["bodies"].Files == 0 || os.Getenv("ZEROS3_G1_RETIRE_ALL") != "1" && kinds["chunks"].Files < 20 {
		t.Fatalf("fixture: %+v", kinds)
	}
	cfg, err := readProtectConfig(root)
	mustOK(t, err)
	doms := []string{cfg.Domains[0].Path, cfg.Domains[2].Path}
	exact := func() {
		t.Helper()
		dest, _ := df156Restore(t, doms)
		r, err := OpenStore(dest)
		mustOK(t, err)
		df156Same(t, "loose files and bodies", want, df156State(t, r))
		r.Close()
	}
	exact()
	loose, _ := filepath.Glob(filepath.Join(root, "chunks", "*", "*", "*"))
	if len(loose) == 0 { // retired onto bodies
		return
	}
	// Since DF201 the generation gives a chunk it has its bytes back; one written after it stops the next generation, as ever.
	b := df141Read(t, loose[0])
	df141Overwrite(t, loose[0], 0, []byte{^b[0]})
	if rep := df156Sync(t, root); rep.Meta.Published || rep.Meta.Seq != 1 || len(rep.Bad) != 0 || rep.Mended == nil || len(rep.Mended.Mended) != 1 || !bytes.Equal(df141Read(t, loose[0]), b) {
		t.Fatalf("a damaged loose chunk that the generation has: %+v %+v", rep, rep.Mended)
	}
	exact()
	s, err = OpenStore(root)
	mustOK(t, err)
	sum, err := s.casWrite(df156Noise(77, 30_000))
	mustOK(t, err)
	df141Overwrite(t, s.chunkPath(sum), 5, []byte("damaged"))
	rep, err := s.protectSync(context.Background(), 0, nil, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	if rep.Meta.Published || rep.Meta.Seq != 1 || len(rep.Bad) != 1 || !strings.Contains(rep.Bad[0], "bytes its name says") {
		t.Fatalf("a damaged loose chunk: %+v %+v", rep, rep.Meta)
	}
	exact()
}

// TestDF156OwnershipAndOldConfiguration: a rebuilt store may use the sets but not write them until it takes them over; then it goes
// on with the next generation and encodes no pack again. A version 1 configuration keeps packs only, as before, and
// init raises it without encoding a pack.
func TestDF156OwnershipAndOldConfiguration(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 4, 2, 2)
	conf := filepath.Join(l.dir, protConfigName)
	b := bytes.Replace(df141Read(t, conf), []byte(`"format_version": 2`), []byte(`"format_version": 1`), 1)
	mustOK(t, os.WriteFile(conf, b, 0o644))
	for _, d := range l.doms {
		ms, _ := filepath.Glob(filepath.Join(d, protDomainSub, "*", protMetaDir))
		mustOK(t, os.RemoveAll(ms[0]))
	}
	if rep := l.sync(t); rep.Meta != nil || rep.Encoded.Packs != 0 {
		t.Fatalf("version 1: %+v", rep)
	}
	if st := l.status(t); st.Metadata != nil || !strings.Contains(st.Limits, "managed backup") {
		t.Fatalf("version 1 status: %+v", st)
	}
	if _, _, err := protectRestore(context.Background(), l.doms, "", filepath.Join(t.TempDir(), "R")); err == nil || !strings.Contains(err.Error(), "no intact metadata generation") {
		t.Fatalf("restore of packs only: %v", err)
	}
	l.init(t, protInitOptions{K: 2, M: 2, Domains: l.doms, SharedDevice: true})
	if rep := l.sync(t); !rep.Meta.Published || rep.Encoded.Packs != 0 {
		t.Fatalf("raised: %+v %+v", rep, rep.Meta)
	}
	packs := l.status(t).Packs
	mustOK(t, os.RemoveAll(l.dir))
	dest, _ := df156Restore(t, l.doms[1:3])
	l.dir = dest
	l.exact(t)
	s, err := OpenStore(dest)
	mustOK(t, err)
	if _, err := s.protectSync(context.Background(), 0, nil, nil); !errors.Is(err, errProtNotOwner) {
		t.Fatalf("a rebuilt store writes the sets: %v", err)
	}
	mustOK(t, s.Close())
	l.init(t, protInitOptions{K: 2, M: 2, Domains: l.doms, SharedDevice: true, Adopt: true})
	rep := l.sync(t)
	if !rep.Meta.Published || rep.Meta.Seq != 2 || rep.Encoded.Packs != 0 || rep.Covered != packs || rep.Retired != 0 {
		t.Fatalf("after adoption: %+v %+v", rep, rep.Meta)
	}
	mustOK(t, os.RemoveAll(l.dir))
	l.dir, _ = df156Restore(t, []string{l.doms[0], l.doms[3]})
	l.exact(t)
}

// ---- formats ----------------------------------------------------------------------------------------------------------

func df156Table() (ents []protMetaEnt) {
	r := rand.New(rand.NewPCG(156, 1))
	for i := range 3000 {
		e := protMetaEnt{path: fmt.Sprintf("chunks/%02x/%06d", i%7, i), mode: 0o644, mtime: r.Int64() - 1<<62, ctime: int64(i), ino: r.Uint64()}
		switch i % 11 {
		case 0:
			e = protMetaEnt{path: e.path, kind: protEntDir, mode: 0o755}
		case 1:
			e = protMetaEnt{path: fmt.Sprintf("packs/%064x.pack", i), kind: protEntPack, mode: 0o600, size: 100, mtime: 5}
		default:
			n := r.IntN(4)
			if i == 5 {
				n = 3*protTableRows + 7
			}
			for range n {
				row := protMetaRow{n: 1 + r.Int64N(protMetaPiece), pack: r.Uint64N(9)}
				if row.pack != 0 {
					row.sum = sha256.Sum256(fmt.Append(nil, r.Uint64()))
				}
				e.rows = append(e.rows, row)
				e.size += row.n
			}
		}
		ents = append(ents, e)
	}
	slices.SortFunc(ents, func(a, b protMetaEnt) int { return strings.Compare(a.path, b.path) })
	return ents
}

// TestDF156Table: the table round-trips in bounded pieces, one changed entry changes one piece, and no cut or changed piece passes
// for a table in the wrong order.
func TestDF156Table(t *testing.T) {
	ents := df156Table()
	enc := func(ents []protMetaEnt) (ps [][]byte) {
		mustOK(t, encodeProtTable(ents, func(b []byte) error { ps = append(ps, slices.Clone(b)); return nil }))
		return ps
	}
	ps := enc(ents)
	var got []protMetaEnt
	var err error
	for _, p := range ps {
		if len(p) > cdcMaxChunkSize {
			t.Fatalf("a piece of %d bytes", len(p))
		}
		got, err = decodeProtTable(p, got)
		mustOK(t, err)
	}
	if !slices.EqualFunc(got, ents, func(a, b protMetaEnt) bool { return a.same(&b) && a.ctime == b.ctime && a.ino == b.ino }) {
		t.Fatal("the table differs")
	}
	if len(ps) < 5 {
		t.Fatalf("%d pieces", len(ps))
	}
	ents[len(ents)/2].mtime++
	diff := 0
	for _, p := range enc(ents) {
		if !slices.ContainsFunc(ps, func(q []byte) bool { return bytes.Equal(p, q) }) {
			diff++
		}
	}
	if diff != 1 {
		t.Fatalf("one entry changed %d pieces", diff)
	}
	if first, err := decodeProtTable(ps[1], nil); err == nil {
		if _, err := decodeProtTable(ps[0], first); err == nil {
			t.Fatal("pieces in the wrong order were accepted")
		}
	}
}

func FuzzDF156Table(f *testing.F) {
	encodeProtTable(df156Table()[:40], func(b []byte) error { f.Add(slices.Clone(b)); return nil })
	f.Add([]byte(protTableMagic))
	f.Fuzz(func(t *testing.T, b []byte) {
		ents, err := decodeProtTable(b, nil)
		if err != nil {
			return
		}
		for _, e := range ents {
			if !filepath.IsLocal(e.path) || e.covered() > e.size || e.covered() < 0 {
				t.Fatalf("accepted %+v", e)
			}
		}
		var again []protMetaEnt
		if err := encodeProtTable(ents, func(b []byte) (err error) { again, err = decodeProtTable(b, again); return err }); err != nil {
			t.Fatal(err)
		}
		if !slices.EqualFunc(ents, again, func(a, b protMetaEnt) bool { return a.same(&b) }) {
			t.Fatal("does not round-trip")
		}
	})
}

// TestDF156Root: a root that was changed anywhere, names a pack twice, or belongs to another sequence number is refused.
func TestDF156Root(t *testing.T) {
	g := &protGeneration{Version: 1, StoreID: "s", Set: strings.Repeat("a", 32), Seq: 7, NextPack: 3, K: 1, M: 1,
		Packs: []protGenPack{{N: 2, ID: strings.Repeat("b", 64), Size: 500}}, Table: []protGenPiece{{Sum: strings.Repeat("c", 64), Bytes: 9, Pack: 2}}}
	data, err := sealJSON(g, &g.Sum)
	mustOK(t, err)
	path := filepath.Join(t.TempDir(), "r")
	read := func(b []byte, seq uint64) error {
		mustOK(t, os.WriteFile(path, b, 0o644))
		_, err := readProtGen(path, seq)
		return err
	}
	mustOK(t, read(data, 7))
	if read(data, 8) == nil {
		t.Fatal("another sequence number")
	}
	for i := range data {
		b := slices.Clone(data)
		if b[i] ^= 1; read(b, 7) == nil {
			t.Fatalf("a changed byte at %d", i)
		}
	}
	for name, change := range map[string]func(g *protGeneration){
		"version":  func(g *protGeneration) { g.Version = 2 },
		"twice":    func(g *protGeneration) { g.Packs = append(g.Packs, g.Packs[0]) },
		"unnamed":  func(g *protGeneration) { g.Table[0].Pack = 1 },
		"no table": func(g *protGeneration) { g.Table = nil },
	} {
		c := *g
		c.Packs, c.Table = slices.Clone(g.Packs), slices.Clone(g.Table)
		change(&c)
		b, err := sealJSON(&c, &c.Sum)
		mustOK(t, err)
		if read(b, 7) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
