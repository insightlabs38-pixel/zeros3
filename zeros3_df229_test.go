package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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
	if dead == p.cat.Home {
		dead = p.cat.Lineages[0].Members[1]
	}
	for _, y := range []*df180Site{a, b, c} {
		if y.name == dead {
			y.set(true, nil)
		}
	}
	id := p.cat.ID
	p = &poolClient{base: a.cfg, workers: 3}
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

// A grant reads what the roots it names need, at the store it names, until it expires; every other request is refused.
func TestDF229Grants(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 3))
	a, b := df180Serve(t, "a"), df180Serve(t, "b")
	vol, other := df179Volume(t, a.s, 2<<20), df179Volume(t, a.s, 2<<20)
	df179WriteVolume(t, a.s, vol, rng)
	df179WriteVolume(t, a.s, other, rng)
	mustOK(t, a.s.CreateBucket("objs"))
	_, err := a.s.PutObject("objs", "k", df150Bytes(rng, 100_000), "", nil)
	mustOK(t, err)
	snap := df140Snap(t, a.s, "objs")
	_, err = a.s.PutObject("objs", "k", df150Bytes(rng, 90_000), "", nil)
	mustOK(t, err)
	snap2 := df140Snap(t, a.s, "objs")
	part := func(name string) PoolPart {
		r, _, _, err := poolRootAt(a.cfg, name)
		mustOK(t, err)
		return r.Parts[0]
	}
	pv, po, ps, ps2 := part("volume:"+vol), part("volume:"+other), part("snapshot:"+snap), part("snapshot:"+snap2)
	id := func(x *df180Site) string { return x.s.formatSnapshot().StoreID }
	chunks := func(p PoolPart) []syncChunkDescriptor {
		l, err := a.s.poolNeeds(&p, nil)
		mustOK(t, err)
		var out []syncChunkDescriptor
		for _, c := range l {
			out = append(out, syncChunkDescriptor{hex.EncodeToString(c.sha[:]), int64(c.length)})
		}
		return out
	}
	mine, theirs := chunks(pv), chunks(po)
	grant := func(src string, ttl time.Duration, parts, bases []PoolPart) syncClientConfig {
		t.Helper()
		cr, err := mintPoolGrant(a.cfg, src, id(b), parts, bases, ttl)
		mustOK(t, err)
		cfg := a.cfg
		cfg.Creds = cr
		return cfg
	}
	g := grant(id(a), time.Hour, []PoolPart{pv, ps2}, []PoolPart{ps})
	ask := func(cfg syncClientConfig, method, path string, body []byte) (int, string) {
		t.Helper()
		resp, data, err := cfg.signAndDo(t.Context(), method, path, body, nil)
		mustOK(t, err)
		return resp.StatusCode, string(data)
	}
	fetch := func(want []syncChunkDescriptor) []byte {
		b, err := encodeBulkDescriptors(bulkKindFetch, want)
		mustOK(t, err)
		return b
	}
	q := func(kv ...string) string {
		v := url.Values{}
		for i := 0; i < len(kv); i += 2 {
			v.Set(kv[i], kv[i+1])
		}
		return "?" + v.Encode()
	}
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, zeros3SyncInfoPath},
		{http.MethodGet, zeros3RootPath + q("volume", vol, "generation", fmt.Sprint(pv.Generation))},
		{http.MethodGet, zeros3RootPath + q("volume", vol, "generation", fmt.Sprint(pv.Generation), "hold", newUUIDv7())},
		{http.MethodGet, zeros3SyncChunksPrefix + mine[0].SHA256},
		{http.MethodPost, zeros3BulkFetchPath},
		{http.MethodGet, zeros3RootSnapPath + q("snapshot", snap2, "hold", newUUIDv7())},
		{http.MethodGet, zeros3RootSnapPath + q("snapshot", snap2, "since", snap)},
	} {
		var body []byte
		if c.path == zeros3BulkFetchPath {
			body = fetch(mine[:min(3, len(mine))])
		}
		if code, data := ask(g, c.method, c.path, body); code != http.StatusOK {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, data)
		}
	}
	for _, c := range []struct {
		method, path string
		body         []byte
	}{
		{http.MethodGet, "/", nil},
		{http.MethodGet, "/objs/k", nil},
		{http.MethodPut, "/objs/x", []byte("x")},
		{http.MethodDelete, "/objs/k", nil},
		{http.MethodGet, zeros3RootPath + q("volume", other), nil},
		{http.MethodGet, zeros3RootPath + q("volume", vol, "tree", vol), nil},
		{http.MethodPost, zeros3RootPath + q("volume", vol), []byte("{}")},
		{http.MethodDelete, zeros3RootPath + q("volume", vol), nil},
		{http.MethodGet, zeros3SyncChunksPrefix + theirs[len(theirs)-1].SHA256, nil},
		{http.MethodPost, zeros3BulkFetchPath, fetch(append(mine[:1:1], theirs[len(theirs)-1]))},
		{http.MethodGet, zeros3RootSnapPath + q("snapshot", snap), nil},
		{http.MethodGet, zeros3RootSnapPath + q("snapshot", snap2, "since", newUUIDv7()), nil},
		{http.MethodPost, zeros3RootSnapPath + q("import", "snapshot"), []byte("x")},
		{http.MethodPost, zeros3PoolPath, []byte(`{"version":1,"op":"report"}`)},
		{http.MethodGet, zeros3SnapshotListPath, nil},
		{http.MethodGet, zeros3OwnerPrefix + "o/" + zeros3SyncInfoPath[1:], nil},
	} {
		if code, data := ask(g, c.method, c.path, c.body); code != http.StatusForbidden || !strings.Contains(data, "AccessDenied") {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, data)
		}
	}
	// Grants that the store does not take.
	tampered := g
	tampered.Creds.AccessKeyID = poolGrantPrefix + "x" + g.Creds.AccessKeyID[len(poolGrantPrefix)+1:]
	wrong := g
	wrong.Creds.SecretAccessKey = poolGrantSecret("not the secret", g.Creds.AccessKeyID)
	for name, cfg := range map[string]syncClientConfig{
		"expired":     grant(id(a), -time.Minute, []PoolPart{pv}, nil),
		"too long":    grant(id(a), 30*time.Hour, []PoolPart{pv}, nil),
		"other store": grant(id(b), time.Hour, []PoolPart{pv}, nil),
		"tampered":    tampered,
		"wrong key":   wrong,
	} {
		if code, data := ask(cfg, http.MethodGet, zeros3SyncInfoPath, nil); code != http.StatusForbidden {
			t.Errorf("%s: %d %s", name, code, data)
		}
	}
	u, err := GeneratePresignedURL(g.Creds, g.Region, PresignRequest{Method: http.MethodGet, Endpoint: a.cfg.Endpoint, Bucket: "objs", Key: "k", Expires: time.Minute}, time.Now())
	mustOK(t, err)
	if resp, err := http.Get(u); err != nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("a URL signed with a grant: %v %v", resp, err)
	}
}

