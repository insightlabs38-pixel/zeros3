package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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

// df229Count counts the bytes that pass a client, both ways.
type df229Count struct {
	mu   sync.Mutex
	n    int64
	reqs int
}

func (c *df229Count) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.reqs++
	if r.ContentLength > 0 {
		c.n += r.ContentLength
	}
	c.mu.Unlock()
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		resp.Body = &df229Body{ReadCloser: resp.Body, c: c}
	}
	return resp, err
}

type df229Body struct {
	io.ReadCloser
	c *df229Count
}

func (b *df229Body) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.c.mu.Lock()
	b.c.n += int64(n)
	b.c.mu.Unlock()
	return n, err
}

func (c *df229Count) take() (n int64, reqs int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, reqs, c.n, c.reqs = c.n, c.reqs, 0, 0
	return n, reqs
}

func df229Client(p *poolClient, src *syncClientConfig) *df229Count {
	c := &df229Count{}
	p.base.HTTPClient = &http.Client{Transport: c}
	if src != nil {
		src.HTTPClient = p.base.HTTPClient
	}
	return c
}

// Members fetch from holders by grants: what a pool puts, gets back and repairs passes the client as requests and answers about
// the roots, not their bytes, and every root comes back equal. With -via-client the bytes pass twice, as before.
func TestDF229Direct(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 2))
	src, a, b, c := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	x := df180App(t, src.s, rng)
	var names []string
	series := ""
	for range 2 {
		r := df179Take(t, src.s, series, x.members...)
		series = r.Series
		names = append(names, fmt.Sprintf("capture:%s@%d", series, r.Generation))
		x.step(t, rng)
	}
	vol := df179Volume(t, src.s, 4<<20)
	df179WriteVolume(t, src.s, vol, rng)
	names = append(names, "volume:"+vol)
	put := func(p *poolClient, from syncClientConfig) (bytes int64, sent int64, direct int) {
		t.Helper()
		for _, n := range names {
			r, err := p.put(from, n, false)
			mustOK(t, err)
			bytes += r.Bytes
			for _, m := range r.Moved {
				if sent += m.Bytes; m.Direct {
					direct++
				}
			}
		}
		return
	}
	p := df180Pool(t, 2, a, b, c)
	from := src.cfg
	cnt := df229Client(p, &from)
	size, sent, direct := put(p, from)
	through, reqs := cnt.take()
	df180Whole(t, p, len(names))
	t.Logf("direct: %d bytes of roots, %d sent, %d copies fetched; %d bytes through the client in %d requests", size, sent, direct, through, reqs)
	if direct != 2*len(names) || through > sent/10 {
		t.Errorf("direct: %d of %d copies fetched by their members, %d of %d bytes through the client", direct, 2*len(names), through, sent)
	}

	// The same through the client, into another pool of other stores.
	q := df180Pool(t, 2, df180Serve(t, "d"), df180Serve(t, "e"), df180Serve(t, "f"))
	q.viaClient = true
	cnt = df229Client(q, &from)
	_, sent2, direct2 := put(q, from)
	through2, _ := cnt.take()
	t.Logf("via the client: %d sent, %d bytes through the client", sent2, through2)
	if direct2 != 0 || through2 < sent2 {
		t.Errorf("via the client: %d fetched, %d of %d bytes", direct2, through2, sent2)
	}

	// The source goes; a member is lost; repair fetches from the other holder, and a fresh store gets everything, all directly.
	src.set(true, nil)
	dead := p.cat.Lineages[0].Members[0]
	for _, y := range []*df180Site{a, b, c} {
		if y.name == dead {
			y.set(true, nil)
		}
	}
	id := p.cat.ID
	p = &poolClient{base: map[string]*df180Site{"a": b, "b": c, "c": a}[dead].cfg, workers: 3}
	cnt = df229Client(p, nil)
	mustOK(t, p.open(p.base.Endpoint, id))
	mustOK(t, p.change(func(c *PoolCatalog) error { c.member(dead).State = "lost"; return nil }))
	moved, err := p.repair(nil)
	mustOK(t, err)
	if len(moved) == 0 || slices.ContainsFunc(moved, func(m PoolMoved) bool { return !m.Direct }) {
		t.Errorf("repair: %+v", moved)
	}
	df180Whole(t, p, len(names))
	fresh := df180Serve(t, "fresh")
	got, err := p.get(fresh.cfg, nil)
	mustOK(t, err)
	if through, _ := cnt.take(); len(got) != len(names) || slices.ContainsFunc(got, func(m PoolMoved) bool { return !m.Direct }) || through > sent/10 {
		t.Errorf("get: %d bytes through the client; %+v", through, got)
	}
	df145Verify(t, fresh.s)
	for _, name := range names[:2] {
		_, id, _ := strings.Cut(name, ":")
		s, gen, err := captureArg(id)
		mustOK(t, err)
		w, g := filepath.Join(t.TempDir(), "w"), filepath.Join(t.TempDir(), "g")
		_, err = src.s.CaptureRestore(s, gen, w, nil, false)
		mustOK(t, err)
		_, err = fresh.s.CaptureRestore(s, gen, g, nil, false)
		mustOK(t, err)
		if !equalMaps(df179Dir(t, w), df179Dir(t, g)) {
			t.Fatalf("%s came back differently", name)
		}
	}
}
