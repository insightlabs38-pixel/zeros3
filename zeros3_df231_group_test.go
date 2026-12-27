package main

// DF231 integration: the operating contract of DF228-DF231 end to end, on three servers of one host. A generation counts as
// committed only once DF229's receipt says that verified, kept copies exist at distinct members and DF228's register names
// it; DF231's owner reads and moves it below its prefix. The writer is lost and comes back; another member takes over; a
// stale write, an unacknowledged generation and retention are adverse controls; the result is archived and restored.
// The model is the source's tree at each commit; every member that is said to hold a committed generation is compared
// with it byte for byte.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"
)

func TestDF231GroupMemberLoss(t *testing.T) {
	rng := rand.New(rand.NewPCG(231, 2))
	ctx := context.Background()
	a, b, c := df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	site := map[string]*df180Site{"a": a, "b": b, "c": c}
	for _, x := range site {
		df231Owner(t, x.s, "team")
	}
	cfg, err := decisionConfigure("team-app", []string{"a=" + a.cfg.Endpoint, "b=" + b.cfg.Endpoint, "c=" + c.cfg.Endpoint}, a.cfg, nil)
	mustOK(t, err)
	cl, err := NewDecisionClient(cfg, a.cfg, nil)
	mustOK(t, err)
	_, err = cl.Init(ctx)
	mustOK(t, err)
	holds := func(m *DecisionMember, roots []PoolPart) error { return decisionHolds(site[m.Name].cfg, m, roots) }
	p := df180Pool(t, 2, b, c) // copies at b and c, kept there (DF229)

	// The writer a: the team's tree.
	v, err := cl.Take(ctx, "a", "take a", holds)
	mustOK(t, err)
	w := df150New(t, a.s)
	model := map[uint64]df150State{}
	write := func(s *Store, w *FileTree) uint64 {
		t.Helper()
		for range 3 + rng.IntN(5) {
			df150Put(t, w, fmt.Sprintf("f%02d", rng.IntN(20)), df150Bytes(rng, 2000+rng.IntN(60_000)))
		}
		r := df150Commit(t, w)
		rd, err := s.FileTreeOpenReader(r.Tree, r.Gen)
		mustOK(t, err)
		defer rd.Close()
		model[r.Gen] = df150Through(t, rd)
		return r.Gen
	}
	g1 := write(a.s, w)
	tree := w.Head().Tree
	ta, err := a.s.ownFind("team")
	mustOK(t, err)
	mustOK(t, a.s.ownClaims([]ownClaim{{ta, ownKey{"tree", tree}}}))
	publish := func(writer string, epoch, gen uint64) *Decision {
		t.Helper()
		x := site[writer]
		r, err := p.put(x.cfg, fmt.Sprintf("tree:%s@%d", tree, gen), false)
		mustOK(t, err)
		rc, err := p.eligible(r.Root, PoolRule{SameDevice: true})
		mustOK(t, err)
		if !rc.Eligible || rc.Counted != 2 {
			t.Fatalf("%s: not eligible: %+v", r.Root, rc)
		}
		parts, err := decisionParts(x.cfg, []string{fmt.Sprintf("tree:%s@%d", tree, gen)})
		mustOK(t, err)
		v, err := cl.Commit(ctx, writer, epoch, parts, fmt.Sprintf("commit %s %d", writer, gen))
		mustOK(t, err)
		return v
	}
	publish("a", v.Epoch, g1)
	g2 := write(a.s, w)
	v = publish("a", v.Epoch, g2)
	g3a := write(a.s, w) // a's own: never put, never committed
	mustOK(t, w.Close())

	exact := func(at *df180Site, d *Decision) {
		t.Helper()
		x := d.root("tree", tree)
		if x == nil {
			t.Fatal("the register names no generation")
		}
		r, err := at.s.typedRoot(fileTreeKind, tree, x.Generation)
		mustOK(t, err)
		if fmt.Sprintf("%x", r.commit) != x.Commitment {
			t.Fatalf("%s holds another generation %d", at.name, x.Generation)
		}
		df150Exact(t, at.s, tree, x.Generation, model[x.Generation])
	}
	// The writer is lost. b takes over only because it holds every committed generation.
	a.set(true, nil)
	if v, err = cl.Take(ctx, "b", "take b", holds); err != nil || v.Epoch != 2 || v.Writer != "b" {
		t.Fatalf("take: %+v %v", v, err)
	}
	if x := v.root("tree", tree); x.Generation != g2 {
		t.Fatalf("committed %d, want %d", x.Generation, g2)
	}
	exact(b, v)
	exact(c, v)

	// b goes on as the team's. Pools make copies at a store's own address, so the copy has no owner there: the operator adopts it.
	if b.s.ownerOf("tree", tree) != nil {
		t.Fatal("a pooled copy got an owner by itself")
	}
	tb, err := b.s.ownFind("team")
	mustOK(t, err)
	mustOK(t, b.s.ownClaims([]ownClaim{{tb, ownKey{"tree", tree}}}))
	bw, err := b.s.FileTreeOpen(tree, 0)
	mustOK(t, err)
	g3b := write(b.s, bw)
	mustOK(t, bw.Close())
	if g3b != g3a {
		t.Fatalf("generations %d and %d", g3a, g3b)
	}
	v = publish("b", v.Epoch, g3b)

	// a comes back: its commit is refused by the register, its generation 3 is not the committed one, and reads never see it.
	a.set(false, nil)
	ra, err := a.s.typedRoot(fileTreeKind, tree, g3a)
	mustOK(t, err)
	if _, err := cl.Commit(ctx, "a", 1, []PoolPart{{Kind: "tree", ID: tree, Generation: g3a, Commitment: fmt.Sprintf("%x", ra.commit)}}, "stale"); !errors.Is(err, errDecisionFenced) {
		t.Fatalf("the stale writer: %v", err)
	}
	if v, err = cl.Read(ctx); err != nil || v.root("tree", tree).Commitment == fmt.Sprintf("%x", ra.commit) {
		t.Fatalf("read: %+v %v", v, err)
	}
	if holds(v.member("a"), v.Roots) == nil {
		t.Fatal("a holds b's generation")
	}
	// It rejoins below the team's prefix. A head can not be taken back, so its copy goes, unacknowledged generation and all, and the
	// committed one comes from b.
	if err := a.s.FileTreeDeleteGeneration(tree, g3a); err == nil {
		t.Fatal("the head of a tree was deleted")
	}
	mustOK(t, a.s.FileTreeDelete(tree))
	_, err = transferRoot(rootTransferConfig{Source: df231At(b.cfg, "team"), Dest: df231At(a.cfg, "team"), Kind: fileTreeKind, ID: tree, Workers: 2})
	mustOK(t, err)
	mustOK(t, holds(v.member("a"), v.Roots))
	exact(a, v)

	// Reclamation: c's own retention keeps what the pool keeps there, while a reader holds the committed generation.
	rd, err := c.s.FileTreeOpenReader(tree, g3b)
	mustOK(t, err)
	_, err = c.s.FileTreeRetain(tree, 1)
	mustOK(t, err)
	exact(c, v)
	mustOK(t, rd.Close())
	for _, g := range []uint64{g1, g2} { // older generations stay kept as long as the pool records them
		if _, err := c.s.typedRoot(fileTreeKind, tree, g); err != nil {
			t.Fatalf("generation %d at c: %v", g, err)
		}
	}

	// A portable backup: the team at b as an archive, restored into a store that had nothing; the committed generation is there.
	ob, err := b.s.ownFind("team")
	mustOK(t, err)
	l, err := b.s.ownArchive(ob)
	mustOK(t, err)
	var roots []archiveRoot
	for _, x := range l {
		kind, id, _ := strings.Cut(x, ":")
		mustOK(t, archiveRootFlag{kind: kind, to: &roots}.Set(id))
	}
	file := filepath.Join(t.TempDir(), "team.tar")
	mustOK(t, writeStream(file, func(w io.Writer) error {
		_, err := writeArchive(b.s, nil, roots, w, archiveOptions{codec: archGzip})
		return err
	}))
	from, err := openBundles([]string{file}, false)
	mustOK(t, err)
	t.Cleanup(func() { closeBundles(from) })
	d := df180Serve(t, "d")
	if _, err := d.s.ownRestore(from, "", nil, true, false); err != nil {
		t.Fatal(err)
	}
	if o := d.s.ownerOf("tree", tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the restored tree is not the team's")
	}
	exact(d, v)
}
