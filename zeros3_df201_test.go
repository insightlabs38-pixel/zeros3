package main

// Metadata mended in place, and generations beside a store without domains (DF201, section 16j3).

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func df201Files(t *testing.T, root string) map[string][]byte {
	t.Helper()
	m := map[string][]byte{}
	mustOK(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		m[rel] = df141Read(t, p)
		return nil
	}))
	return m
}

// df201Subject reports a file that is authority outside packs.
func df201Subject(rel string) bool {
	why, _ := protMetaClass(rel)
	return why == "" && !strings.HasSuffix(rel, packFileSuffix)
}

func df201Copy(t *testing.T, from string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "C")
	mustOK(t, os.CopyFS(to, os.DirFS(from)))
	return to
}

// df201Later changes a store after its generation in every way that makes the generation old: overwrites, a snapshot deleted and one
// taken, the journal sealed, a new volume generation, a new tree generation. It returns the deleted snapshot.
func df201Later(t *testing.T, root, vol string) (deleted string) {
	t.Helper()
	s := b4OpenMaint(t, root)
	snaps, err := s.listSnapshots()
	mustOK(t, err)
	deleted = snaps[0].SnapshotID
	mustOK(t, os.Remove(s.snapshotPath(deleted)))
	for i := range 30 {
		_, err := s.PutObject("b", fmt.Sprintf("later/%02d", i), df156Noise(uint64(900+i), 300+i*700), "text/x", nil)
		mustOK(t, err)
	}
	mustOK(t, s.DeleteObject("b", "s/03"))
	df140Snap(t, s, "b")
	sess, err := s.VolumeOpenSession(vol, 0, [16]byte{7})
	mustOK(t, err)
	_, err = sess.WriteAt(df156Noise(905, 9000), 200_000)
	mustOK(t, err)
	_, _, err = sess.Publish()
	mustOK(t, err)
	mustOK(t, sess.Close())
	mustOK(t, s.Close())
	return deleted
}

func df201State(t *testing.T, root string) map[string]string {
	t.Helper()
	s, err := OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	return df156State(t, s)
}

// TestDF201EveryFile: without domains, every covered file of a store that went on after its generation comes back byte for byte, be it damaged
// in the middle, at its start, cut short or (where the store needs it) gone, and nothing else changes. The whole repair then
// leaves the state a user can reach, commits after the generation included.
func TestDF201EveryFile(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ := df156Rich(t, root)
	s := b4OpenMaint(t, root)
	df140Snap(t, s, "b")
	mustOK(t, s.Close())
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	if rep := df156Sync(t, root); rep.Meta == nil || !rep.Meta.Published || len(rep.Bad) > 0 {
		t.Fatalf("no generation beside the store: %+v", rep)
	}
	df201Later(t, root, vol)
	want, state := df201Files(t, root), df201State(t, root)
	src := func() *mendSource {
		p, err := openMendPlaces(root, nil)
		mustOK(t, err)
		defer p.close()
		src, err := openMendSource(p)
		mustOK(t, err)
		return src
	}()
	defer src.r.close()
	want = df201Files(t, root)
	dir := df201Copy(t, root)
	seen := map[string]int{}
	for i := range src.ents {
		e := &src.ents[i]
		b, there := want[e.path]
		if e.kind != protEntFile || !there || e.path == "journal/visibility.log" {
			continue
		}
		top, _, _ := strings.Cut(e.path, "/")
		if seen[top]++; seen[top] > 8 {
			continue
		}
		path := filepath.Join(dir, e.path)
		n := int(min(e.size, int64(len(b))))
		for kind, bad := range map[string][]byte{
			"middle": slices.Concat(b[:n/2], []byte{^b[n/2]}, b[n/2+1:]),
			"start":  slices.Concat(make([]byte, min(n, 512)), b[min(n, 512):]),
			"cut":    b[:n/3],
			"gone":   nil,
		} {
			if bytes.Equal(bad, b) {
				continue
			}
			needed := strings.HasPrefix(e.path, "journal/") || e.path == protConfigName || e.path == "FORMAT.json"
			if bad == nil {
				if !needed {
					continue
				}
				mustOK(t, os.Remove(path))
			} else {
				mustOK(t, os.WriteFile(path, bad, 0o644))
			}
			rep, err := mendStore(dir, nil, mendOptions{apply: true})
			mustOK(t, err)
			whole := b
			if kind == "cut" && mendGrows(e.path) { // nothing says what was appended since
				whole = b[:e.size]
			}
			if got := df141Read(t, path); !bytes.Equal(got, whole) {
				t.Fatalf("%s, %s: not the same file again: %+v", e.path, kind, rep)
			}
			if len(rep.Unrepaired) > 0 || len(rep.Mended)+len(rep.Restored) != 1 {
				t.Fatalf("%s, %s: %+v", e.path, kind, rep)
			}
			if len(whole) != len(b) {
				mustOK(t, os.WriteFile(path, b, 0o644))
			}
		}
	}
	for _, top := range []string{"FORMAT.json", protConfigName, "journal", "snapshots", volumesDir, fileTreesDir} {
		if seen[top] == 0 {
			t.Fatalf("no %s in the fixture: %v", top, seen)
		}
	}
	got := df201Files(t, dir)
	for rel, b := range want {
		if df201Subject(rel) && !bytes.Equal(got[rel], b) {
			t.Fatalf("%s changed", rel)
		}
	}
	// All at once, through the command's own path.
	for _, rel := range []string{"FORMAT.json", "journal/visibility.log", protConfigName} {
		b := want[rel]
		at := int64(len(b) / 3)
		if e := src.at(rel); e != nil {
			at = e.size - e.size/3
		}
		df141Overwrite(t, filepath.Join(dir, rel), at, []byte("\x00\x01damage"))
	}
	rep, vr, err := protectRepair(context.Background(), dir, nil)
	if err != nil || !vr.OK() || rep.Mend == nil || len(rep.Mend.Unrepaired) > 0 {
		t.Fatalf("repair: %v %+v %+v", err, vr.Issues, rep.Mend)
	}
	df156Same(t, "after everything", state, df201State(t, dir))
}

