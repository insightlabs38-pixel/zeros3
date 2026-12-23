package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// File trees beside everything else a store holds: the live graph, maintenance, objects, volumes, protection sets,
// managed backups, handoff, peer repair, and the command line.

// df150Graph compares a mark with an independent walk of every tree.
func df150Graph(t *testing.T, s *Store, rr reachabilityResult) {
	t.Helper()
	chunks, seen := map[[32]byte]int{}, map[[32]byte]bool{}
	ids, err := s.FileTrees()
	mustOK(t, err)
	for _, id := range ids {
		gens, err := s.FileTreeGenerations(id)
		mustOK(t, err)
		for _, g := range gens {
			df150Decode(t, s, id, g, chunks, seen)
		}
	}
	live, _ := df49Sets(rr)
	if len(live) != len(chunks) {
		t.Fatalf("%d chunks live, %d named", len(live), len(chunks))
	}
	for sum := range chunks {
		if _, ok := live[sum]; !ok {
			t.Fatalf("chunk %x of a tree is not live", sum[:6])
		}
	}
	if len(s.graph.vnodes) != len(seen) {
		t.Fatalf("the graph has %d nodes, want %d", len(s.graph.vnodes), len(seen))
	}
	for sum, n := range chunks {
		if cnt, _ := s.graph.chunks.count(sum); int(cnt) != n {
			t.Fatalf("chunk %x counted %d times, want %d", sum[:6], cnt, n)
		}
	}
}

// TestDF150GraphFollowsTrees: scheduled marks stay deltas while trees change, are forked, retained and deleted, and
// count exactly what an independent walk counts; explicit marks agree (audit).
func TestDF150GraphFollowsTrees(t *testing.T) {
	df150Small(t, 3000, 200<<10, 1<<20)
	df49Verify(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	rng := rand.New(rand.NewPCG(150, 20))
	trees := []*FileTree{df150New(t, s)}
	df150Commit(t, trees[0])
	if rr, rep := df49Mark(t, s, true); !strings.HasPrefix(rep.GraphMark, "rebuild") || !rr.OK() || rr.FileTreeRootCount != 1 {
		t.Fatalf("first mark: %q %+v", rep.GraphMark, rr.Issues)
	}
	for i := range 50 {
		w := trees[rng.IntN(len(trees))]
		for range 1 + rng.IntN(5) {
			switch p := fmt.Sprintf("f%d", rng.IntN(9)); rng.IntN(5) {
			case 0:
				mustOK(t, w.RemoveAll(p))
			case 1:
				for j := range 40 {
					df150Put(t, w, fmt.Sprintf("s%d", (i*7+j)%200), []byte{byte(i), byte(j)})
				}
			default:
				h := df150Open(t, w, p)
				_, err := h.WriteAt(df150Payload(rng, 1+rng.IntN(90_000)), rng.Int64N(200_000))
				mustOK(t, err)
				mustOK(t, h.Close())
			}
		}
		r := df150Commit(t, w)
		switch rng.IntN(5) {
		case 0:
			_, err := s.FileTreeRetain(r.Tree, 1+rng.IntN(3))
			mustOK(t, err)
		case 1:
			f, err := s.FileTreeFork(r.Tree, 0)
			mustOK(t, err)
			n, err := s.FileTreeOpen(f.Tree, 0)
			mustOK(t, err)
			trees = append(trees, n)
		case 2:
			if len(trees) > 2 {
				k := slices.Index(trees, w)
				mustOK(t, w.Close())
				mustOK(t, s.FileTreeDelete(r.Tree))
				trees = slices.Delete(trees, k, k+1)
			}
		}
		reuse := i%7 != 6
		rr, rep := df49Mark(t, s, reuse)
		if want := map[bool]string{true: "delta", false: "audit"}[reuse]; rep.GraphMark != want || !rr.OK() {
			t.Fatalf("mark %d: %q, want %q; %+v", i, rep.GraphMark, want, rr.Issues)
		}
		df150Graph(t, s, rr)
	}
	// Uncommitted, already stored chunks are live for both kinds of mark, and garbage when the writer closes.
	w := trees[0]
	h := df150Open(t, w, "big")
	_, err := h.WriteAt(df150Bytes(rng, 900_000), 0)
	mustOK(t, err)
	if len(w.capSums) == 0 {
		t.Fatal("the fixture stored nothing uncommitted")
	}
	for _, reuse := range []bool{true, false} {
		rr, rep := df49Mark(t, s, reuse)
		if !rr.OK() || strings.HasPrefix(rep.GraphMark, "none") {
			t.Fatalf("mark with an open writer: %q %+v", rep.GraphMark, rr.Issues)
		}
		live := rr.liveSet()
		for _, c := range w.capSums {
			if !live.has(c.sum) {
				t.Fatal("an uncommitted chunk is not live")
			}
		}
	}
	for _, w := range trees {
		mustOK(t, w.Close())
	}
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("mark after close: %q", rep.GraphMark)
	}
	df150Graph(t, s, rr)
}

