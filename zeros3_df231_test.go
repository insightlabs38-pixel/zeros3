package main

// DF231: one owner across servers. A tenant whose only address is its owner's prefix (section 16zn) moves its volumes and trees
// between running servers, resumes an interrupted move after a restart, and stages them, and learns nothing by digest of what
// the store holds for others. The model of each tree generation is taken at the source when it is committed; the destination
// is compared with it byte for byte.

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"testing"
)

func df231At(c syncClientConfig, owner string) syncClientConfig {
	c.Endpoint += zeros3OwnerPrefix + owner
	c.found = nil
	return c
}

func df231Owner(t *testing.T, s *Store, name string) *owner {
	t.Helper()
	must2(s.ownCreate(OwnerRequest{Op: "create", Name: name}))
	o, err := s.ownFind(name)
	mustOK(t, err)
	return o
}

// df231Closure is every chunk and map node of a generation, each once.
func df231Closure(t *testing.T, s *Store, k *rootKind, id string, gen uint64) (l []syncChunkDescriptor, size int64) {
	t.Helper()
	r, err := s.typedRoot(k, id, gen)
	mustOK(t, err)
	var plan []bundleChunkDesc
	if k == volumeKind {
		plan, err = s.volNeeds(r.vol, nil)
	} else {
		plan, err = s.ftNeeds(r.tree, nil)
	}
	mustOK(t, err)
	for _, c := range plan {
		l = append(l, syncChunkDescriptor{fmt.Sprintf("%x", c.sha), int64(c.length)})
		size += int64(c.length)
	}
	return l, size
}

func df231Refused(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: not refused", what)
	}
}

func TestDF231OwnerTransfer(t *testing.T) {
	for _, small := range []bool{false, true} {
		t.Run(fmt.Sprint(small), func(t *testing.T) {
			if small { // answers cut at every place, small nodes
				df150Small(t, 4<<10, 64<<10, 1<<10)
				most := rootMissingMax
				rootMissingMax = 8
				t.Cleanup(func() { rootMissingMax = most })
			}
			df231OwnerTransfer(t)
		})
	}
}

