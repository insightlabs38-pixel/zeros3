package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// df183Nodes are the digests of a snapshot's catalog, the root of the tree first.
func df183Nodes(t *testing.T, s *Store, id string) (out [][32]byte) {
	t.Helper()
	c, err := s.snapCatalogAt(id)
	mustOK(t, err)
	if c == nil {
		t.Fatal("the snapshot is not a catalog")
	}
	l, err := s.poolNodes(nil, c.tree, map[[32]byte]bool{})
	mustOK(t, err)
	for _, x := range l {
		out = append(out, x.sha)
	}
	return out
}

// A catalog goes by its nodes, and many new manifests as edits of the older ones (DF181 and DF182 together); few go whole. If the
// edits are refused, everything still arrives. No hold stays at the source.
func TestDF183CatalogTransfer(t *testing.T) {
	rng := rand.New(rand.NewPCG(183, 1))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	mustOK(t, a.CreateBucket("b"))
	content := map[string][]byte{}
	for i := range 300 {
		content[fmt.Sprintf("d%d/%04d", i%7, i)] = df150Bytes(rng, 100+rng.IntN(900))
	}
	write := func(n int) {
		for k, v := range content {
			if n--; n < 0 {
				return
			}
			_, err := a.PutObject("b", k, v, "text/x", map[string]string{"k": k})
			mustOK(t, err)
		}
	}
	send := func(id string) RootTransferResult {
		t.Helper()
		p.up = 0
		res, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Workers: 2})
		mustOK(t, err)
		if res.Status != "imported" || !res.Catalog {
			t.Fatalf("%+v", res)
		}
		df181Same(t, a, b, id)
		if !bytes.Equal(df182Raw(t, a, id), df182Raw(t, b, id)) {
			t.Fatal("another catalog")
		}
		a.rootHolds.mu.Lock()
		defer a.rootHolds.mu.Unlock()
		if len(a.rootHolds.m) != 0 {
			t.Fatalf("%d holds stay at the source", len(a.rootHolds.m))
		}
		return res
	}
	write(300)
	s0 := df140Snap(t, a, "b")
	first := send(s0)
	whole := p.up
	if first.Since != "" || first.Manifests != 300 {
		t.Fatalf("%+v", first)
	}
	write(300) // the same content under new manifests
	r := send(df140Snap(t, a, "b"))
	if r.Since != s0 || r.Manifests != 300 || p.up*2 > whole-first.Bytes {
		t.Fatalf("%+v: %d bytes up, at first %d with %d of content", r, p.up, whole, first.Bytes)
	}
	write(9)
	if r = send(df140Snap(t, a, "b")); r.Since != "" || r.Manifests != 9 || r.Bytes > 9*3*2048 { // no content, nodes only
		t.Fatalf("%+v", r)
	}
	write(300)
	refused := false
	id := df140Snap(t, a, "b")
	defer func(n int) { snapEditsMin = n }(snapEditsMin)
	snapEditsMin = 1
	mustOK(t, a.deleteSnapshot(s0)) // the older snapshots in between remain
	p.block = func(r *http.Request) bool {
		hit := strings.Contains(r.RequestURI, "import=manifests&since")
		refused = refused || hit
		return hit
	}
	if r = send(id); r.Since != "" || !refused || r.Manifests < 300 {
		t.Fatalf("%+v (refused %v)", r, refused)
	}
	p.block = nil
	df145Verify(t, b)
}