// TestDF150SharedBytesSeparateNames: an object, a volume and two trees hold the same bytes in one chunk. Each keeps
// them when the others change or go, none shows another's changes, and the chunk goes with the last of them.
func TestDF150SharedBytesSeparateNames(t *testing.T) {
	dead := ftDeadBytes
	ftDeadBytes = 0
	defer func() { ftDeadBytes = dead }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	block := df150Bytes(rand.New(rand.NewPCG(150, 21)), 4096)
	sum := sha256.Sum256(block)
	_, err = s.PutObject("b", "o", block, "", nil)
	mustOK(t, err)
	v, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	vw, err := s.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	_, err = vw.WriteAt(block, 8192)
	mustOK(t, err)
	_, err = vw.Commit()
	mustOK(t, err)
	mustOK(t, vw.Close())
	w := df150New(t, s)
	df150Put(t, w, "o", block)
	r := df150Commit(t, w)
	f, err := s.FileTreeFork(r.Tree, 0)
	mustOK(t, err)
	counts, elsewhere, err := s.queryChunkRootMembership(rootRef{"current", "b/o"}, []string{hex.EncodeToString(sum[:])})
	if err != nil || !slices.Equal(counts, []int{4}) || !elsewhere[0] {
		t.Fatalf("root membership: %v %v %v", counts, elsewhere, err)
	}
	// Writes on each side stay there.
	_, err = s.PutObject("b", "o", []byte("object"), "", nil)
	mustOK(t, err)
	h := df150Open(t, w, "o")
	_, err = h.WriteAt([]byte("tree"), 0)
	mustOK(t, err)
	mustOK(t, h.Close())
	df150Commit(t, w)
	if _, got, err := s.GetObject("b", "o"); err != nil || string(got) != "object" {
		t.Fatalf("object: %q %v", got, err)
	}
	top := df150Entry{typ: fs.ModeDir, mode: 0o755}
	df150Exact(t, s, r.Tree, 2, df150State{"": top, "o": {mode: 0o644, nlink: 1, first: "o", data: "tree" + string(block[4:])}})
	df150Exact(t, s, f.Tree, 1, df150State{"": top, "o": {mode: 0o644, nlink: 1, first: "o", data: string(block)}})
	mustOK(t, w.Close())
	zero := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	mustOK(t, s.VolumeDelete(v.Volume))
	mustOK(t, s.FileTreeDelete(r.Tree))
	for _, last := range []bool{false, true} {
		if last {
			mustOK(t, s.FileTreeDelete(f.Tree))
		}
		mustOK(t, s.Close())
		_, err := gcCollect(dir, true)
		mustOK(t, err)
		_, err = repackStore(dir, repackOptions{MaxLivePercent: 100, TargetBytes: 1 << 20})
		mustOK(t, err)
		s, err = OpenStore(dir)
		mustOK(t, err)
		if _, err := s.casRead(sum); (err != nil) != last {
			t.Fatalf("the shared chunk with the fork deleted=%v: %v", last, err)
		}
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("verify: %v %+v", err, res)
		}
	}
	mustOK(t, s.Close())
}