// TestDF201RandomDamage: whatever is damaged, in the store or in the generation, a mend leaves every byte either as it was before the
// damage or as the damage left it, touches no sound file, and brings back what a sound generation covers.
func TestDF201RandomDamage(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ := df156Rich(t, root)
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, root)
	deleted := df201Later(t, root, vol)
	want := df201Files(t, root)
	p, err := openMendPlaces(root, nil)
	mustOK(t, err)
	src, err := openMendSource(p)
	mustOK(t, err)
	defer src.r.close()
	p.close()
	var subjects []string
	for rel := range want {
		if df201Subject(rel) && len(want[rel]) > 0 {
			subjects = append(subjects, rel)
		}
	}
	slices.Sort(subjects)
	trials := 40
	if testing.Short() {
		trials = 12
	}
	mended, refused := 0, 0
	for seed := range trials {
		r := rand.New(rand.NewPCG(201, uint64(seed)))
		dir := df201Copy(t, root)
		copyHurt := r.IntN(4) == 0
		if copyHurt {
			ms, _ := filepath.Glob(filepath.Join(dir, protLocalDir, protMetaDir, "*"+protFileExt))
			pth := ms[r.IntN(len(ms))]
			df141Overwrite(t, pth, r.Int64N(allocatedSize(pth)), []byte("the copy is damaged too"))
		}
		hurt := map[string]int64{} // where the damage starts, and
		whole := map[string]bool{} // whether it is inside what the generation has
		for range 1 + r.IntN(4) {
			rel := subjects[r.IntN(len(subjects))]
			if r.IntN(3) == 0 {
				rel = "journal/visibility.log"
			}
			b := want[rel]
			path := filepath.Join(dir, rel)
			at := r.Int64N(int64(len(b)))
			n := min([]int64{1, 512, 4096, 1 << 20}[r.IntN(4)], int64(len(b))-at)
			if _, dup := hurt[rel]; dup {
				continue
			}
			hurt[rel] = at
			e := src.at(rel)
			whole[rel] = !copyHurt && e != nil && at+n <= e.size && bytes.Equal(df201Captured(t, src, e), b[:min(e.size, int64(len(b)))])
			if r.IntN(6) == 0 {
				mustOK(t, os.Truncate(path, at))
				whole[rel] = whole[rel] && e.size == int64(len(b))
				continue
			}
			x := make([]byte, n)
			for i := range x {
				x[i] = b[at+int64(i)] ^ byte(1+r.IntN(255))
			}
			df141Overwrite(t, path, at, x)
		}
		bad := df201Files(t, dir)
		rep, err := mendStore(dir, nil, mendOptions{apply: true})
		if err != nil {
			if !copyHurt {
				t.Fatalf("seed %d: %v", seed, err)
			}
			refused++
			rep = &mendReport{}
		}
		got := df201Files(t, dir)
		if _, back := got["snapshots/"+deleted+".snap"]; back {
			t.Fatalf("seed %d: a deleted snapshot came back", seed)
		}
		for rel, g := range got {
			o, b := want[rel], bad[rel]
			if bytes.Equal(g, o) {
				if !bytes.Equal(b, o) {
					mended++
				}
				continue
			}
			if whole[rel] {
				t.Fatalf("seed %d: %s, damaged at %d, was not brought back: %+v", seed, rel, hurt[rel], rep)
			}
			if _, was := bad[rel]; !was {
				t.Fatalf("seed %d: %s appeared", seed, rel)
			}
			if e := src.at(rel); len(g) != len(b) && len(g) != len(o) && !(int64(len(g)) == e.size && (mendGrows(rel) || rel == "journal/visibility.log")) {
				t.Fatalf("seed %d: %s has %d bytes, had %d and %d damaged", seed, rel, len(g), len(o), len(b))
			}
			for i := range g {
				if !(i < len(b) && g[i] == b[i] || i < len(o) && g[i] == o[i]) {
					t.Fatalf("seed %d: %s at %d holds neither the old nor the damaged byte", seed, rel, i)
				}
			}
		}
		mustOK(t, os.RemoveAll(dir))
	}
	t.Logf("%d files mended, %d generations refused", mended, refused)
	if mended < trials/2 {
		t.Fatalf("only %d files were mended", mended)
	}
}

func df201Captured(t *testing.T, src *mendSource, e *protMetaEnt) []byte {
	t.Helper()
	var b []byte
	for _, r := range e.rows {
		if r.pack == 0 {
			b = append(b, make([]byte, r.n)...)
			continue
		}
		x, err := src.r.piece(r.pack, r.sum)
		mustOK(t, err)
		b = append(b, x...)
	}
	return b
}

