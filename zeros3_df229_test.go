package main

import (
	"errors"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// df229Gens returns the generations of a volume or tree at a site.
func df229Gens(t *testing.T, x *df180Site, k *rootKind, id string) []uint64 {
	t.Helper()
	g, err := x.s.rootGenerations(k, id)
	mustOK(t, err)
	return g
}

// A pool's copies stay at their members against the members' own retention and deletion; that pool's forget, or
// deleting its catalog at the member, gives them back to the member's life; a second pool keeps what it records.
func TestDF229Custody(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 1))
	a, b, c := df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	p := df180Pool(t, 2, a, b)
	vol := df179Volume(t, a.s, 2<<20)
	for range 3 {
		df179WriteVolume(t, a.s, vol, rng)
		_, err := p.put(a.cfg, "volume:"+vol, false)
		mustOK(t, err)
	}
	w := df150New(t, a.s)
	var tree string
	for i := range 3 {
		df150Put(t, w, "f", df150Bytes(rng, 50_000+i))
		r := df150Commit(t, w)
		tree = r.Tree
		if i < 2 {
			_, err := p.put(a.cfg, "tree:"+tree, false)
			mustOK(t, err)
		}
	}
	mustOK(t, a.s.CreateBucket("objs"))
	_, err := a.s.PutObject("objs", "k", df150Bytes(rng, 100_000), "", nil)
	mustOK(t, err)
	snap := df140Snap(t, a.s, "objs")
	_, err = p.put(a.cfg, "snapshot:"+snap, false)
	mustOK(t, err)
	df180Whole(t, p, 6)
	vgens := df229Gens(t, a, volumeKind, vol)
	if len(vgens) != 4 {
		t.Fatalf("volume generations %v", vgens)
	}

	// Retention passes over what the pool keeps, and takes the rest: the empty first generation, the tree's unpooled head stays as head.
	for _, x := range []*df180Site{a, b} {
		_, err := x.s.VolumeRetain(vol, 1)
		mustOK(t, err)
		_, err = x.s.FileTreeRetain(tree, 1)
		mustOK(t, err)
	}
	if g := df229Gens(t, a, volumeKind, vol); !slices.Equal(g, vgens[1:]) {
		t.Errorf("a's volume after retention: %v, want %v", g, vgens[1:])
	}
	if g := df229Gens(t, b, volumeKind, vol); !slices.Equal(g, vgens[1:]) {
		t.Errorf("b's volume after retention: %v, want %v", g, vgens[1:])
	}
	if g := df229Gens(t, a, fileTreeKind, tree); len(g) != 3 {
		t.Errorf("a's tree after retention: %v", g)
	}
	df180Whole(t, p, 6)
	// Deletion refuses, and says by whom.
	for _, err := range []error{a.s.VolumeDeleteGeneration(vol, vgens[1]), a.s.VolumeDelete(vol), b.s.FileTreeDelete(tree), b.s.deleteSnapshot(snap)} {
		if !errors.Is(err, errVolumeBusy) && !errors.Is(err, errSnapshotBusy) || !strings.Contains(err.Error(), "kept by pool test ("+p.cat.ID+")") {
			t.Errorf("deletion of a kept root: %v", err)
		}
	}
	resp, _, err := b.cfg.signAndDo(t.Context(), http.MethodDelete, zeros3SnapshotDeletePath+"?id="+snap, nil, nil)
	if err != nil || resp.StatusCode != http.StatusConflict {
		t.Errorf("DELETE of a kept snapshot: %v %v", resp, err)
	}
	// look tells custody to the pool that asks.
	var parts []PoolPart
	for _, l := range p.cat.Lineages {
		for _, r := range l.Roots {
			parts = append(parts, r.Parts...)
		}
	}
	res, err := poolAsk(b.cfg, PoolRequest{Op: "look", Parts: parts, Pool: p.cat.ID})
	if err != nil || len(res.Kept) != len(parts) || slices.Contains(res.Kept, false) {
		t.Fatalf("look: %+v %v", res, err)
	}
	if res, err := poolAsk(b.cfg, PoolRequest{Op: "look", Parts: parts}); err != nil || res.Kept != nil {
		t.Fatalf("look without a pool: %+v %v", res, err)
	}

	// A second pool, of b and c, keeps the newest volume generation too.
	q := df180Pool(t, 2, b, c)
	_, err = q.put(a.cfg, volKeyOfName("volume", vol, vgens[3]), false)
	mustOK(t, err)
	// The first pool forgets the volume: what only it kept goes, b keeps the newest for the second pool.
	mustOK(t, p.forget("volume:"+vol))
	if g := df229Gens(t, b, volumeKind, vol); !slices.Equal(g, vgens[3:]) {
		t.Errorf("b's volume after the first pool forgot it: %v, want %v", g, vgens[3:])
	}
	if !slices.ContainsFunc(p.notes, func(n string) bool { return strings.Contains(n, "for another pool") }) {
		t.Errorf("notes: %q", p.notes)
	}
	df180Whole(t, q, 1)
	if err := b.s.VolumeDelete(vol); !errors.Is(err, errVolumeBusy) || !strings.Contains(err.Error(), q.cat.ID) {
		t.Errorf("the second pool's hold: %v", err)
	}
	// a had the volume before the pool: its generations stay, and its retention now takes them.
	n, err := a.s.VolumeRetain(vol, 1)
	if err != nil || n != 2 {
		t.Errorf("a's retention after the forget: %d %v", n, err)
	}
	// Deleting the catalog at the member releases its holds there.
	resp, _, err = b.cfg.signAndDo(t.Context(), http.MethodDelete, poolKey(q.cat.ID), nil, nil)
	if err != nil || resp.StatusCode/100 != 2 {
		t.Fatalf("delete catalog: %v %v", resp, err)
	}
	mustOK(t, b.s.VolumeDelete(vol))
	if st, err := q.status(false); !errors.Is(err, errPoolShort) || len(st.Short) != 1 {
		t.Errorf("status after the catalog was deleted at b: %+v %v", st, err)
	}
	// A drop by an older client counts no hold.
	if res, err := poolAsk(a.cfg, PoolRequest{Op: "drop", Parts: []PoolPart{p.cat.Lineages[0].Roots[0].Parts[0]}}); err != nil || res.States[0] != "dropped" && res.States[0] != "head" {
		t.Errorf("drop without a pool: %+v %v", res, err)
	}
}

func volKeyOfName(kind, id string, gen uint64) string { return kind + ":" + volKeyOf(id, gen) }