// TestDF150Transports: what carries a store directory carries its trees, every generation exact.
func TestDF150Transports(t *testing.T) {
	src, id, want := df150Fixture(t, 30)
	clone := func(t *testing.T) string {
		d := filepath.Join(t.TempDir(), "s")
		mustOK(t, exec.Command("cp", "-a", src, d).Run())
		return d
	}
	check := func(t *testing.T, dir string) {
		t.Helper()
		s, err := OpenStore(dir)
		mustOK(t, err)
		defer s.Close()
		df150All(t, s, id, want)
		if res, err := s.Verify(true); err != nil || !res.OK() || res.FileTreeRootCount != len(want) {
			t.Fatalf("verify: %v %+v", err, res)
		}
		w, err := s.FileTreeOpen(id, uint64(len(want)))
		mustOK(t, err)
		df150Put(t, w, "after", []byte("the next generation"))
		if r := df150Commit(t, w); r.Gen != uint64(len(want))+1 {
			t.Fatalf("generation %d", r.Gen)
		}
		mustOK(t, w.Close())
	}
	t.Run("handoff", func(t *testing.T) {
		a, b := clone(t), filepath.Join(t.TempDir(), "D")
		df142Move(t, a, b)
		df142Refuses(t, a)
		check(t, b)
	})
	t.Run("managed backup", func(t *testing.T) {
		r := newDF22Remote(t)
		dir, bodies := df38Setup(t, r, "df150/base", 4, 0)
		s := OpenStoreT(t, dir)
		var b bytes.Buffer
		o := OpenStoreT(t, clone(t))
		_, err := o.FileTreeBundleExport(id, 6, 0, &b)
		mustOK(t, err)
		_, err = s.FileTreeBundleImport(&b, false)
		mustOK(t, err)
		mustOK(t, s.Close())
		art := filepath.Join(t.TempDir(), "a")
		df38Backup(t, dir, art)
		if _, err := RemoteBackupVerify(art, true); err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(t.TempDir(), "r")
		df38Restore(t, art, dst, remoteRoleReader)
		df38Read(t, dst, bodies)
		df150Exact(t, OpenStoreT(t, dst), id, 6, want[6])
		mustOK(t, os.Remove(filepath.Join(art, backupImageDir, "filetrees", id, fmt.Sprintf("%016x.zft", 6))))
		if _, err := RemoteBackupVerify(art, false); err == nil {
			t.Fatal("an artifact without a tree root verifies")
		}
	})
	t.Run("peer repair", func(t *testing.T) {
		dir := clone(t)
		peer := df120Peer(t, dir, nil)
		s, err := OpenStore(dir)
		mustOK(t, err)
		s.sealSegments()
		mustOK(t, s.Close())
		for _, p := range df120Packs(t, dir) { // and with them every node, level by level
			mustOK(t, os.Remove(filepath.Join(dir, p)))
		}
		s, err = OpenStore(dir)
		mustOK(t, err)
		st, err := s.repairFromPeer(repairConfig{Peer: peer})
		if err != nil || !st.PostRepairOK || st.Repaired == 0 {
			t.Fatalf("repair: %v %+v", err, st)
		}
		mustOK(t, s.Close())
		check(t, dir)
	})
	t.Run("protection sets", func(t *testing.T) {
		dir := clone(t)
		base := t.TempDir()
		_, err := compactStore(dir, authCompactOpts())
		mustOK(t, err)
		doms := []string{filepath.Join(base, "d0"), filepath.Join(base, "d1"), filepath.Join(base, "d2")}
		mustOK(t, protectInit(dir, protInitOptions{K: 2, M: 1, Domains: doms, SharedDevice: true}))
		s, err :=
			openStoreWith(dir, true, true, true)
		mustOK(t, err)
		s.sealSegments()
		rep, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
		if err != nil || rep.Protect == nil || rep.Protect.Uncovered != 0 {
			t.Fatalf("protect: %v %+v", err, rep.Protect)
		}
		mustOK(t, s.Close())
		for _, p := range df120Packs(t, dir) {
			mustOK(t, os.Remove(filepath.Join(dir, p)))
		}
		if rep, vr, err := protectRepair(context.Background(), dir, nil); err != nil || !vr.OK() || len(rep.RebuiltPacks) == 0 {
			t.Fatalf("repair: %v %+v", err, rep)
		}
		check(t, dir)
	})
}