// A check and a pool's verification read the nodes of a catalog from storage; with since, only new ones. A damaged node is
// reported as damage and comes back from the source, although the rows below it cannot be read.
func TestDF183CatalogNodesAreProved(t *testing.T) {
	rng := rand.New(rand.NewPCG(183, 2))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	mustOK(t, a.CreateBucket("b"))
	for i := range 600 {
		_, err := a.PutObject("b", fmt.Sprintf("k%04d", i), df150Bytes(rng, 60), "", nil)
		mustOK(t, err)
	}
	move := func() string {
		id := df140Snap(t, a, "b")
		_, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Workers: 2})
		mustOK(t, err)
		return id
	}
	one := move()
	_, err := a.PutObject("b", "k0300", []byte("other"), "", nil)
	mustOK(t, err)
	two := move()
	root, since := archiveRoot{Kind: "snapshot", ID: two}, archiveRoot{Kind: "snapshot", ID: one}
	nodes, old := df183Nodes(t, b, two), map[[32]byte]bool{}
	for _, x := range df183Nodes(t, b, one) {
		old[x] = true
	}
	all, some := df181Check(t, b, root, archiveRoot{}), df181Check(t, b, root, since)
	if all.Damage != 0 || all.Nodes != int64(len(nodes)+600) || some.Damage != 0 || some.Nodes >= int64(len(nodes)) || some.Commitment != all.Commitment {
		t.Fatalf("%d nodes: %+v %+v", len(nodes), all, some)
	}
	part := []PoolPart{{Kind: "snapshot", ID: two, Commitment: all.Commitment}}
	verify := func() PoolReply {
		t.Helper()
		res, err := b.PoolAnswer(PoolRequest{Version: poolVersion, Op: "verify", Parts: part})
		mustOK(t, err)
		return res
	}
	if r := verify(); r.Damage != "" {
		t.Fatalf("%+v", r)
	}
	for _, sum := range [][32]byte{nodes[0], nodes[len(nodes)-1]} { // the top and a leaf; decoded copies are still in memory
		df181Damage(t, b, sum)
		if r := verify(); !strings.Contains(r.Damage, hex.EncodeToString(sum[:])) {
			t.Errorf("the pool's verification does not see node %x: %+v", sum[:4], r)
		}
		r := df181Check(t, b, root, archiveRoot{})
		if r.Damage != 1 || len(r.Damaged) != 1 || r.Damaged[0].SHA256 != hex.EncodeToString(sum[:]) || r.Commitment != "" {
			t.Fatalf("node %x: %+v", sum[:4], r)
		}
		if !old[sum] && df181Check(t, b, root, since).Damage != 1 {
			t.Error("a check since the older snapshot misses a new node")
		}
		n, err := mendRoot(context.Background(), p.ca, p.cb, r)
		if err != nil || n != 1 {
			t.Fatalf("mended %d: %v", n, err)
		}
		if r = df181Check(t, b, root, archiveRoot{}); r.Damage != 0 || r.Commitment != all.Commitment {
			t.Fatalf("after mending: %+v", r)
		}
	}
	df181Same(t, a, b, two)
}