// A receipt counts copies that are there, kept for the pool and proven within its age, in distinct domains.
func TestDF229Receipt(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 4))
	src, a, b, c := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	p := df180Pool(t, 2, a, b, c)
	vol := df179Volume(t, src.s, 2<<20)
	df179WriteVolume(t, src.s, vol, rng)
	r, err := p.put(src.cfg, "volume:"+vol, false)
	mustOK(t, err)
	name := r.Root
	rule := PoolRule{SameDevice: true}
	rc, err := p.eligible(name, rule)
	mustOK(t, err)
	if !rc.Eligible || rc.Counted != 2 || len(rc.Copies) != 2 {
		t.Fatalf("%+v", rc)
	}
	// The digest is of the receipt without it.
	sum := rc.SHA256
	rc.SHA256 = ""
	j, _ := json.Marshal(rc)
	if h := sha256.Sum256(j); hex.EncodeToString(h[:]) != sum {
		t.Errorf("the receipt's digest")
	}
	// On one device, copies count once unless the rule says so.
	if rc, err := p.eligible(name, PoolRule{}); err != nil || rc.Eligible || rc.Counted != 1 {
		t.Errorf("one device: %+v %v", rc, err)
	}
	// An old proof does not count; a deep one is now.
	mustOK(t, p.change(func(c *PoolCatalog) error {
		for i := range c.Lineages[0].Roots[0].Copies {
			c.Lineages[0].Roots[0].Copies[i].Verified = time.Now().Add(-3 * time.Hour)
		}
		return nil
	}))
	if rc, err := p.eligible(name, PoolRule{SameDevice: true, MaxAge: time.Hour}); err != nil || rc.Eligible || rc.Counted != 0 {
		t.Errorf("old proofs: %+v %v", rc, err)
	}
	if rc, err := p.eligible(name, PoolRule{SameDevice: true, MaxAge: time.Hour, Deep: true}); err != nil || !rc.Eligible {
		t.Errorf("deep: %+v %v", rc, err)
	}
	// A member that no longer keeps it, and then no longer has it.
	held := map[string]*df180Site{"a": a, "b": b, "c": c}[rc.Copies[0].Member]
	resp, _, err := held.cfg.signAndDo(t.Context(), http.MethodDelete, poolKey(p.cat.ID), nil, nil)
	if err != nil || resp.StatusCode/100 != 2 {
		t.Fatal(resp, err)
	}
	rc, err = p.eligible(name, rule)
	if err != nil || rc.Eligible || rc.Copies[0].Kept || !rc.Copies[0].Present || rc.Counted != 1 {
		t.Errorf("not kept: %+v %v", rc, err)
	}
	mustOK(t, held.s.VolumeDelete(vol))
	if rc, err := p.eligible(name, PoolRule{Copies: 1, SameDevice: true}); err != nil || !rc.Eligible || rc.Copies[0].Present {
		t.Errorf("gone at one, one asked for: %+v %v", rc, err)
	}
	if _, err := p.eligible("volume:"+newUUIDv7()+"@1", rule); err == nil {
		t.Errorf("a root the pool does not know")
	}
}