func TestDF150CLI(t *testing.T) {
	bin, dir := buildZeros3Binary(t), t.TempDir()
	st, d2, src := filepath.Join(dir, "store"), filepath.Join(dir, "replica"), filepath.Join(dir, "src")
	run := func(store, stdin string, ok bool, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, append([]string{"tree", args[0], "-store", store}, args[1:]...)...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	mustOK(t, os.MkdirAll(filepath.Join(src, "sub"), 0o755))
	mustOK(t, os.WriteFile(filepath.Join(src, "sub/a"), bytes.Repeat([]byte("abc "), 50_000), 0o640))
	run(st, "", false, "list") // no store is created by a command that reads
	if _, err := os.Stat(st); !os.IsNotExist(err) {
		t.Fatal("a reading command created a store")
	}
	var r struct{ Root struct{ Tree string } }
	mustOK(t, json.Unmarshal([]byte(run(st, "", true, "import", src)), &r))
	id := r.Root.Tree
	run(st, "hello", true, "write", "-offset", "4", "-expect", "1", id, "sub/a")
	run(st, "late", false, "write", "-expect", "1", id, "sub/a")
	if got := run(st, "", true, "cat", "-offset", "2", "-length", "9", id, "sub/a"); got != "c hellobc" {
		t.Fatalf("cat %q", got)
	}
	if got := run(st, "", true, "cat", "-gen", "1", "-length", "8", id, "sub/a"); got != "abc abc " {
		t.Fatalf("cat of generation 1 %q", got)
	}
	// All of a batch or nothing.
	run(st, `{"op":"mkdir","path":"x/y","all":true}`+"\n"+`{"op":"remove","path":"nothing"}`, false, "batch", id)
	run(st, "", false, "stat", id, "x")
	run(st, `{"op":"mkdir","path":"x/y","all":true}
{"op":"write","path":"x/y/t","text":"one\n","mode":"0600"}
{"op":"append","path":"x/y/t","data":"dHdvCg=="}
{"op":"rename","path":"sub/a","to":"x/a"}
{"op":"clone","path":"x/a","to":"x/b"}
{"op":"link","path":"x/a","to":"x/c"}
{"op":"symlink","path":"x/l","target":"a"}
{"op":"truncate","path":"x/b","size":3}
{"op":"punch","path":"x/a","offset":0,"length":100}
{"op":"setattr","path":"x/a","mode":"0444","mtime":"2020-01-02T03:04:05.5Z"}
{"op":"remove","path":"sub"}`, true, "batch", id)
	run(st, "", true, "mkdir", "-p", id, "q/r")
	run(st, "", true, "mv", id, "x/y", "q/y")
	run(st, "", true, "rm", "-r", id, "q/r")
	run(st, "", true, "put", filepath.Join(src, "sub/a"), id, "q/whole")
	run(st, "", true, "truncate", "-size", "1M", id, "q/whole")
	if got := run(st, "", true, "cat", id, "q/y/t"); got != "one\ntwo\n" {
		t.Fatalf("cat %q", got)
	}
	if got := run(st, "", true, "stat", id, "x/a"); !strings.Contains(got, `"2020-01-02T03:04:05.5Z"`) || !strings.Contains(got, `"0444"`) || !strings.Contains(got, `"links": 2`) {
		t.Fatalf("stat %s", got)
	}
	if got := strings.Count(run(st, "", true, "find", id), "\n"); got != 10 {
		t.Fatalf("find: %d entries\n%s", got, run(st, "", true, "find", id))
	}
	out := filepath.Join(dir, "out")
	run(st, "", true, "export", "-out", out, id, "x")
	want := bytes.Repeat([]byte("abc "), 50_000)
	copy(want[4:], "hello")
	b, err := os.ReadFile(filepath.Join(out, "b"))
	if err != nil || string(b) != "abc" {
		t.Fatalf("export: %q %v", b, err)
	}
	clear(want[:100])
	if b, err = os.ReadFile(filepath.Join(out, "c")); err != nil || !bytes.Equal(b, want) {
		t.Fatalf("export of a linked file differs: %v", err)
	}
	full, inc := filepath.Join(dir, "full"), filepath.Join(dir, "inc")
	run(st, "", true, "bundle-export", "-gen", "2", "-out", full, id)
	run(st, "", true, "bundle-export", "-base", "2", "-out", inc, id)
	run(d2, "", true, "bundle-import", full)
	run(d2, "", true, "bundle-import", inc)
	if a, b := run(st, "", true, "digest", id), run(d2, "", true, "digest", id); a != b {
		t.Fatalf("digests differ: %s %s", a, b)
	}
	run(d2, "", true, "check", id)
	run(st, "", true, "retain", "-keep", "1", id)
	run(st, "", false, "nonsense", id)
	run(st, "", false, "rm", id)
	for _, args := range [][]string{{"gc", "-store", st, "-apply"}, {"verify", "-store", st, "-deep"}} {
		if out, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run(st, "", true, "digest", id)
}

// TestDF150BesideOptimizer: converting objects to other representations, which retires their chunks, leaves files with
// the same bytes exact, whichever was stored first.
func TestDF150BesideOptimizer(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(150, 40))
	base := make([]byte, 900_000)
	for i := range base {
		base[i] = byte(rng.Uint32() % 7)
	}
	w := df150New(t, s)
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	round := func(r int) {
		for i := range 4 {
			v := slices.Clone(base)
			for range 20 {
				v[rng.IntN(len(v))] = byte(rng.Uint32())
			}
			k := fmt.Sprintf("r%d-%d", r, i)
			if i%2 == 0 {
				_, err := s.PutObject("b", k, v, "", nil)
				mustOK(t, err)
			}
			df150Put(t, w, k, v)
			if i%2 == 1 {
				_, err := s.PutObject("b", k, v, "", nil)
				mustOK(t, err)
			}
			want[k] = df150Entry{mode: 0o644, nlink: 1, first: k, data: string(v)}
		}
	}
	for r := range 2 {
		round(r)
		root := df150Commit(t, w)
		_, err = s.AuthorityOptimize(context.Background(), OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, AllowDelta: true, AllowRep: true, Apply: true}})
		mustOK(t, err)
		df150Exact(t, s, root.Tree, root.Gen, want)
	}
	mustOK(t, w.Close())
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = OpenStoreT(t, dir)
	df150Exact(t, s, w.id, 2, want)
	for k, e := range want {
		if e.typ == 0 {
			if _, got, err := s.GetObject("b", k); err != nil || string(got) != e.data {
				t.Fatalf("object %s: %v", k, err)
			}
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res.Issues)
	}
}