func df231OwnerTransfer(t *testing.T) {
	rng := rand.New(rand.NewPCG(231, 1))
	bdir := t.TempDir()
	a, b := df163Open(t, t.TempDir()), df163Open(t, bdir)
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	ta := df231Owner(t, a, "team")
	df231Owner(t, b, "team")
	df231Owner(t, b, "rival")
	src, dst := df231At(ca, "team"), df231At(cb, "team")
	send := func(k *rootKind, id string, gen uint64, asNew bool) RootTransferResult {
		t.Helper()
		res, err := transferRoot(rootTransferConfig{Source: src, Dest: dst, Kind: k, ID: id, Generation: gen, AsNew: asNew, Workers: 4})
		mustOK(t, err)
		return res
	}

	// The team's tree on a; half of its files are objects of the store b, which nobody owns.
	mustOK(t, b.CreateBucket("b"))
	w := df150New(t, a)
	want := map[uint64]df150State{}
	commit := func() uint64 {
		t.Helper()
		r := df150Commit(t, w)
		rd, err := a.FileTreeOpenReader(r.Tree, r.Gen)
		mustOK(t, err)
		defer rd.Close()
		want[r.Gen] = df150Through(t, rd)
		return r.Gen
	}
	mustOK(t, w.Mkdir("d", 0o755))
	for i := range 40 {
		body := df150Bytes(rng, 5000+i*7000)
		df150Put(t, w, fmt.Sprintf("d/f%02d", i), body)
		if i%2 == 0 {
			must2(b.PutObject("b", fmt.Sprint(i), body, "", nil))
		}
	}
	g1 := commit()
	tree := w.Head().Tree
	mustOK(t, a.ownClaims([]ownClaim{{ta, ownKey{"tree", tree}}}))

	all, total := df231Closure(t, a, fileTreeKind, tree, g1)
	_, lack := df163Lack(t, a, b, fileTreeKind, tree, g1)
	if lack >= total {
		t.Fatalf("the store b should hold part of the tree: lacks %d of %d", lack, total)
	}
	// Adverse control: the owner's negotiation names what the store holds for others as missing.
	dd, err := discoverRootPeer(dst)
	mustOK(t, err)
	caps, ok := bulkCapsOf(dd)
	if !ok || !bytes.Contains([]byte(fmt.Sprint(dd.RootTransfer)), []byte("tree")) || dd.Owner == "" {
		t.Fatalf("below the prefix: %+v", dd)
	}
	miss, err := negotiateBulkMissing(dst, caps, all)
	mustOK(t, err)
	if len(miss) != len(all) {
		t.Fatalf("an owner that has nothing at b learns that b holds %d of %d chunks", len(all)-len(miss), len(all))
	}

	res := send(fileTreeKind, tree, g1, false)
	if res.Status != "imported" || res.Bytes != total {
		t.Fatalf("sent %d of %d bytes (the store lacked %d): %+v", res.Bytes, total, lack, res)
	}
	if o := b.ownerOf("tree", tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the tree that came below the prefix is not the owner's")
	}
	df150Exact(t, b, tree, g1, want[g1])

	// Another owner of b gets nothing of it, by root or by digest.
	rival := df231At(cb, "rival")
	if _, err := rootCall(rival, http.MethodGet, url.Values{"tree": {tree}}, nil, nil); err == nil {
		t.Fatal("another owner reads the root")
	}
	var buf bytes.Buffer
	df231Refused(t, "another owner fetches a chunk by digest", fetchBulkChunks(t.Context(), rival, all[:1], nil, &buf))
	if _, err := transferRoot(rootTransferConfig{Source: rival, Dest: df145Serve(t, df163Open(t, t.TempDir())), Kind: fileTreeKind, ID: tree, Workers: 2}); err == nil {
		t.Fatal("another owner sends the root away")
	}
	if code, _ := df231Get(t, rival, zeros3RootCheckPath+"?tree="+tree); code == http.StatusOK {
		t.Fatal("another owner checks the root")
	}
	if code, msg := df231Get(t, dst, zeros3RootCheckPath+"?tree="+tree); code != http.StatusOK {
		t.Fatalf("the owner checks its root: %d %s", code, msg)
	}
	// A mend names only chunks the owner has had; the frame is a chunk of its tree from a.
	buf.Reset()
	mustOK(t, fetchBulkChunks(t.Context(), src, all[:1], nil, &buf))
	mend := func(cfg syncClientConfig) int {
		resp, _, err := cfg.signAndDo(t.Context(), http.MethodPost, zeros3RootMendPath, buf.Bytes(), map[string]string{"Content-Type": "application/octet-stream"})
		mustOK(t, err)
		return resp.StatusCode
	}
	if mend(rival) == http.StatusOK || mend(dst) != http.StatusOK {
		t.Fatal("a mend below a prefix is the owner's only")
	}
	// A root that exists at b and is nobody's cannot be taken over by an import below the prefix.
	other := df150New(t, b)
	df150Put(t, other, "x", []byte("nobody's"))
	df150Commit(t, other)
	mustOK(t, other.Close())
	graw, err := rootCall(src, http.MethodGet, url.Values{"tree": {tree}, "generation": {fmt.Sprint(g1)}}, nil, nil)
	mustOK(t, err)
	if _, err := rootCall(dst, http.MethodPost, url.Values{"as": {other.Head().Tree}}, graw, nil); err == nil || b.ownerOf("tree", other.Head().Tree) != nil {
		t.Fatalf("an import below the prefix claims a tree of the store: %v", err)
	}

	// Later generations go by what changed: the base is the owner's.
	for range 4 {
		df150Put(t, w, fmt.Sprintf("d/f%02d", rng.IntN(40)), df150Bytes(rng, 30_000))
		mustOK(t, w.RemoveAll(fmt.Sprintf("d/f%02d", 10+rng.IntN(30))))
		commit()
	}
	g := commit()
	if res := send(fileTreeKind, tree, 0, false); res.Base != g1 || res.Generation != g || res.Bytes > 300_000 {
		t.Fatalf("%+v", res)
	}
	df150Exact(t, b, tree, g, want[g])
	if res := send(fileTreeKind, tree, g, false); res.Status != "present" || res.Chunks != 0 {
		t.Fatalf("again: %+v", res)
	}
	fork := send(fileTreeKind, tree, g1, true)
	if o := b.ownerOf("tree", fork.ID); fork.ID == tree || o == nil || o.rec.Name != "team" {
		t.Fatalf("a fork made below the prefix: %+v", fork)
	}
	df150Exact(t, b, fork.ID, 1, want[g1])

	// An import cut off after half of what it lacked, then b restarts: nothing is advertised, and the move goes on.
	df150Put(t, w, "d/new", df150Bytes(rng, 200_000))
	gc := commit()
	token := newUUIDv7()
	q := url.Values{"tree": {tree}, "generation": {fmt.Sprint(gc)}, "hold": {token}}
	raw, err := rootCall(src, http.MethodGet, q, nil, nil)
	mustOK(t, err)
	head, err := b.typedRoot(fileTreeKind, tree, 0)
	mustOK(t, err)
	offer := url.Values{"base": {fmt.Sprint(head.gen)}, "base_commitment": {fmt.Sprintf("%x", head.commit)}}
	var o RootOffer
	_, err = rootCall(dst, http.MethodPost, offer, raw, &o)
	mustOK(t, err)
	if o.Status != "missing" || len(o.Missing) == 0 {
		t.Fatalf("%+v", o)
	}
	sd, err := discoverRootPeer(src)
	mustOK(t, err)
	mustOK(t, relayMissingChunks(2, src, dst, sd, dd, o.Missing[:(len(o.Missing)+1)/2], "test"))
	for _, s := range []*Store{b} {
		if r, err := s.typedRoot(fileTreeKind, tree, 0); err != nil || r.gen != g {
			t.Fatalf("an unfinished import is the head: %v %v", r, err)
		}
		if _, err := s.typedRoot(fileTreeKind, tree, gc); !errors.Is(err, errNoSuchFileTree) {
			t.Fatalf("an unfinished import is a generation: %v", err)
		}
	}
	mustOK(t, b.Close())
	b = df163Open(t, bdir)
	cb = df145Serve(t, b)
	dst, rival = df231At(cb, "team"), df231At(cb, "rival")
	if r, err := b.typedRoot(fileTreeKind, tree, 0); err != nil || r.gen != g {
		t.Fatalf("after the restart: %v %v", r, err)
	}
	if o := b.ownerOf("tree", tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the owner's row did not survive the restart")
	}
	res = send(fileTreeKind, tree, gc, false)
	if res.Generation != gc || res.Base != g {
		t.Fatalf("%+v", res)
	}
	df150Exact(t, b, tree, gc, want[gc])

	// A volume of the team through generations, some skipped.
	m := df140Model{data: make([]byte, 2<<20), alloc: make([]byte, 2<<20/4096), bs: 4096}
	v, err := a.VolumeCreate(2<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	mustOK(t, a.ownClaims([]ownClaim{{ta, ownKey{"volume", v.Volume}}}))
	vw, err := a.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	for round := range 6 {
		for range 1 + rng.IntN(8) {
			df140Step(t, vw, &m, rng, 3<<20)
		}
		r, err := vw.Commit()
		mustOK(t, err)
		if round%3 == 1 {
			continue
		}
		if res := send(volumeKind, v.Volume, r.Gen, false); res.Generation != r.Gen {
			t.Fatalf("round %d: %+v", round, res)
		}
		df140Check(t, b, v.Volume, r.Gen, m, rng)
	}
	mustOK(t, vw.Close())
	if o := b.ownerOf("volume", v.Volume); o == nil || o.rec.Name != "team" {
		t.Fatal("the volume is not the owner's")
	}

	// A stage of the owner at b: its bucket and roots are the owner's, another owner sees and changes none of it.
	ob, err := b.ownFind("team")
	mustOK(t, err)
	mustOK(t, b.ownCreateBucket(ob, "tb"))
	id := newStageID()
	_, err = stageCall(rival, StageRequest{Version: stageVersion, Op: "create", Stage: newStageID(), Scopes: []string{"s3://tb"}})
	df231Refused(t, "a stage of another owner's bucket", err)
	made, err := stageCall(dst, StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://tb"}})
	mustOK(t, err)
	if o := b.ownerOf("bucket", made.Bucket); o == nil || o.rec.Name != "team" {
		t.Fatal("the stage's bucket is not the owner's")
	}
	_, err = stageCall(rival, StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "tree", Target: tree}})
	df231Refused(t, "another owner stages in the team's stage", err)
	_, err = stageCall(rival, StageRequest{Version: stageVersion, Op: "extend", Stage: id})
	df231Refused(t, "another owner extends the team's stage", err)
	nobody := df150New(t, b)
	df150Put(t, nobody, "x", []byte("nobody's"))
	df150Commit(t, nobody)
	mustOK(t, nobody.Close())
	_, err = stageCall(dst, StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "tree", Target: nobody.Head().Tree}})
	df231Refused(t, "the owner stages a tree that is not its own", err)
	r, err := stageCall(dst, StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "tree", Target: tree}})
	mustOK(t, err)
	staged := r.Roots[0].Staged
	if o := b.ownerOf("tree", staged); o == nil || o.rec.Name != "team" {
		t.Fatal("the staged tree is not the owner's")
	}
	var list struct{ Stages []*StageReport }
	mustOK(t, stageGet(rival, nil, &list))
	if len(list.Stages) != 0 {
		t.Fatalf("another owner lists %d stages", len(list.Stages))
	}
	mustOK(t, stageGet(dst, nil, &list))
	if len(list.Stages) != 1 {
		t.Fatalf("the owner lists %d stages", len(list.Stages))
	}
	sw, err := b.FileTreeOpen(staged, 0)
	mustOK(t, err)
	df150Put(t, sw, "d/staged", []byte("staged at b"))
	df150Commit(t, sw)
	mustOK(t, sw.Close())
	done, err := stageCall(dst, StageRequest{Version: stageVersion, Op: "commit", Stage: id})
	mustOK(t, err)
	if len(done.Commit.Roots) != 1 || done.Commit.Roots[0].Generation != gc+1 {
		t.Fatalf("%+v", done.Commit)
	}
	rd, err := b.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	f, err := rd.Open("d/staged")
	mustOK(t, err)
	got := make([]byte, f.Info.Size)
	f.ReadAt(got, 0)
	mustOK(t, rd.Close())
	if string(got) != "staged at b" {
		t.Fatalf("%q", got)
	}
	// The generation decided at b goes back to a below the same owner's prefix.
	mustOK(t, w.Close())
	back, err := transferRoot(rootTransferConfig{Source: dst, Dest: src, Kind: fileTreeKind, ID: tree, Workers: 2})
	mustOK(t, err)
	if back.Generation != gc+1 || back.Base != gc {
		t.Fatalf("back: %+v", back)
	}
	df145Verify(t, b)
}

func df231Get(t *testing.T, cfg syncClientConfig, path string) (int, []byte) {
	t.Helper()
	resp, data, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
	mustOK(t, err)
	return resp.StatusCode, data
}