// A fetch cut at the holder fails as a whole and leaves no verified copy; the next put finishes it, sending at most what had not come.
func TestDF229Interrupted(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 5))
	src, a, b := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b")
	p := df180Pool(t, 2, a, b)
	vol := df179Volume(t, src.s, 8<<20)
	for range 2 {
		df179WriteVolume(t, src.s, vol, rng)
	}
	var mu sync.Mutex
	n := 0
	// The holder answers one request for chunks, of whichever member, then fails. Each of the two members needs two: with two answered, one that had
	// both before the other asked was whole, and rightly verified.
	cut := func(r *http.Request) bool {
		mu.Lock()
		defer mu.Unlock()
		if strings.HasPrefix(r.URL.Path, zeros3BulkPathPrefix) || strings.HasPrefix(r.URL.Path, zeros3SyncChunksPrefix) {
			n++
			return n > 1
		}
		return false
	}
	src.set(false, cut)
	if _, err := p.put(src.cfg, "volume:"+vol, false); err == nil {
		t.Fatal("a put whose fetches were cut")
	}
	for _, l := range p.cat.Lineages {
		for _, r := range l.Roots {
			for _, c := range r.Copies {
				if !c.Verified.IsZero() {
					t.Errorf("%s is verified at %s", r.Name, c.Member)
				}
			}
		}
	}
	src.set(false, nil)
	p = df180Open(t, a)
	r, err := p.put(src.cfg, "volume:"+vol, false)
	mustOK(t, err)
	for _, m := range r.Moved {
		if !m.Direct || m.Bytes > r.Bytes {
			t.Errorf("%+v of %d", m, r.Bytes)
		}
	}
	df180Whole(t, p, 1)
}

// Grants and requests of every shape: nothing panics, and nothing but the reads of a transfer is admitted.
func FuzzDF229Grant(f *testing.F) {
	s, err := openStoreWith(f.TempDir(), true, true, true)
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { s.Close() })
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	srv := NewServer(s, creds, "us-east-1")
	id := s.formatSnapshot().StoreID
	part := PoolPart{Kind: "volume", ID: newUUIDv7(), Generation: 2, Commitment: strings.Repeat("ab", 32)}
	cr, err := mintPoolGrant(syncClientConfig{Creds: creds}, id, id, []PoolPart{part}, nil, time.Hour)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(cr.AccessKeyID, "GET", zeros3RootPath, "volume="+part.ID)
	f.Add(cr.AccessKeyID, "POST", zeros3RootSnapPath, "manifests=x&since=y")
	f.Add("ZG1e30", "DELETE", "/b/k", "")
	f.Fuzz(func(t *testing.T, key, method, path, query string) {
		g, err := srv.poolGrantOf(key)
		if err != nil {
			if g != nil {
				t.Fatal("a refused grant with claims")
			}
			g, _ = srv.poolGrantOf(cr.AccessKeyID)
		}
		r, err := http.NewRequest(method, "http://h"+path, strings.NewReader("x"))
		if err != nil {
			return
		}
		if srv.poolGrantAdmits(r, path, query, g) == nil {
			ok := path == zeros3SyncInfoPath || path == zeros3RootPath || path == zeros3RootSnapPath ||
				strings.HasPrefix(path, zeros3SyncChunksPrefix) || path == zeros3BulkFetchPath
			if !ok || method == http.MethodPut || method == http.MethodPost && path == zeros3RootPath {
				t.Fatalf("admitted %s %s?%s", method, path, query)
			}
		}
	})
}

// Retention at both members runs all the time while new generations are put and old ones forgotten: no generation that the
// pool still records goes, and what it forgot goes when retention next runs.
func TestDF229CustodyRace(t *testing.T) {
	rng := rand.New(rand.NewPCG(229, 6))
	src, a, b := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b")
	p := df180Pool(t, 2, a, b)
	vol := df179Volume(t, src.s, 2<<20)
	var stop atomic.Bool
	var wg sync.WaitGroup
	for _, x := range []*df180Site{a, b} {
		wg.Go(func() {
			for !stop.Load() {
				if _, err := x.s.VolumeRetain(vol, 1); err != nil && !errors.Is(err, errNoSuchVolume) {
					t.Error(err)
					return
				}
			}
		})
	}
	var names []string
	for i := range 6 {
		df179WriteVolume(t, src.s, vol, rng)
		r, err := p.put(src.cfg, "volume:"+vol, false)
		mustOK(t, err)
		names = append(names, r.Root)
		if i >= 2 {
			mustOK(t, p.forget(names[i-2]))
		}
		df180Whole(t, p, min(i+1, 2))
	}
	stop.Store(true)
	wg.Wait()
	for _, x := range []*df180Site{a, b} {
		_, err := x.s.VolumeRetain(vol, 1)
		mustOK(t, err)
		if g := df229Gens(t, x, volumeKind, vol); len(g) != 2 {
			t.Errorf("%s keeps %v", x.name, g)
		}
	}
	df180Whole(t, p, 2)
}
