package main

import (
	"bytes"
	"context"
	"crypto/sha256"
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

// Tests of DF200: old generations of volumes and file trees are history to the tier policy, and reads of whole roots plan
// ahead what offloaded packs hold.

// df200Tiers is what every digest's tier should be by the closures that a transfer of each generation would send, which
// neither the walk nor the graph computes: the newest generation of an ID at current(id), the others at history(id).
func df200Tiers(t *testing.T, s *Store, current, history func(id string) tier) map[[32]byte]tier {
	t.Helper()
	out := map[[32]byte]tier{}
	for kind, k := range map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind} {
		ids, err := s.rootIDs(k)
		mustOK(t, err)
		for _, id := range ids {
			gens, err := s.rootGenerations(k, id)
			mustOK(t, err)
			for i, g := range gens {
				tierOf := history
				if i == len(gens)-1 {
					tierOf = current
				}
				want := tierOf(id)
				need, err := s.poolNeeds(&PoolPart{Kind: kind, ID: id, Generation: g}, nil)
				mustOK(t, err)
				for _, c := range need {
					w := want
					if b, err := s.casRead(c.sha); err != nil {
						t.Fatal(err)
					} else if len(b) > 4 && slices.Contains([]string{"ZVN2", "ZVR2", "ZFN1"}, string(b[:4])) {
						w = tierHot // a map node; no rule here names the current roots of all volumes
					}
					if have, ok := out[c.sha]; !ok || w < have {
						out[c.sha] = w
					}
				}
			}
		}
	}
	return out
}