// TestDF150FailedChangeIsNeverCommitted: a change that stops on unreadable metadata poisons the writer, so nothing of
// it can become a generation; a refused one does not.
func TestDF150FailedChangeIsNeverCommitted(t *testing.T) {
	dir, id, want := df150Fixture(t, 41)
	s := OpenStoreT(t, dir)
	head := uint64(len(want))
	w, err := s.FileTreeOpen(id, head)
	mustOK(t, err)
	if err := w.Rename("d", "d/x"); err == nil {
		t.Fatal("a directory moved below itself")
	}
	mustOK(t, w.Mkdir("ok", 0o755))
	r := df150Commit(t, w)
	mustOK(t, w.Close())
	s.sealSegments()
	n, err := s.ftNode(r.tree)
	mustOK(t, err)
	if len(n.kids) < 3 {
		t.Fatal("the fixture's tree is too small")
	}
	kid := n.kids[len(n.kids)-1] // a leaf of the last files of d
	loc, ok := s.packLookup(kid.sum)
	if !ok {
		t.Fatal("the leaf is not in a pack")
	}
	p := s.packSnap().packs[loc.pack].path
	b, err := os.ReadFile(p)
	mustOK(t, err)
	b[int(loc.off)+int(loc.stored)/2] ^= 0x40
	mustOK(t, os.WriteFile(p, b, 0o644))
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	w, err = s.FileTreeOpen(id, 0)
	mustOK(t, err)
	if err := w.RemoveAll("d"); err == nil {
		t.Fatal("a directory with an unreadable part was removed")
	}
	if _, err := w.Commit(); err == nil {
		t.Fatal("a part of a change was committed")
	}
	mustOK(t, w.Close())
	if h, err := s.FileTreeRootAt(id, 0); err != nil || h.Gen != r.Gen {
		t.Fatalf("head %+v %v", h, err)
	}
}