// df201Small is a store with objects, protected beside itself, with a generation and commits after it.
func df201Small(t *testing.T) (root string, state map[string]string) {
	t.Helper()
	root = filepath.Join(t.TempDir(), "S")
	s := b4OpenMaint(t, root)
	mustOK(t, s.CreateBucket("b"))
	for i := range 200 {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i), df156Noise(uint64(i), 100+i*40), "text/x", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, root)
	s = b4OpenMaint(t, root)
	for i := range 20 {
		_, err := s.PutObject("b", fmt.Sprintf("late%03d", i), df156Noise(uint64(500+i), 900), "text/x", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	return root, df201State(t, root)
}

func df201End(t *testing.T, root, rel string) int64 {
	t.Helper()
	p, err := openMendPlaces(root, nil)
	mustOK(t, err)
	defer p.close()
	src, err := openMendSource(p)
	mustOK(t, err)
	defer src.r.close()
	if e := src.at(rel); e != nil {
		return e.size
	}
	t.Fatalf("the generation has no %s", rel)
	return 0
}

// TestDF201OpenMends: an owner's open that would refuse a damaged journal, or cut or remove a damaged segment, mends them first and has every
// commit, also those after the generation. Damage after the generation's end is refused as before, and nothing is written.
func TestDF201OpenMends(t *testing.T) {
	g1CDCSpecific(t, "small-object segments")
	root, state := df201Small(t)
	segs, _ := filepath.Glob(filepath.Join(root, segDirName, "*"))
	if len(segs) != 1 {
		t.Fatalf("segments: %v", segs)
	}
	seg := segDirName + "/" + filepath.Base(segs[0])
	const raw = "journal/visibility.log"
	jend, send := df201End(t, root, raw), df201End(t, root, seg)
	for name, hurt := range map[string]func(dir string){
		"journal":        func(dir string) { df141Overwrite(t, filepath.Join(dir, raw), jend/2, make([]byte, 600)) },
		"journal start":  func(dir string) { df141Overwrite(t, filepath.Join(dir, raw), 0, make([]byte, 5000)) },
		"segment header": func(dir string) { df141Overwrite(t, filepath.Join(dir, seg), 0, make([]byte, 512)) },
		"segment":        func(dir string) { df141Overwrite(t, filepath.Join(dir, seg), send/3, []byte("damaged records")) },
		"both and the format": func(dir string) {
			df141Overwrite(t, filepath.Join(dir, raw), jend/3, []byte("damage"))
			df141Overwrite(t, filepath.Join(dir, seg), send/2, []byte("damage"))
			mustOK(t, os.Remove(filepath.Join(dir, "FORMAT.json")))
		},
		"history sealed": func(dir string) {
			_, err := sealJournalStore(dir, true, 1)
			mustOK(t, err)
			df156Sync(t, dir)
			hist, _ := filepath.Glob(filepath.Join(dir, "journal", journalHistoryDir, "*"))
			if len(hist) == 0 {
				t.Fatal("no sealed history")
			}
			df141Overwrite(t, hist[0], allocatedSize(hist[0])/2, []byte("damage"))
			df141Overwrite(t, filepath.Join(dir, "journal", journalSealDesc), 30, []byte("damage"))
		},
	} {
		dir := df201Copy(t, root)
		hurt(dir)
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := df156State(t, s)
		vr, err := s.Verify(true)
		mustOK(t, errors.Join(err, s.Close()))
		if !vr.OK() {
			t.Fatalf("%s: %+v", name, vr.Issues)
		}
		df156Same(t, name, state, got)
	}
	// The whole log gone: the generation's frames, then the publication units of the open segment.
	dir := df201Copy(t, root)
	mustOK(t, os.Remove(filepath.Join(dir, raw)))
	df156Same(t, "the log gone", state, df201State(t, dir))
	// The log's last frames lost with nothing to tell (a host crash before their fsync), and damage in front of the units that have them.
	dir = df201Copy(t, root)
	log := df141Read(t, filepath.Join(dir, raw))
	starts := df201Frames(t, log)
	mustOK(t, os.Truncate(filepath.Join(dir, raw), starts[len(starts)-10]))
	mustOK(t, os.Remove(filepath.Join(dir, "journal", journalWatermarkName)))
	df141Overwrite(t, filepath.Join(dir, seg), send/3, []byte("damaged records"))
	df156Same(t, "units behind the damage", state, df201State(t, dir))
	// And without the units, only the watermark knows that commits are missing.
	dir = df201Copy(t, root)
	mustOK(t, os.Remove(filepath.Join(dir, raw)))
	mustOK(t, os.Truncate(filepath.Join(dir, seg), send))
	if s, err := OpenStore(dir); err == nil {
		s.Close()
		t.Fatal("a store without its last commits opened")
	}
	mustOK(t, os.Remove(filepath.Join(dir, "journal", journalWatermarkName)))
	mustOK(t, os.RemoveAll(filepath.Join(dir, raw)))
	rep, err := mendStore(dir, nil, mendOptions{apply: true})
	if err != nil || len(rep.Unrepaired) != 1 || protExists(filepath.Join(dir, raw)) {
		t.Fatalf("no log and no watermark: %v %+v", err, rep)
	}
	// A segment damaged on both sides of the generation's end: the older part comes back, the rest is named.
	dir = df201Copy(t, root)
	df141Overwrite(t, filepath.Join(dir, seg), send/3, []byte("damage"))
	df141Overwrite(t, filepath.Join(dir, seg), send+300, []byte("damage"))
	if rep, err = mendStore(dir, nil, mendOptions{apply: true}); err != nil || len(rep.Mended) != 1 || len(rep.Unrepaired) != 1 {
		t.Fatalf("a segment damaged twice: %v %+v", err, rep)
	}
	// Later frames are not the generation's.
	dir = df201Copy(t, root)
	mustOK(t, os.RemoveAll(filepath.Join(dir, segDirName)))
	df141Overwrite(t, filepath.Join(dir, raw), jend+200, []byte("damage"))
	before := df201Files(t, dir)
	if s, err := OpenStore(dir); err == nil {
		s.Close()
		t.Fatal("damage after the generation was accepted")
	}
	if rep, err = mendStore(dir, nil, mendOptions{apply: true}); err != nil || len(rep.Unrepaired) == 0 || !bytes.Equal(df141Read(t, filepath.Join(dir, raw)), before[raw]) {
		t.Fatalf("damage after the generation: %v %+v", err, rep)
	}
}

// TestDF201NothingUndone: what changed legitimately since the generation stays, whatever the generation says, and a mend of a sound store writes
// nothing, though the journal was sealed and folded, records moved and features were added.
func TestDF201NothingUndone(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ := df156Rich(t, root)
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, root)
	df201Later(t, root, vol)
	_, err := sealJournalStore(root, true, 1)
	mustOK(t, err)
	s := b4OpenMaint(t, root)
	mustOK(t, s.ensureFeature(packCodeFeature))
	for range 2 {
		_, err = s.maintainOnline(context.Background(), MaintOptions{MaxLivePercent: 90, Repack: true, Compress: true, MaxDeletes: 1 << 20})
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	check := func(dir string) {
		t.Helper()
		before := df201Files(t, dir)
		rep, err := mendStore(dir, nil, mendOptions{apply: true, payload: true})
		mustOK(t, err)
		if len(rep.Damaged)+len(rep.Mended)+len(rep.Unrepaired) > 0 {
			t.Fatalf("a sound store: %+v", rep)
		}
		after := df201Files(t, dir)
		for rel, b := range before {
			if !bytes.Equal(b, after[rel]) {
				t.Fatalf("%s was changed", rel)
			}
		}
	}
	check(root)

	// A generation of before the seal: the maintenance above published another one, so make it with an old copy.
	old := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ = df156Rich(t, old)
	mustOK(t, protectInit(old, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, old)
	gen := filepath.Join(t.TempDir(), "gen")
	mustOK(t, os.CopyFS(gen, os.DirFS(filepath.Join(old, protLocalDir))))
	df201Later(t, old, vol)
	s = b4OpenMaint(t, old)
	for i := range 150 {
		_, err = s.PutObject("b", fmt.Sprint("more frames than a block holds ", i), df156Noise(uint64(i), 200), "text/x", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	_, err = sealJournalStore(old, true, 1)
	mustOK(t, err)
	state := df201State(t, old)
	mustOK(t, os.RemoveAll(filepath.Join(old, protLocalDir, protMetaDir)))
	mustOK(t, os.CopyFS(filepath.Join(old, protLocalDir, protMetaDir), os.DirFS(filepath.Join(gen, protMetaDir))))
	check(old)
	df156Same(t, "after a mend by an old generation", state, df201State(t, old))
	// History sealed after the generation, damaged: its frames are in the generation raw, and what came after is behind them.
	s = b4OpenMaint(t, old)
	_, err = s.PutObject("b", "after the seal", df156Noise(990, 5000), "text/x", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	state = df201State(t, old)
	hist, _ := filepath.Glob(filepath.Join(old, "journal", journalHistoryDir, "*"))
	for what, path := range map[string]string{"segment": hist[0], "descriptor": filepath.Join(old, "journal", journalSealDesc)} {
		for _, gone := range []bool{false, true} {
			dir := df201Copy(t, old)
			rel, _ := filepath.Rel(old, path)
			if gone {
				mustOK(t, os.Remove(filepath.Join(dir, rel)))
			} else {
				df141Overwrite(t, filepath.Join(dir, rel), 40, []byte("damage"))
			}
			before := df201Files(t, dir)
			rep, err := mendStore(dir, nil, mendOptions{apply: true})
			mustOK(t, err)
			// The generation ends before the seal's end: frames between are in no copy.
			if len(rep.Unrepaired) != 1 || !bytes.Equal(df201Files(t, dir)["journal/visibility.log"], before["journal/visibility.log"]) {
				t.Fatalf("%s (gone %v), sealed beyond the generation: %+v", what, gone, rep)
			}
		}
	}
	// With a generation that has every sealed frame.
	third := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ = df156Rich(t, third)
	mustOK(t, protectInit(third, protInitOptions{M: 2, SegmentCopies: true}))
	df201Later(t, third, vol)
	df156Sync(t, third)
	mustOK(t, os.RemoveAll(gen))
	mustOK(t, os.CopyFS(gen, os.DirFS(filepath.Join(third, protLocalDir, protMetaDir))))
	_, err = sealJournalStore(third, true, 1)
	mustOK(t, err)
	s = b4OpenMaint(t, third)
	for i := range 10 {
		_, err = s.PutObject("b", fmt.Sprint("after the seal ", i), df156Noise(990, 5000), "text/x", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	state = df201State(t, third)
	mustOK(t, os.RemoveAll(filepath.Join(third, protLocalDir, protMetaDir)))
	mustOK(t, os.CopyFS(filepath.Join(third, protLocalDir, protMetaDir), os.DirFS(gen)))
	hist, _ = filepath.Glob(filepath.Join(third, "journal", journalHistoryDir, "*"))
	for what, path := range map[string]string{"segment": hist[0], "descriptor": filepath.Join(third, "journal", journalSealDesc)} {
		for _, gone := range []bool{false, true} {
			dir := df201Copy(t, third)
			rel, _ := filepath.Rel(third, path)
			if gone {
				mustOK(t, os.Remove(filepath.Join(dir, rel)))
			} else {
				df141Overwrite(t, filepath.Join(dir, rel), 40, []byte("damage"))
			}
			df156Same(t, "sealed after the generation, "+what, state, df201State(t, dir)) // the open mends it
			_, err := sealJournalStore(dir, true, 1)
			mustOK(t, err)
			df156Same(t, "and sealed again", state, df201State(t, dir))
		}
	}
}

// TestDF201RootsThatAreGone: deleted or lost cannot be told apart, so roots that are gone are listed and come back only on
// request, and only if all they name is still there.
func TestDF201RootsThatAreGone(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	df156Rich(t, root)
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, root)
	state, want := df201State(t, root), df201Files(t, root)
	mustOK(t, os.RemoveAll(filepath.Join(root, "snapshots")))
	mustOK(t, os.RemoveAll(filepath.Join(root, volumesDir)))
	mustOK(t, os.MkdirAll(filepath.Join(root, "snapshots"), 0o755))
	rep, vr, err := protectRepair(context.Background(), root, nil)
	if err != nil || !vr.OK() || len(rep.Mend.Absent) < 3 || len(rep.Mend.Restored) != 0 {
		t.Fatalf("without a request: %v %+v", err, rep.Mend)
	}
	rep, vr, err = protectRepairWith(context.Background(), root, nil, protRepairOptions{Missing: true})
	if err != nil || !vr.OK() || len(rep.Mend.Restored) != len(rep.Mend.Absent) {
		t.Fatalf("on request: %v %+v", err, rep.Mend)
	}
	got := df201Files(t, root)
	for rel, b := range want {
		if (strings.HasPrefix(rel, "snapshots/") || strings.HasPrefix(rel, volumesDir+"/")) && df201Subject(rel) && (len(got[rel]) == 0 || !bytes.HasPrefix(b, got[rel])) { // of a log, the space after its last record is not kept
			t.Fatalf("%s is not what it was", rel)
		}
	}
	df156Same(t, "put back", state, df201State(t, root))

	// Content outside packs gone too, and a snapshot damaged for good besides: what can come back does, and stays.
	segs, _ := filepath.Glob(filepath.Join(root, segDirName, "*"))
	if len(segs) > 0 {
		dir := df201Copy(t, root)
		mustOK(t, os.Remove(filepath.Join(dir, segDirName, filepath.Base(segs[0]))))
		mustOK(t, os.WriteFile(filepath.Join(dir, "snapshots", newUUIDv7()+".snap"), []byte("no snapshot"), 0o644))
		rep, vr, err = protectRepairWith(context.Background(), dir, nil, protRepairOptions{})
		if err != nil || vr.OK() || len(vr.Issues) != 1 || len(rep.Mend.Restored) != 1 {
			t.Fatalf("content gone beside another damage: %v %+v %+v", err, rep.Mend, vr.Issues)
		}
	}

	// Its content collected since, with an older generation still there: the snapshot would be a root without its closure.
	keep := filepath.Join(t.TempDir(), "gen")
	mustOK(t, os.CopyFS(keep, os.DirFS(filepath.Join(root, protLocalDir, protMetaDir))))
	s := b4OpenMaint(t, root)
	snaps, err := s.listSnapshots()
	mustOK(t, err)
	mustOK(t, os.Remove(s.snapshotPath(snaps[0].SnapshotID)))
	for _, k := range []string{"big", "s/20"} {
		mustOK(t, s.DeleteObject("b", k))
	}
	mustOK(t, s.Close())
	none := 0
	_, err = pruneHistoryStore(root, historyPruneOptions{Bucket: "b", KeepLast: &none}, true)
	mustOK(t, err)
	_, err = gcCollect(root, true)
	mustOK(t, err)
	_, err = repackStore(root, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
	mustOK(t, err)
	state = df201State(t, root)
	mustOK(t, os.RemoveAll(filepath.Join(root, protLocalDir, protMetaDir)))
	mustOK(t, os.CopyFS(filepath.Join(root, protLocalDir, protMetaDir), os.DirFS(keep)))
	rep, vr, err = protectRepairWith(context.Background(), root, nil, protRepairOptions{Missing: true})
	if err != nil || !vr.OK() || len(rep.Mend.Restored) != 0 || len(rep.Mend.Unrepaired) != 1 {
		t.Fatalf("a snapshot whose content is collected: %v %+v", err, rep.Mend)
	}
	df156Same(t, "as before the request", state, df201State(t, root))
}

// TestDF201AnotherPast: a file may have the name of one that the generation knows and other content: a segment numbered from 1 again by an
// older build, a journal that went on after a salvage. Its sound records stay, damaged or not.
func TestDF201AnotherPast(t *testing.T) {
	g1CDCSpecific(t, "small-object segments")
	old := func() (dir, seg string) {
		dir, _ = df201Small(t)
		segs, _ := filepath.Glob(filepath.Join(dir, segDirName, "*"))
		seg = segDirName + "/0000000000000001" + filepath.Ext(segs[0])
		mustOK(t, os.Rename(segs[0], filepath.Join(dir, seg)))
		s, err := OpenStore(dir)
		mustOK(t, err)
		_, err = s.protectSync(context.Background(), 0, nil, nil)
		mustOK(t, errors.Join(err, s.Close()))
		return dir, seg
	}
	dir, seg := old()
	path := filepath.Join(dir, seg)
	other, oseg := old()
	_ = other
	x := df141Read(t, filepath.Join(other, oseg))
	// The file itself, damaged at its start, is known by the units in its other pieces.
	own := df141Read(t, path)
	for _, n := range []int{1, 600, 100_000, len(own) - 200_000} {
		df141Overwrite(t, path, 0, make([]byte, n))
		if rep, err := mendStore(dir, nil, mendOptions{apply: true}); err != nil || len(rep.Mended) != 1 || !bytes.Equal(df141Read(t, path), own) {
			t.Fatalf("%d bytes at the start of a numbered segment: %v %+v", n, err, rep)
		}
	}
	if bytes.Equal(x, df141Read(t, path)) {
		t.Fatal("fixture: equal segments")
	}
	for name, b := range map[string][]byte{
		"shorter, sound":    x[:df201Records(t, x, 5)],
		"longer, sound":     x,
		"damaged later":     slices.Concat(x[:df201Records(t, x, 40)+60], []byte("damage"), x[df201Records(t, x, 40)+66:]),
		"damaged at once":   slices.Concat(make([]byte, 600), x[600:]),
		"nothing but noise": df156Noise(3, len(x)),
	} {
		mustOK(t, os.WriteFile(path, b, 0o644))
		rep, err := mendStore(dir, nil, mendOptions{apply: true})
		if err != nil || len(rep.Mended) > 0 || !bytes.Equal(df141Read(t, path), b) {
			t.Fatalf("%s: %v %+v", name, err, rep)
		}
		if sound := strings.Contains(name, ", sound"); sound != (len(rep.Unrepaired) == 0) {
			t.Fatalf("%s: %+v", name, rep)
		}
	}

	// A journal cut by a salvage inside what the generation has, and gone on with frames of the same lengths.
	dir, _ = df201Small(t)
	const raw = "journal/visibility.log"
	insp, err := inspectJournal(dir)
	mustOK(t, err)
	log := df141Read(t, filepath.Join(dir, raw))
	starts := df201Frames(t, log)
	cut := starts[len(starts)/2]
	b := slices.Clone(log)
	for i := len(starts) / 2; i < len(starts); i++ { // every later frame another one: its payload changed, its checksum right
		end := int64(len(log))
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		fr := b[starts[i]:end]
		fr[len(fr)-6] ^= 0x20
		binary.BigEndian.PutUint32(fr[len(fr)-4:], crc32.Checksum(fr[:len(fr)-4], castagnoliTable))
	}
	at := starts[len(starts)*3/4]
	b[at+30] ^= 1 // damaged after some of the new frames
	mustOK(t, os.WriteFile(filepath.Join(dir, raw), b, 0o644))
	rep, err := mendStore(dir, nil, mendOptions{apply: true, only: func(rel string) bool { return rel == raw }})
	if err != nil || len(rep.Mended) > 0 || len(rep.Unrepaired) != 1 || !bytes.Equal(df141Read(t, filepath.Join(dir, raw)), b) {
		t.Fatalf("a journal of another past, cut at %d of %d: %v %+v", cut, insp.Bytes, err, rep)
	}
}

// df201Records is the end of the first n records of a segment.
func df201Records(t *testing.T, b []byte, n int) int64 {
	t.Helper()
	sc := segScan{size: int64(len(b))}
	mustOK(t, scanSegmentRecords(bytes.NewReader(b), bytes.Equal(b[:packHeaderSize], canonicalPackHeaderV2[:]), &sc))
	if len(sc.entries) <= n {
		t.Fatalf("%d records", len(sc.entries))
	}
	e := sc.entries[n-1]
	return int64(e.off) + int64(e.stored)
}

// df201Frames lists where the frames of a raw log start.
func df201Frames(t *testing.T, b []byte) (at []int64) {
	t.Helper()
	for off := int64(0); off < int64(len(b)); {
		at = append(at, off)
		off += journalHeaderSize + int64(binary.BigEndian.Uint32(b[off+16:])) + 4
	}
	return at
}

// TestDF201Refusals: a generation of another store, a configuration for packs alone, and damage to file and copy alike.
func TestDF201Refusals(t *testing.T) {
	a, _ := df201Small(t)
	b, _ := df201Small(t)
	mustOK(t, os.RemoveAll(filepath.Join(a, protLocalDir, protMetaDir)))
	mustOK(t, os.CopyFS(filepath.Join(a, protLocalDir, protMetaDir), os.DirFS(filepath.Join(b, protLocalDir, protMetaDir))))
	df141Overwrite(t, filepath.Join(a, "journal", "visibility.log"), 500, []byte("damage"))
	before := df201Files(t, a)
	if _, err := mendStore(a, nil, mendOptions{apply: true}); err == nil || !strings.Contains(err.Error(), "is of store") {
		t.Fatalf("another store's generation: %v", err)
	}
	if !bytes.Equal(before["journal/visibility.log"], df141Read(t, filepath.Join(a, "journal", "visibility.log"))) {
		t.Fatal("written from another store's generation")
	}

	// The same piece damaged in the file and in the copy.
	sets, _ := filepath.Glob(filepath.Join(b, protLocalDir, protMetaDir, "*"+protFileExt))
	for _, p := range sets {
		x := df141Read(t, p)
		for off := 4096; off < len(x)-4096; off += 1000 {
			x[off] ^= 0x55
		}
		mustOK(t, os.WriteFile(p, x, 0o644))
	}
	df141Overwrite(t, filepath.Join(b, "journal", "visibility.log"), 500, []byte("damage"))
	log := df141Read(t, filepath.Join(b, "journal", "visibility.log"))
	if rep, err := mendStore(b, nil, mendOptions{apply: true}); err == nil && len(rep.Unrepaired) == 0 {
		t.Fatalf("from a damaged copy: %+v", rep)
	}
	if !bytes.Equal(log, df141Read(t, filepath.Join(b, "journal", "visibility.log"))) {
		t.Fatal("written from a damaged copy")
	}

	// A generation that has something else under the name: its bytes prove themselves as pieces, not as this file.
	d := filepath.Join(t.TempDir(), "S")
	df156Rich(t, d)
	s := b4OpenMaint(t, d)
	df140Snap(t, s, "b")
	mustOK(t, s.Close())
	mustOK(t, protectInit(d, protInitOptions{M: 2, SegmentCopies: true}))
	df156Sync(t, d)
	places, err := openMendPlaces(d, nil)
	mustOK(t, err)
	defer places.close()
	src, err := openMendSource(places)
	mustOK(t, err)
	defer src.r.close()
	var snaps []*protMetaEnt
	for i := range src.ents {
		if strings.HasPrefix(src.ents[i].path, "snapshots/") && src.ents[i].kind == protEntFile {
			snaps = append(snaps, &src.ents[i])
		}
	}
	wrong := *snaps[0]
	wrong.path = snaps[1].path
	df141Overwrite(t, filepath.Join(d, wrong.path), 9, []byte("damage"))
	hurt := df141Read(t, filepath.Join(d, wrong.path))
	m := &mender{root: d, src: src, opt: mendOptions{apply: true}, rep: &mendReport{}, buf: make([]byte, protMetaPiece)}
	mustOK(t, m.file(&wrong))
	if len(m.rep.Unrepaired) != 1 || !bytes.Equal(df141Read(t, filepath.Join(d, wrong.path)), hurt) {
		t.Fatalf("another file's content was written: %+v", m.rep)
	}

	// Version 1 keeps packs only, as it did.
	c, _ := df201Small(t)
	cfg, err := readProtectConfig(c)
	mustOK(t, err)
	cfg.FormatVersion, cfg.Set = 1, ""
	data, _ := json.Marshal(cfg)
	mustOK(t, os.WriteFile(filepath.Join(c, protConfigName), data, 0o644))
	if rep := df156Sync(t, c); rep.Meta != nil {
		t.Fatalf("version 1 published a generation: %+v", rep.Meta)
	}
	if _, err := mendStore(c, nil, mendOptions{}); !errors.Is(err, errMendNoSource) {
		t.Fatalf("version 1: %v", err)
	}
}

// TestDF201Domains: a generation in domains mends the store in place too, keeping commits that a rebuilt store would lack, also when
// PROTECT.json is gone and the operator names the domains.
func TestDF201Domains(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	vol, _, _, _ := df156Rich(t, root)
	doms := df156Init(t, root, 4, 2, 2)
	df156Sync(t, root)
	df201Later(t, root, vol)
	state := df201State(t, root)
	df141Overwrite(t, filepath.Join(root, "journal", "visibility.log"), 700, make([]byte, 900))
	mustOK(t, os.Rename(doms[1], doms[1]+".away"))
	rep, vr, err := protectRepair(context.Background(), root, nil)
	if err != nil || !vr.OK() || len(rep.Mend.Mended) != 1 {
		t.Fatalf("with a domain away: %v %+v", err, rep.Mend)
	}
	df156Same(t, "in place", state, df201State(t, root))
	mustOK(t, os.Rename(doms[1]+".away", doms[1]))
	mustOK(t, os.Remove(filepath.Join(root, protConfigName)))
	df141Overwrite(t, filepath.Join(root, "journal", "visibility.log"), 700, make([]byte, 900))
	mrep, err := mendStore(root, doms, mendOptions{apply: true})
	if err != nil || len(mrep.Mended) != 1 || protExists(filepath.Join(root, protConfigName)) {
		t.Fatalf("named domains: %v %+v", err, mrep)
	}
	df156Same(t, "from named domains", state, df201State(t, root))
}

// TestDF201CrashWhileMending: cut after any written piece, the store is mended by the next run.
func TestDF201CrashWhileMending(t *testing.T) {
	root, _ := df201Small(t)
	want := df201Files(t, root)
	for cut := range 4 {
		dir := df201Copy(t, root)
		for rel, b := range want {
			if df201Subject(rel) && (strings.HasPrefix(rel, "journal/v") || strings.HasPrefix(rel, segDirName)) {
				for off := int64(100); off < int64(len(b))/2; off += 70_000 {
					df141Overwrite(t, filepath.Join(dir, rel), off, make([]byte, 50))
				}
			}
		}
		n := 0
		old := testHook
		testHook = func(p string) {
			if p == hookMendWritten || p == hookMendBeforeWrite {
				if n++; n > cut {
					panic(errors.New("cut"))
				}
			}
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("not cut")
				}
			}()
			mendStore(dir, nil, mendOptions{apply: true})
		}()
		testHook = old
		rep, err := mendStore(dir, nil, mendOptions{apply: true})
		mustOK(t, err)
		if len(rep.Unrepaired) > 0 {
			t.Fatalf("cut %d: %+v", cut, rep)
		}
		for rel, b := range df201Files(t, dir) {
			if df201Subject(rel) && !bytes.Equal(b, want[rel]) {
				t.Fatalf("cut %d: %s", cut, rel)
			}
		}
	}
}

// TestDF201Serving: a server mends its journal, a segment, a snapshot and its keys while clients write, and says so. Damage a
// maintenance mark meets is mended by the next step, so that passes go on.
func TestDF201Serving(t *testing.T) {
	root, _ := df201Small(t)
	s := b4OpenMaint(t, root)
	df140Snap(t, s, "b")
	mustOK(t, s.Close())
	df156Sync(t, root)
	want := df201Files(t, root)
	s, h := df157Serve(t, root)
	defer s.Close()
	h.drain(t)
	if st := h.status(); st.Metadata == nil || st.Metadata.Checked == nil || !st.Clean || st.Metadata.Files < 5 {
		t.Fatalf("%+v", st.Metadata)
	}
	hurt := func() (names []string) {
		for rel, b := range want {
			top, _, _ := strings.Cut(rel, "/")
			if df201Subject(rel) && (top == segDirName || top == "snapshots" || rel == "journal/visibility.log" || rel == "journal/"+txnKeyName) {
				df141Overwrite(t, filepath.Join(root, rel), int64(len(b)/3), []byte{^b[len(b)/3]})
				names = append(names, rel)
			}
		}
		return names
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := range 3 {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				if _, err := s.PutObject("b", fmt.Sprintf("w%d/%d", w, i%50), df156Noise(uint64(w*1000+i), 3000), "text/x", nil); err != nil {
					t.Errorf("put: %v", err)
					return
				}
			}
		})
	}
	for range 5 {
		names := hurt()
		if len(names) < 4 && len(names) < 3 {
			t.Fatalf("fixture: %v", names)
		}
		mustOK(t, h.request(nil))
		st := h.drain(t)
		if !st.Clean || len(st.Metadata.Unrepaired) > 0 || st.Metadata.Problem != "" {
			t.Fatalf("%+v", st.Metadata)
		}
		for _, rel := range names {
			if b := df141Read(t, filepath.Join(root, rel)); !bytes.Equal(b[:min(len(b), len(want[rel]))], want[rel]) {
				t.Fatalf("%s was not mended", rel)
			}
		}
	}
	close(stop)
	wg.Wait()
	if st := h.status(); st.Metadata.Mended < 15 {
		t.Fatalf("%+v", st.Metadata)
	}
	// Found by a mark.
	hurt()
	if _, err := s.maintainOnline(context.Background(), MaintOptions{}); err == nil {
		t.Fatal("a pass over a damaged journal")
	}
	h.mu.Lock()
	h.mendLast = time.Now().Add(-2 * time.Minute)
	h.mu.Unlock()
	if _, err := s.maintainOnline(context.Background(), MaintOptions{}); err == nil {
		t.Fatal("a pass over a damaged journal")
	}
	h.drain(t)
	rep, err := s.maintainOnline(context.Background(), MaintOptions{})
	if err != nil || rep.Protect == nil || !rep.Protect.Meta.Published {
		t.Fatalf("the pass after: %v %+v %+v %+v", err, rep.Protect, rep.Issues, h.status().Metadata)
	}
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("%v %+v", err, vr.Issues)
	}
}

// TestDF201CaptureKeepsDamageOut: a file that no longer proves itself never replaces what the last generation has of it, and is mended by the pass
// that met it. The copy of FORMAT.json knows every feature before FORMAT.json does.
func TestDF201CaptureKeepsDamageOut(t *testing.T) {
	root, _ := df201Small(t)
	s := b4OpenMaint(t, root)
	df140Snap(t, s, "b")
	mustOK(t, s.Close())
	df156Sync(t, root)
	want := df201Files(t, root)
	for rel, b := range want {
		if strings.HasPrefix(rel, "snapshots/") || rel == "journal/"+txnKeyName {
			df141Overwrite(t, filepath.Join(root, rel), int64(len(b)/2), []byte{^b[len(b)/2]})
		}
	}
	s, err := OpenStore(root)
	mustOK(t, err)
	seq := df201Seq(t, root)
	rep, err := s.protectSync(context.Background(), 0, func() (*liveSet, error) { return &liveSet{}, nil }, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	if rep.Mended == nil || len(rep.Mended.Mended) < 1 || len(rep.Bad) != 0 || df201Seq(t, root) < seq {
		t.Fatalf("%+v %+v", rep, rep.Mended)
	}
	for rel, b := range df201Files(t, root) {
		if (strings.HasPrefix(rel, "snapshots/") || rel == "journal/"+txnKeyName) && !bytes.Equal(b, want[rel]) {
			t.Fatalf("%s stayed damaged", rel)
		}
	}

	twin := func() (f storeFormat) {
		mustOK(t, json.Unmarshal(readFormatTwin(root), &f))
		return f
	}
	s, err = OpenStore(root)
	mustOK(t, err)
	ordered := false
	withTestHook(t, func(p string) {
		if p != hookFormatTwin {
			return
		}
		ordered = true
		if !slices.Contains(twin().Features, packTableFeature) {
			t.Error("FORMAT.json before its copy")
		}
	})
	mustOK(t, s.ensureFeature(packTableFeature))
	testHook = nil
	if !ordered {
		t.Fatal("no copy was written")
	}
	mustOK(t, s.Close())
	mustOK(t, os.WriteFile(filepath.Join(root, "FORMAT.json"), []byte("{"), 0o644))
	if s, err = OpenStore(root); err != nil || !slices.Contains(s.formatSnapshot().Features, packTableFeature) {
		t.Fatalf("a damaged FORMAT.json: %v", err)
	}
	if f, err := readStoreFormat(root); err != nil || !formatAgrees(df141Read(t, filepath.Join(root, "FORMAT.json")), readFormatTwin(root)) || f.StoreID == "" {
		t.Fatalf("the open left FORMAT.json damaged: %v", err)
	}
	mustOK(t, s.Close())
}

func df201Seq(t *testing.T, root string) uint64 {
	t.Helper()
	st, err := protectStatus(root)
	mustOK(t, err)
	if st.Metadata == nil {
		t.Fatal("no metadata status")
	}
	return st.Metadata.Seq
}

// FuzzDF201Judge: no bytes under any covered name make the judgement of a file fail other than by saying so, and keeping sound
// records never calls a changed file kept.
func FuzzDF201Judge(f *testing.F) {
	names := []string{"snapshots/01a2b070-13ad-73e1-96f3-17b0dddbf6c8.snap", "volumes/01a2b070-13ad-73e1-96f3-17b0dddbf6c8/0000000000000001.zvr",
		"volumes/01a2b070-13ad-73e1-96f3-17b0dddbf6c8/0000000000000001.zvl", "filetrees/01a2b070-13ad-73e1-96f3-17b0dddbf6c8/0000000000000001.zvr",
		"representations/roots/x.root", "bodies/ab/" + strings.Repeat("ab", 32) + ".body", "bodies/groups/0000000000000001.zrg", "segments/0000000000000001.sg2",
		"segments/0000000000000001.seg", "journal/history/run-1.zjr", "journal/history.zjm", "PROTECT.json", "TIER_POLICY.json", "manifests/x.json", "chunks/ab/cd/" + strings.Repeat("ab", 32)}
	f.Add(uint8(6), append(agHeader(1), agFrame(agTombFrame, make([]byte, 40))...), uint16(30))
	f.Add(uint8(7), append(slices.Clone(canonicalPackHeaderV2[:]), make([]byte, 60)...), uint16(40))
	f.Add(uint8(2), make([]byte, 5000), uint16(9))
	f.Add(uint8(9), make([]byte, 40), uint16(1))
	f.Fuzz(func(t *testing.T, which uint8, b []byte, at uint16) {
		rel := names[int(which)%len(names)]
		for _, need := range []int64{0, int64(len(b)) / 2, int64(len(b))} {
			mendJudge(rel, bytes.NewReader(b), int64(len(b)), need)
		}
		if !mendGrows(rel) || len(b) == 0 {
			return
		}
		p := filepath.Join(t.TempDir(), "f")
		mustOK(t, os.WriteFile(p, b, 0o600))
		file, err := os.Open(p)
		mustOK(t, err)
		defer file.Close()
		m := &mender{}
		if _, err := m.keeps(rel, file, int64(len(b)), &mendView{f: file, size: int64(len(b))}); err != nil {
			t.Fatalf("against itself: %v", err)
		}
		if mendJudge(rel, bytes.NewReader(b), int64(len(b)), int64(len(b))) != nil {
			return
		}
		// A sound file with a zeroed range in place of other bytes is not kept.
		lo := int64(at) % int64(len(b))
		v := &mendView{f: file, size: int64(len(b)), patch: []mendPatch{{off: lo, n: int64(len(b)) - lo}}}
		if ok, err := m.keeps(rel, file, int64(len(b)), v); err == nil && ok && !allZero(b[lo:]) && !strings.HasSuffix(rel, agSuffix) {
			t.Fatalf("%s: %d sound bytes were zeroed from %d on and called kept", rel, len(b), lo)
		}
	})
}