// TestDF200GenerationTiers: over commits, forks, deletions and open writers of volumes and trees under rules for single
// roots, the tiers of delta marks and of full scans are those of the closures.
func TestDF200GenerationTiers(t *testing.T) {
	g1CDCSpecific(t, "tiers")
	df140Small(t, 40, 96<<10, 40)
	df150Small(t, 2500, 64<<10, 4<<10)
	s, dir := df48Store(t)
	defer s.Close()
	rng := rand.New(rand.NewPCG(200, 1))
	const size = 2 << 20
	var vols []*VolumeWriter
	var trees []*FileTree
	r, err := s.VolumeCreate(size, VolumeGeometry{4096, 16})
	mustOK(t, err)
	openVol := func(id string) {
		w, err := s.VolumeOpenWriter(id, 0)
		mustOK(t, err)
		t.Cleanup(func() { w.Close() })
		vols = append(vols, w)
	}
	openVol(r.Volume)
	trees = append(trees, df150New(t, s))
	near, far := r.Volume, trees[0].id
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{
		{Scope: "current", Bucket: volTierBucket, Prefix: far, Tier: "warm"},
		{Scope: "history", Bucket: volTierBucket, Prefix: far, Tier: "cold"},
		{Scope: "history", Bucket: volTierBucket, Tier: "cold"},
		{Scope: "history", Bucket: volTierBucket, Prefix: near, Tier: "warm"}}}))
	current := func(id string) tier { return map[bool]tier{true: tierWarm, false: tierHot}[id == far] }
	history := func(id string) tier { return map[bool]tier{true: tierWarm, false: tierCold}[id == near] }
	seen, lone := map[tier]int{}, 0 // lone: bases that only patches of old maps name
	mark := func(name string, reuse bool, want string) {
		t.Helper()
		s.maintMu.Lock()
		defer s.maintMu.Unlock()
		ep, err := s.maintBegin()
		mustOK(t, err)
		defer s.maintEnd(ep)
		opt := defaultMaintOptions()
		opt.reuse = reuse
		var rep MaintReport
		tg, _ := s.maintPlacementTargets(&PlacementReport{})
		jEnd, _ := s.journalEnd()
		rr, err := s.markLive(ep, &maintMark{ep: ep, jEnd: jEnd}, opt, tg, &rep)
		if err != nil || !rr.OK() || !strings.HasPrefix(rep.GraphMark, want) {
			t.Fatalf("%s: mark %q, want %q: %v %+v", name, rep.GraphMark, want, err, rr.Issues)
		}
		tiers := df200Tiers(t, s, current, history)
		for sum, want := range tiers {
			if got, live := tg.of(sum); !live || got.t > want {
				t.Fatalf("%s: chunk %x at %v (live %v), want %v", name, sum[:4], got.t, live, want)
			} else if got.t < want { // only an open writer's uncommitted map may ask for more
				up := false
				for _, r := range s.graph.vroots {
					up = up || strings.HasSuffix(r.key, "/uncommitted")
				}
				if !up {
					t.Fatalf("%s: chunk %x at %v, want %v", name, sum[:4], got.t, want)
				}
			}
			seen[want]++
		}
		for sum, w := range df117Observed(t, s) {
			if got, live := tg.of(sum); !live || got.t != w.t {
				t.Fatalf("%s: chunk %x at %v (live %v), the scan has %v", name, sum[:4], got.t, live, w.t)
			}
		}
	}
	bases := func() {
		lone = 0
		for sum, v := range s.graph.vnodes {
			if b, err := s.casRead(sum); err == nil && v.geo != (volGeo{}) && v.hw.at() != tierHot {
				if ref, ok := volPatchBase(b); ok && s.graph.vnodes[ref.sum].refs == 0 {
					lone++
				}
			}
		}
	}
	mark("first", true, "rebuild")
	model := map[*VolumeWriter]*df140Model{vols[0]: {make([]byte, size), make([]byte, size/4096), 4096}}
	for i := range 70 {
		if i%2 == 0 {
			w := vols[rng.IntN(len(vols))]
			for range 1 + rng.IntN(5) {
				df140Step(t, w, model[w], rng, size)
			}
			if i%10 == 6 && len(w.capRefs) == 0 { // left uncommitted, partly stored
				df140Step(t, w, model[w], rng, size)
			} else {
				_, err := w.Commit()
				mustOK(t, err)
			}
			switch rng.IntN(5) {
			case 0:
				gens, err := s.VolumeGenerations(w.vol)
				mustOK(t, err)
				if len(gens) > 1 {
					mustOK(t, s.VolumeDeleteGeneration(w.vol, gens[rng.IntN(len(gens)-1)]))
				}
			case 1:
				if len(vols) < 4 {
					_, err := w.Commit()
					mustOK(t, err)
					gens, err := s.VolumeGenerations(w.vol)
					mustOK(t, err)
					f, err := s.VolumeFork(w.vol, gens[len(gens)-1])
					mustOK(t, err)
					openVol(f.Volume)
					m := model[w].clone()
					model[vols[len(vols)-1]] = &m
				}
			}
		} else {
			w := trees[rng.IntN(len(trees))]
			for range 1 + rng.IntN(6) {
				name := fmt.Sprintf("/d%d/f%02d", rng.IntN(3), rng.IntN(30))
				mustOK(t, w.MkdirAll(filepath.Dir(name), 0o755))
				df150Put(t, w, name, df150Bytes(rng, 10+rng.IntN(9000)))
			}
			df150Commit(t, w)
			switch rng.IntN(5) {
			case 0:
				_, err := s.FileTreeRetain(w.id, 1+rng.IntN(3))
				mustOK(t, err)
			case 1:
				if len(trees) < 3 {
					f, err := s.FileTreeFork(w.id, 0)
					mustOK(t, err)
					x, err := s.FileTreeOpen(f.Tree, 0)
					mustOK(t, err)
					t.Cleanup(func() { x.Close() })
					trees = append(trees, x)
				}
			}
		}
		if i%9 == 4 { // from a full scan of what is there now, patched nodes included
			s.maintMu.Lock()
			s.graphDrop()
			s.maintMu.Unlock()
			mark(fmt.Sprint("rebuild ", i), true, "rebuild")
		} else if i%9 == 8 {
			mark(fmt.Sprint("audit ", i), false, "audit")
		} else {
			mark(fmt.Sprint("delta ", i), true, "delta")
		}
	}
	// Patches of an old map whose full nodes no map has any more: the nodes under them are map, not content.
	pv, err := s.VolumeCreate(size, VolumeGeometry{4096, 64})
	mustOK(t, err)
	pw, err := s.VolumeOpenWriter(pv.Volume, 0)
	mustOK(t, err)
	for _, step := range []int{1, 11, 1} { // whole leaves, a few blocks of each, whole leaves
		for b := 0; b < size/4096; b += step {
			_, err := pw.WriteAt(df150Bytes(rng, 4096), int64(b)*4096)
			mustOK(t, err)
		}
		_, err := pw.Commit()
		mustOK(t, err)
	}
	mustOK(t, pw.Close())
	mark("patched", true, "delta")
	for _, g := range []uint64{1, 2} {
		mustOK(t, s.VolumeDeleteGeneration(pv.Volume, g))
	}
	mark("patches alone", true, "delta")
	s.maintMu.Lock()
	s.graphDrop()
	s.maintMu.Unlock()
	mark("patches alone, rebuilt", true, "rebuild")
	mark("patches alone, audited", false, "audit")
	if bases(); lone == 0 {
		t.Fatal("no patch lies over a node that only it names")
	}
	t.Logf("%v, %d bases of patches alone", seen, lone)
	_, err = s.VolumeRetain(pv.Volume, 1)
	mustOK(t, err)
	for _, x := range []tier{tierHot, tierWarm, tierCold} {
		if seen[x] == 0 {
			t.Fatalf("the fixture reached no chunk at %v: %v", x, seen)
		}
	}
	// A stored map of a writer that has not committed: the head under it is still the newest generation, also where the
	// writer has overwritten it.
	w := vols[0]
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Resize(size))
	for b := range 200 {
		_, err := w.WriteAt(df150Bytes(rng, 4096), int64(b*7%512)*4096)
		mustOK(t, err)
	}
	if len(w.capRefs) == 0 {
		t.Fatal("the writer stored no map")
	}
	mark("uncommitted", true, "delta")
	mark("uncommitted, audited", false, "audit")
	// Without a rule for history, old generations are where the newest is.
	rules := func(rs ...tierPolicyRule) { mustOK(t, saveTierPolicy(dir, tierPolicy{rules: rs})) }
	keep := history
	rules(tierPolicyRule{Scope: "current", Bucket: volTierBucket, Prefix: far, Tier: "warm"})
	history = current
	mark("no rule for history", true, "rebuild")
	mark("no rule for history, audited", false, "audit")
	rules(tierPolicyRule{Scope: "current", Bucket: volTierBucket, Prefix: far, Tier: "warm"}, tierPolicyRule{Scope: "history", Tier: "cold"},
		tierPolicyRule{Scope: "history", Bucket: volTierBucket, Prefix: near, Tier: "warm"})
	history = keep
	mark("a rule for all history", true, "rebuild")
	// Without its last writer's changes and with one generation each, nothing is history.
	for _, w := range vols {
		mustOK(t, w.Close())
		_, err := s.VolumeRetain(w.vol, 1)
		mustOK(t, err)
	}
	for _, w := range trees {
		mustOK(t, w.Close())
		_, err := s.FileTreeRetain(w.id, 1)
		mustOK(t, err)
	}
	for _, w := range trees { // retention keeps the common generation of a tree and its fork (DF238); by number it goes
		gens, err := s.FileTreeGenerations(w.id)
		mustOK(t, err)
		for _, g := range gens[:len(gens)-1] {
			mustOK(t, s.FileTreeDeleteGeneration(w.id, g))
		}
	}
	history = func(string) tier { t.Fatal("history is left"); return 0 }
	mark("heads only", true, "delta")
	mark("heads audited", false, "audit")
}