// The whole group in one life. A served store has a scope with a catalog, a volume and a tree in a capture series, a replica at a
// second server and a pool over both. It moves to another directory under writers, without a change of address. Series, replica
// and pool go on from where they were. A node damaged at the replica is mended. Then the moved store is deleted, and
// captures and pool give everything back from the other server alone.
func TestDF183GroupLifecycle(t *testing.T) {
	rng := rand.New(rand.NewPCG(183, 3))
	dirA := filepath.Join(t.TempDir(), "A")
	f, ca, stop := df183Serve(t, dirA)
	b := df163Open(t, t.TempDir())
	serve := func(s *Store) syncClientConfig { // members of a pool share credentials
		ts := httptest.NewServer(NewServer(s, ca.Creds, ca.Region))
		t.Cleanup(ts.Close)
		c := ca
		c.Endpoint = ts.URL
		return c
	}
	cb := serve(b)
	store := func() *Store { return f.cur.Load().store }
	x := df180App(t, store(), rng)
	for i := range 80 {
		_, err := store().PutObject("b", fmt.Sprintf("app/more/%03d", i), df150Bytes(rng, 300+i*40), "", nil)
		mustOK(t, err)
	}
	series := df179Take(t, store(), "", x.members...).Series
	record := filepath.Join(t.TempDir(), "record")
	replicate := func(sent int, mend bool) ReplicaUpdated {
		t.Helper()
		r, err := updateReplica(replicaConfig{Source: ca, Dest: cb, Series: series, Workers: 2, Verify: "new", Record: record, Mend: mend})
		if err != nil || r.Status.State != "current" || len(r.Sent) != sent {
			t.Fatalf("replica: %+v %v", r, err)
		}
		return r
	}
	replicate(1, false)
	pool := &poolClient{base: ca, workers: 2}
	mustOK(t, pool.create("test", 2, poolSlack, []PoolMember{{Name: "a", Endpoint: ca.Endpoint, Domain: "a"}, {Name: "b", Endpoint: cb.Endpoint, Domain: "b"}}, true))
	put := func(gen int) {
		t.Helper()
		p := &poolClient{base: ca, workers: 2}
		mustOK(t, p.open(ca.Endpoint, ""))
		_, err := p.put(ca, fmt.Sprintf("capture:%s@%d", series, gen), false)
		mustOK(t, err)
		df180Whole(t, p, gen)
	}
	put(1)
	id := store().formatSnapshot().StoreID

	done, wrote := make(chan struct{}), make(chan int)
	go func() {
		n := 0
		defer func() { wrote <- n }()
		for ; ; n++ {
			select {
			case <-done:
				return
			default:
			}
			if _, err := df183Do(ca, "PUT", fmt.Sprintf("live/%04d", n), fmt.Appendf(nil, "line %d", n)); err != nil {
				t.Errorf("write %d: %v", n, err)
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	dirD := filepath.Join(t.TempDir(), "D")
	rep, err := HandoffMoveLive(context.Background(), ca, dirA, dirD, handoffDrainWait, nil)
	mustOK(t, err)
	time.Sleep(20 * time.Millisecond)
	close(done)
	n := <-wrote
	if s := store(); s.root != rep.Dest || s.formatSnapshot().StoreID != id || n == 0 {
		t.Fatalf("%d writes, served from %s", n, s.root)
	}
	f.retired.Wait()
	mustOK(t, os.RemoveAll(dirA))
	for i := range n {
		df183Get(t, ca, fmt.Sprintf("live/%04d", i), fmt.Appendf(nil, "line %d", i))
	}

	// All identities went along: nothing that was proven or placed is sent again.
	replicate(0, false)
	x.s = store()
	x.step(t, rng)
	second := df179Take(t, store(), series)
	replicate(1, false)
	put(2)
	var snap CaptureMember
	for _, m := range second.Members {
		if m.Kind == "snapshot" && m.Bucket == "b" {
			if c, _ := b.snapCatalogAt(m.ID); c != nil {
				snap = m
			}
		}
	}
	if snap.ID == "" {
		t.Fatal("no member of the capture is a catalog at the replica")
	}
	df181Damage(t, b, df183Nodes(t, b, snap.ID)[0])
	r, err := updateReplica(replicaConfig{Source: ca, Dest: cb, Series: series, Workers: 2, Verify: "full", Record: record, Mend: true})
	if err != nil || r.Status.State != "current" || len(r.Checked) == 0 {
		t.Fatalf("%+v %v", r, err)
	}
	if c := df181Check(t, b, archiveRoot{Kind: "snapshot", ID: snap.ID}, archiveRoot{}); c.Damage != 0 || c.Commitment != snap.Commitment {
		t.Fatalf("%+v", c)
	}
	want := map[string][]byte{}
	v, err := store().SnapshotOpenView(snap.ID)
	mustOK(t, err)
	for i := range v.d.Entries {
		if k := v.d.Entries[i].Key; strings.HasPrefix(k, "app/more/") {
			want[k], err = df183Entry(v, i)
			mustOK(t, err)
		}
	}
	v.Close()
	stop()
	mustOK(t, os.RemoveAll(dirD))

	// Only the second server is left. The pool gives everything to an empty store.
	c := df163Open(t, t.TempDir())
	cc := serve(c)
	p := &poolClient{base: cb, workers: 2}
	mustOK(t, p.open(cb.Endpoint, ""))
	_, err = p.get(cc, nil)
	mustOK(t, err)
	for _, s := range []*Store{b, c} {
		v, err := s.SnapshotOpenView(snap.ID)
		mustOK(t, err)
		got := 0
		for i := range v.d.Entries {
			if w, ok := want[v.d.Entries[i].Key]; ok {
				have, err := df183Entry(v, i)
				if err != nil || !bytes.Equal(have, w) {
					t.Fatalf("%s: %v", v.d.Entries[i].Key, err)
				}
				got++
			}
		}
		v.Close()
		if got != len(want) || got < 80 {
			t.Fatalf("%d of %d objects", got, len(want))
		}
		for gen := uint64(1); gen <= 2; gen++ {
			info, err := s.CaptureAt(series, gen, true)
			if err != nil || len(info.Missing) != 0 {
				t.Fatalf("capture %d: %+v %v", gen, info, err)
			}
		}
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("%+v %v", res, err)
		}
	}
}

func df183Entry(v *SnapshotView, i int) ([]byte, error) {
	f, err := v.open(&v.d.Entries[i])
	if err != nil {
		return nil, err
	}
	b := make([]byte, f.Size)
	if f.Size == 0 {
		return b, nil
	}
	_, err = f.ReadAt(b, 0)
	return b, err
}