// df200Remote is a store with one volume and one tree of several generations, every pack of which is offloaded, and what
// each generation holds.
type df200Remote struct {
	dir       string
	net       *df164Delay
	vol, tree string
	images    map[uint64][]byte
	dirs      map[uint64]df150State
	hosts     map[uint64]string
}

// df200Net puts a counter of object GETs in front of the remote.
func df200Net(t *testing.T, r *df22Remote) *df164Delay {
	net := &df164Delay{h: NewServer(r.store, Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}, "us-east-1")}
	ts := httptest.NewServer(net)
	t.Cleanup(ts.Close)
	r.url = ts.URL
	return net
}

func df200Fixture(t *testing.T, gens int) *df200Remote {
	t.Helper()
	g1CDCSpecific(t, "remote")
	f := &df200Remote{images: map[uint64][]byte{}, dirs: map[uint64]df150State{}, hosts: map[uint64]string{}}
	r := newDF22Remote(t)
	f.net = df200Net(t, r)
	f.dir = t.TempDir()
	s, err := OpenStore(f.dir)
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(200, 2))
	img := df150Bytes(rng, 6<<20)
	clear(img[1<<20 : 2<<20])
	v, err := s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{4096, 16})
	mustOK(t, err)
	f.vol, f.images[v.Gen] = v.Volume, bytes.Clone(img)
	w, err := s.VolumeOpenWriter(f.vol, 0)
	mustOK(t, err)
	x := df150New(t, s)
	f.tree = x.id
	host := t.TempDir()
	text := bytes.Repeat([]byte("the quick brown fox "), 400)
	for g := range gens {
		for range 60 {
			name := filepath.Join(host, fmt.Sprintf("d%02d", rng.IntN(12)), fmt.Sprintf("f%03d", rng.IntN(150)))
			mustOK(t, os.MkdirAll(filepath.Dir(name), 0o755))
			b := df150Bytes(rng, 1+rng.IntN(30000))
			if rng.IntN(3) == 0 {
				b = append(bytes.Clone(text[:rng.IntN(len(text))]), byte(g), byte(rng.IntN(256)))
			}
			mustOK(t, os.WriteFile(name, b, 0o644))
		}
		big := filepath.Join(host, "big")
		b, _ := os.ReadFile(big)
		b = append(b, df150Bytes(rng, 700_000)...)
		copy(b[len(b)/3:], df150Bytes(rng, 50_000))
		mustOK(t, os.WriteFile(big, b, 0o644))
		os.Link(big, filepath.Join(host, "big again"))
		sp, err := os.Create(filepath.Join(host, "sparse"))
		mustOK(t, err)
		_, err = sp.WriteAt(df150Bytes(rng, 9000), 5<<20)
		mustOK(t, err)
		mustOK(t, sp.Close())
		_, err = x.SyncDir(host, "", FileTreeSyncOptions{})
		mustOK(t, err)
		root := df150Commit(t, x)
		f.dirs[root.Gen] = df150Host(t, host)
		if g > 0 {
			for range 30 {
				off := rng.IntN(len(img)/4096) * 4096
				p := df150Bytes(rng, 4096*(1+rng.IntN(5)))
				p = p[:min(len(p), len(img)-off)]
				copy(img[off:], p)
				_, err := w.WriteAt(p, int64(off))
				mustOK(t, err)
			}
			c, err := w.Commit()
			mustOK(t, err)
			f.images[c.Gen] = bytes.Clone(img)
		}
	}
	mustOK(t, w.Close())
	mustOK(t, x.Close())
	mustOK(t, s.Close())
	_, err = tierMove(f.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df22Init(t, f.dir, r, "df200")
	s, err = OpenStore(f.dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 || rep.KeptMetadata != 0 {
		t.Fatalf("offload: %+v", rep)
	}
	mustOK(t, s.Close())
	closeRemoteStore(f.dir)
	return f
}

func (f *df200Remote) open(t *testing.T) *Store {
	t.Helper()
	closeRemoteStore(f.dir)
	s, err := OpenStore(f.dir)
	mustOK(t, err)
	return s
}

// df200Whole reads generations of the roots in every way that takes all of them, and compares the results.
func (f *df200Remote) whole(t *testing.T, s *Store, gen uint64) {
	t.Helper()
	sum, _, err := s.VolumeDigest(f.vol, gen)
	mustOK(t, err)
	if sum != sha256.Sum256(f.images[gen]) {
		t.Fatalf("volume generation %d: another digest", gen)
	}
	out := filepath.Join(t.TempDir(), "raw")
	_, _, err = s.VolumeExportRaw(f.vol, gen, out)
	mustOK(t, err)
	if b, _ := os.ReadFile(out); !bytes.Equal(b, f.images[gen]) {
		t.Fatalf("volume generation %d: another image", gen)
	}
	r, err := s.FileTreeOpenReader(f.tree, gen)
	mustOK(t, err)
	defer r.Close()
	dir := filepath.Join(t.TempDir(), "x")
	_, err = r.Export("", dir, false)
	mustOK(t, err)
	if d := f.dirs[gen].diff(df150Host(t, dir)); d != "" {
		t.Fatalf("tree generation %d exported: %s", gen, d)
	}
	part := filepath.Join(t.TempDir(), "y")
	_, err = r.Export("d03", part, false)
	mustOK(t, err)
	if n, err := os.ReadDir(part); err != nil || len(n) == 0 {
		t.Fatalf("a directory exported: %d names, %v", len(n), err)
	}
	var tar bytes.Buffer
	_, err = r.Tar("", &tar)
	mustOK(t, err)
	in := filepath.Join(t.TempDir(), "z")
	mustOK(t, os.Mkdir(in, 0o755))
	un := exec.Command("tar", "-xpf", "-", "-C", in)
	un.Stdin = &tar
	if out, err := un.CombinedOutput(); err != nil {
		t.Fatalf("tar: %v %s", err, out)
	}
	if d := f.dirs[gen].diff(df150Host(t, in)); d != "" {
		t.Fatalf("tree generation %d as tar: %s", gen, d)
	}
	_, err = r.Digest()
	mustOK(t, err)
}

// TestDF200PlannedReads: whole reads of offloaded generations give the same bytes with plans, without them, and with page
// caches too small for them, and need far fewer round trips with them. Nothing stays held.
func TestDF200PlannedReads(t *testing.T) {
	f := df200Fixture(t, 4)
	old, oldP := remoteCacheBytes, remotePlanned
	t.Cleanup(func() { remoteCacheBytes, remotePlanned = old, oldP })
	gets := map[string]int64{}
	for _, c := range []struct {
		name    string
		planned bool
		cache   int64
	}{{"planned", true, old}, {"control", false, old}, {"small", true, 1 << 20}, {"small control", false, 1 << 20}, {"tiny", true, 128 << 10}, {"tiny control", false, 128 << 10}} {
		remotePlanned, remoteCacheBytes = c.planned, c.cache
		for gen := uint64(1); gen <= 4; gen += 3 {
			s := f.open(t)
			n := f.net.gets.Load()
			f.whole(t, s, gen)
			gets[c.name] += f.net.gets.Load() - n
			rs, err := remoteStoreFor(f.dir)
			mustOK(t, err)
			rs.fills.settle()
			if a := rs.ahead.Load(); a != 0 {
				t.Fatalf("%s: %d bytes of plans are still held", c.name, a)
			}
			mustOK(t, s.Close())
		}
	}
	t.Logf("GETs: %v", gets)
	if 2*gets["planned"] > gets["control"] {
		t.Fatalf("plans saved too little: %v", gets)
	}
}

// TestDF200PlannedMark: a first mark, verify and a transfer's plan of offloaded maps read a level at a time, and damage in a
// node is reported as without plans.
func TestDF200PlannedMark(t *testing.T) {
	f := df200Fixture(t, 4)
	oldP := remotePlanned
	t.Cleanup(func() { remotePlanned = oldP })
	gets := map[bool]int64{}
	needs := map[bool][]string{}
	for _, on := range []bool{true, false} {
		remotePlanned = on
		s := f.open(t)
		n := f.net.gets.Load()
		res, err := s.Verify(false)
		if err != nil || !res.OK() {
			t.Fatalf("verify: %v %+v", err, res.Issues)
		}
		gets[on] = f.net.gets.Load() - n
		for _, p := range [][2]*PoolPart{{{Kind: "tree", ID: f.tree, Generation: 4}, {Kind: "tree", ID: f.tree, Generation: 2}},
			{{Kind: "volume", ID: f.vol, Generation: 4}, {Kind: "volume", ID: f.vol, Generation: 2}}, {{Kind: "volume", ID: f.vol, Generation: 3}, nil}} {
			need, err := s.poolNeeds(p[0], p[1])
			mustOK(t, err)
			for _, c := range need {
				needs[on] = append(needs[on], fmt.Sprintf("%x %d", c.sha, c.length))
			}
		}
		mustOK(t, s.Close())
	}
	t.Logf("verify: %d GETs, %d without plans", gets[true], gets[false])
	if gets[true] >= gets[false] || !slices.Equal(needs[true], needs[false]) || len(needs[true]) == 0 {
		t.Fatalf("GETs %v; needs %d and %d", gets, len(needs[true]), len(needs[false]))
	}
	// Every answer of the remote is damaged: reads fail, as they do without plans, and end.
	f.net.bad.Store(true)
	for _, on := range []bool{true, false} {
		remotePlanned = on
		s := f.open(t)
		if res, err := s.Verify(false); err == nil && res.OK() {
			t.Fatalf("plans %v: verify passed over damaged nodes", on)
		}
		if _, _, err := s.VolumeDigest(f.vol, 2); err == nil {
			t.Fatalf("plans %v: a damaged volume was read", on)
		}
		if r, err := s.FileTreeOpenReader(f.tree, 3); err == nil {
			if _, err := r.Tar("", io.Discard); err == nil {
				t.Fatalf("plans %v: a damaged tree was read", on)
			}
			r.Close()
		}
		mustOK(t, s.Close())
	}
	f.net.bad.Store(false)
	remotePlanned = true
	s := f.open(t)
	defer s.Close()
	f.whole(t, s, 2)
}

// TestDF200ReaderLeaves: a consumer that stops in the middle of a tar gives up the plans, and the generation can go.
func TestDF200ReaderLeaves(t *testing.T) {
	f := df200Fixture(t, 3)
	s := f.open(t)
	defer s.Close()
	r, err := s.FileTreeOpenReader(f.tree, 2)
	mustOK(t, err)
	gone := errors.New("gone")
	if _, err := r.Tar("", df200Writer(func(n int64) error {
		if n > 300_000 {
			return gone
		}
		return nil
	})); !errors.Is(err, gone) {
		t.Fatalf("tar into a closed pipe: %v", err)
	}
	mustOK(t, r.Close())
	if _, err := s.VolumeTar(f.vol, 1, "disk", df200Writer(func(n int64) error {
		if n > 1<<20 {
			return gone
		}
		return nil
	})); !errors.Is(err, gone) {
		t.Fatalf("volume tar into a closed pipe: %v", err)
	}
	rs, err := remoteStoreFor(f.dir)
	mustOK(t, err)
	rs.fills.settle()
	if a := rs.ahead.Load(); a != 0 {
		t.Fatalf("%d bytes of plans are still held", a)
	}
	mustOK(t, s.FileTreeDeleteGeneration(f.tree, 2))
	mustOK(t, s.VolumeDeleteGeneration(f.vol, 1))
	f.whole(t, s, 3)
}

func df200Writer(fail func(n int64) error) io.Writer {
	var n int64
	return df200WriterFunc(func(p []byte) (int, error) {
		if n += int64(len(p)); fail(n) != nil {
			return 0, fail(n)
		}
		return len(p), nil
	})
}

type df200WriterFunc func([]byte) (int, error)

func (f df200WriterFunc) Write(p []byte) (int, error) { return f(p) }

// TestDF200OldGenerationsLeave: with placement on and a rule for history, serving maintenance offloads what only old generations hold.
// The newest is read without the remote, the old ones exactly through it; when they go, their objects do.
func TestDF200OldGenerationsLeave(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	net := df200Net(t, r)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.Close())
	df22Init(t, dir, r, "df200")
	oldGrace, oldNow, oldHold := remoteGrace, maintNow, remoteBundleHold
	t.Cleanup(func() { remoteGrace, maintNow, remoteBundleHold = oldGrace, oldNow, oldHold })
	remoteBundleHold = 0
	var shift time.Duration
	maintNow = func() time.Time { return time.Now().Add(shift) }
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	placeClassVerify = true
	placeClassMismatch.Store(0)
	t.Cleanup(func() {
		if placeClassVerify = false; placeClassMismatch.Load() != 0 {
			t.Errorf("%d incremental pack classes differ from fresh ones", placeClassMismatch.Load())
		}
	})
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	rng := rand.New(rand.NewPCG(200, 3))
	img := df150Bytes(rng, 9<<20)
	v, err := s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{})
	mustOK(t, err)
	images := [][]byte{bytes.Clone(img)}
	w := df150New(t, s)
	var files [][]byte
	for g := range 4 {
		files = append(files, df150Bytes(rng, 5<<20))
		df150Put(t, w, "/model", files[g])
		df150Put(t, w, "/note", []byte(fmt.Sprint("generation ", g)))
		df150Commit(t, w)
		if g > 0 {
			x, err := s.VolumeOpenWriter(v.Volume, 0)
			mustOK(t, err)
			p := df150Bytes(rng, 5<<20)
			copy(img[g<<20:], p)
			_, err = x.WriteAt(p, int64(g<<20))
			mustOK(t, err)
			_, err = x.Commit()
			mustOK(t, err)
			mustOK(t, x.Close())
			images = append(images, bytes.Clone(img))
		}
		shift += 24 * time.Hour
		df31Converge(t, s, opt, 20)
	}
	mustOK(t, w.Close())
	if n := s.remoteStatus().RemoteObjects; n != 0 {
		t.Fatalf("%d objects left without a rule", n)
	}
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "history", Bucket: volTierBucket, Tier: "cold"}}}))
	shift += 24 * time.Hour
	df31Converge(t, s, opt, 20)
	var remote int64
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			remote += p.size
		}
	}
	if remote < 20<<20 { // three old files of 5 MiB and three overwritten parts of the volume
		t.Fatalf("only %d bytes left for the remote", remote)
	}
	mustOK(t, s.Close())
	closeRemoteStore(dir)
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	file := func(gen uint64) []byte {
		t.Helper()
		r, err := s.FileTreeOpenReader(w.id, gen)
		mustOK(t, err)
		defer r.Close()
		f, err := r.Open("/model")
		mustOK(t, err)
		b := make([]byte, f.Info.Size)
		if _, err := f.ReadAt(b, 0); err != nil && err != io.EOF {
			t.Fatal(err)
		}
		return b
	}
	gens, err := s.FileTreeGenerations(w.id)
	mustOK(t, err)
	gens = gens[len(gens)-4:]
	n := net.gets.Load()
	net.bad.Store(true) // marks, verify and listings of old generations need nothing from the remote
	if res, err := s.Verify(false); err != nil || !res.OK() {
		t.Fatalf("verify without the remote: %v %+v", err, res.Issues)
	}
	for _, g := range gens {
		r, err := s.FileTreeOpenReader(w.id, g)
		mustOK(t, err)
		names := 0
		mustOK(t, r.Walk("", func(FileTreeInfo) error { names++; return nil }))
		if mustOK(t, r.Close()); names != 3 {
			t.Fatalf("generation %d lists %d names", g, names)
		}
	}
	net.bad.Store(false)
	if sum, _, err := s.VolumeDigest(v.Volume, 0); err != nil || sum != sha256.Sum256(img) || !bytes.Equal(file(0), files[3]) {
		t.Fatalf("the newest generations: %v", err)
	}
	if got := net.gets.Load() - n; got != 0 {
		t.Fatalf("maps and the newest generations took %d GETs", got)
	}
	for g := range 3 {
		if sum, _, err := s.VolumeDigest(v.Volume, uint64(g+1)); err != nil || sum != sha256.Sum256(images[g]) || !bytes.Equal(file(gens[g]), files[g]) {
			t.Fatalf("generation %d: %v", g, err)
		}
	}
	if net.gets.Load() == n {
		t.Fatal("the old generations were read without the remote")
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
	_, err = s.VolumeRetain(v.Volume, 1)
	mustOK(t, err)
	_, err = s.FileTreeRetain(w.id, 1)
	mustOK(t, err)
	remoteGrace = 0
	for range 4 {
		_, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
	}
	if left := df31RemoteKeys(t, r); left != s.remoteStatus().RemoteObjects || left > 1 {
		t.Fatalf("%d remote objects are left, %d referenced", left, s.remoteStatus().RemoteObjects)
	}
	if sum, _, err := s.VolumeDigest(v.Volume, 0); err != nil || sum != sha256.Sum256(img) || !bytes.Equal(file(0), files[3]) {
		t.Fatalf("the newest generations at the end: %v", err)
	}
}
