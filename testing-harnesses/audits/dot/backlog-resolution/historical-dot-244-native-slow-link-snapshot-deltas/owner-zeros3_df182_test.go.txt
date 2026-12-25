package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// DF182: snapshots as catalogs. The oracles are a model of every scope kept beside the store, a decoder of roots and nodes
// written from the documented layout (df182Closure), and full scans.

// df182Small makes catalogs of small scopes with small nodes.
func df182Small(t testing.TB) {
	a, b, c, d, e := snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys
	snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys = 4, 100, 500, 2000, 64
	t.Cleanup(func() { snapCatMin, snapNodeMin, snapNodeTarget, snapNodeMax, snapScopeKeys = a, b, c, d, e })
}

// df182Raw returns the stored bytes of a snapshot if they are a catalog's.
func df182Raw(t testing.TB, s *Store, id string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.root, "snapshots", id+".snap"))
	mustOKTB(t, err)
	if string(b[:4]) != "ZSCR" {
		return nil
	}
	return b
}

// df182Digests are the root's and the map's digest of a catalog, empty for another form.
func df182Digests(t testing.TB, s *Store, id string) (commitment, content string) {
	t.Helper()
	b := df182Raw(t, s, id)
	if b == nil {
		return "", ""
	}
	sum := sha256Sum(b)
	return hex.EncodeToString(sum[:]), hex.EncodeToString(b[48:80])
}

// df182Closure walks a catalog from its bytes: node for every node and root for every row, those of nodes already in seen left
// out. It is false for a snapshot in another form.
func df182Closure(t testing.TB, s *Store, id string, seen map[[32]byte]bool, root func(id string, sha [32]byte), node func(sum [32]byte, n int64)) bool {
	t.Helper()
	b := df182Raw(t, s, id)
	if b == nil {
		return false
	}
	var walk func(sum [32]byte, size, level int)
	walk = func(sum [32]byte, size, level int) {
		if seen[sum] {
			return
		}
		seen[sum] = true
		b, err := s.casRead(sum)
		mustOKTB(t, err)
		if len(b) != size || string(b[:4]) != "ZSN1" || int(b[4]) != level {
			t.Fatalf("node %x: %d bytes, %q", sum[:4], len(b), b[:5])
		}
		node(sum, int64(len(b)))
		n := int(binary.LittleEndian.Uint32(b[8:]))
		b = b[12:]
		uv := func() int {
			v, k := binary.Uvarint(b)
			b = b[k:]
			return int(v)
		}
		for range n {
			uv()
			b = b[uv():]
			if level > 0 {
				kid := [32]byte(b)
				b = b[32:]
				walk(kid, uv(), level-1)
				continue
			}
			v := uv() - 1
			x := hex.EncodeToString(b[1:17])
			root(x[:8]+"-"+x[8:12]+"-"+x[12:16]+"-"+x[16:20]+"-"+x[20:], [32]byte(b[17:]))
			b = b[v:]
		}
		if len(b) != 0 {
			t.Fatal("bytes after the last row")
		}
	}
	if n := int(binary.LittleEndian.Uint32(b[80:])); n > 0 {
		walk([32]byte(b[48:]), n, int(b[84]))
	}
	return true
}

// df182Snap takes a snapshot through the server.
func df182Snap(t testing.TB, s *Store, bucket, prefix string) snapshotSummary {
	t.Helper()
	sum, err := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, SourcePrefix: prefix}, s.publishSnapshotData)
	mustOKTB(t, err)
	return sum
}

// df182Have is what a snapshot says, key to content, every object read.
func df182Have(t testing.TB, s *Store, id string) map[string]string {
	t.Helper()
	d, err := s.readSnapshot(id)
	mustOKTB(t, err)
	out := map[string]string{}
	for i := range d.Entries {
		f, err := (&SnapshotView{s: s}).open(&d.Entries[i])
		mustOKTB(t, err)
		b := make([]byte, f.Size)
		if f.Size > 0 {
			_, err = f.ReadAt(b, 0)
			mustOKTB(t, err)
		}
		out[d.Entries[i].Key] = string(b)
	}
	return out
}

func df182Scope(model map[string]string, prefix string) map[string]string {
	out := map[string]string{}
	for k, v := range model {
		if strings.HasPrefix(k, prefix) {
			out[k] = v
		}
	}
	return out
}

// TestDF182Model: over random edits of overlapping scopes, snapshots, deletions, restarts and collections, every snapshot stays what
// its scope was; a map made from the changes is the map made from all rows, and that of another store with the
// same objects; every mark counts what the oracle counts.
func TestDF182Model(t *testing.T) {
	g1CDCSpecific(t, "graph")
	df49Verify(t)
	df182Small(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	rng := rand.New(rand.NewPCG(182, 1))
	model := map[string]map[string]string{"a": {}, "b": {}}
	put := func(b, k, v string) {
		_, err := s.PutObject(b, k, []byte(v), []string{"text/plain", "application/x-é"}[len(v)%2], nil)
		mustOK(t, err)
		model[b][k] = v
	}
	for _, b := range []string{"a", "b"} {
		mustOK(t, s.CreateBucket(b))
		for i := range 150 {
			put(b, fmt.Sprintf("%s/%s/k%03d", []string{"x", "x", "y"}[i%3], []string{"é", "z"}[i%2], i), fmt.Sprint(b, i))
		}
	}
	type scope struct{ bucket, prefix string }
	scopes := []scope{{"a", ""}, {"a", "x"}, {"a", "x/z"}, {"b", ""}, {"b", "y"}}
	type taken struct {
		scope
		want map[string]string
	}
	have := map[string]taken{}
	incremental, catalogs, decodes := 0, 0, 0
	withTestHook(t, func(p string) {
		if p == hookSnapshotCatalogDecode {
			decodes++
		}
	})
	for round := range 60 {
		for range rng.IntN(12) {
			b := []string{"a", "b"}[rng.IntN(2)]
			keys := slices.Sorted(maps.Keys(model[b]))
			switch k := keys[rng.IntN(len(keys))]; rng.IntN(5) {
			case 0:
				if len(keys) > 60 {
					mustOK(t, s.DeleteObject(b, k))
					delete(model[b], k)
				}
			case 1:
				put(b, k, model[b][k]) // the same content, another version
			case 2:
				put(b, fmt.Sprintf("x/z/n%04d", rng.IntN(1000)), fmt.Sprint(round))
			default:
				put(b, k, fmt.Sprint(b, round, rng.IntN(1000)))
			}
		}
		if round%17 == 9 { // more changes than a log keeps
			for i := range 90 {
				put("a", fmt.Sprintf("x/z/many%03d", i), fmt.Sprint(round, i))
			}
		}
		if round%13 == 12 { // the namespace's rows move to a table
			mustOK(t, s.nsConsolidate(true))
		}
		sc := scopes[rng.IntN(len(scopes))]
		s.mu.Lock()
		if x := s.snapScopes.by[nsKey(sc.bucket, map[bool]string{true: sc.prefix + "/"}[sc.prefix != ""])]; x != nil && !x.over {
			incremental++
		}
		s.mu.Unlock()
		sum := df182Snap(t, s, sc.bucket, sc.prefix)
		pre := sc.prefix
		if pre != "" {
			pre += "/"
		}
		want := df182Scope(model[sc.bucket], pre)
		have[sum.SnapshotID] = taken{sc, want}
		if len(want) != sum.ObjectCount {
			t.Fatalf("round %d: %d objects, want %d", round, sum.ObjectCount, len(want))
		}
		if sum.Commitment != "" {
			catalogs++
			entries, err := s.captureSnapshotEntries(sc.bucket, sc.prefix)
			mustOK(t, err)
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: sum.SnapshotID, CreatedAt: sum.CreatedAt, SourceBucket: sc.bucket, SourcePrefix: sc.prefix, Entries: entries}
			_, whole, err := s.snapshotForm(d, nil)
			mustOK(t, err)
			if hex.EncodeToString(whole.commit[:]) != sum.Commitment {
				t.Fatalf("round %d: the map of the changes is not the map of the rows", round)
			}
			_, frame, err := s.readSnapshotFrame(sum.SnapshotID)
			mustOK(t, err)
			if w, err := encodeSnapshotDescriptor(d); err != nil || !bytes.Equal(w, frame) {
				t.Fatalf("round %d: the descriptor differs: %v", round, err)
			}
		}
		if len(have) > 8 {
			ids := slices.Sorted(maps.Keys(have))
			id := ids[rng.IntN(len(ids))]
			mustOK(t, s.deleteSnapshot(id))
			delete(have, id)
		}
		decodes = 0
		rr, rep := df49Mark(t, s, true)
		if !rr.OK() || decodes > 0 && sum.Commitment != "" && strings.HasPrefix(rep.GraphMark, "delta") {
			t.Fatalf("round %d: %q, %d snapshots decoded: %+v", round, rep.GraphMark, decodes, rr.Issues)
		}
		if round > 0 && round%20 != 0 && !strings.HasPrefix(rep.GraphMark, "delta") {
			t.Fatalf("round %d: %q", round, rep.GraphMark)
		}
		df49Check(t, s, fmt.Sprint("round ", round), rr)
		if round%20 == 19 {
			_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			mustOK(t, err)
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
		}
	}
	if incremental < 20 || catalogs < 40 {
		t.Fatalf("%d snapshots from a log, %d catalogs", incremental, catalogs)
	}
	for id, x := range have {
		if got := df182Have(t, s, id); !maps.Equal(got, x.want) {
			t.Fatalf("snapshot %s of %v changed: %d objects, want %d", id, x.scope, len(got), len(x.want))
		}
		for _, k := range []string{"x/z/n", "x/é/k000", "zz"} {
			b, e, err := s.snapshotLookup(id, k)
			if _, ok := x.want[k]; ok != (err == nil) || !ok && !errors.Is(err, errNoSuchKey) || b != x.bucket || ok && e.Key != k {
				t.Fatalf("lookup of %q: %q %+v %v", k, b, e, err)
			}
		}
	}
	mustOK(t, s.Close())
	_, err := gcCollect(dir, true)
	mustOK(t, err)
	s = b4OpenMaint(t, dir)
	if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
		t.Fatalf("verify: %v %+v", err, res)
	}
	for id, x := range have {
		if got := df182Have(t, s, id); !maps.Equal(got, x.want) {
			t.Fatalf("snapshot %s changed in a collection", id)
		}
	}
}

// TestDF182SameID: a snapshot that is deleted and comes back under its ID with other content, as an import may bring it, between two
// marks: the graph counts the new one.
func TestDF182SameID(t *testing.T) {
	g1CDCSpecific(t, "graph")
	df49Verify(t)
	df182Small(t)
	s, _ := df48Store(t)
	defer s.Close()
	put := func(round int) {
		for i := range 30 {
			_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), fmt.Append(nil, round, i), "", nil)
			mustOK(t, err)
		}
	}
	put(0)
	id := df182Snap(t, s, "b", "").SnapshotID
	df49Mark(t, s, true)
	put(1)
	next, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	put(2)
	mustOK(t, s.deleteSnapshot(id))
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: next}))
	rr, rep := df49Mark(t, s, true)
	if rep.GraphMark != "delta" {
		t.Fatalf("mark %q", rep.GraphMark)
	}
	df49Check(t, s, "the same ID", rr)
}

// TestDF182Base: the snapshot that the next one is made from may be gone, with its nodes collected; then the map is made from all
// rows. And while one is being made from it, it is not deleted: a collection that began before would miss nodes that only it names.
func TestDF182Base(t *testing.T) {
	df182Small(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	put := func(k, v string) {
		_, err := s.PutObject("b", k, []byte(v), "", nil)
		mustOK(t, err)
	}
	for i := range 200 {
		put(fmt.Sprintf("k%03d", i), fmt.Sprint(i))
	}
	mustOK(t, s.deleteSnapshot(df182Snap(t, s, "b", "").SnapshotID))
	s.sealSegments()
	for range 2 {
		_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 100, TargetBytes: 1 << 20})
		mustOK(t, err)
	}
	put("k100", "new")
	s.vols.cache = volCache{}
	id := df182Snap(t, s, "b", "").SnapshotID
	s.vols.cache = volCache{}
	if got := df182Have(t, s, id); len(got) != 200 || got["k100"] != "new" {
		t.Fatalf("%d objects", len(got))
	}

	put("k101", "new")
	deleted, early := make(chan error, 1), false
	withTestHook(t, func(p string) {
		if p == hookSnapCatalogNodes {
			go func() { deleted <- s.deleteSnapshot(id) }()
			time.Sleep(100 * time.Millisecond)
			_, err := os.Stat(s.snapshotPath(id))
			early = err != nil
		}
	})
	next := df182Snap(t, s, "b", "").SnapshotID
	mustOK(t, <-deleted)
	if _, err := s.readSnapshot(id); early || !errors.Is(err, errNoSuchSnapshot) {
		t.Fatalf("the base was deleted before the snapshot made from it was there (%v), or not after: %v", early, err)
	}
	if got := df182Have(t, s, next); len(got) != 200 || got["k101"] != "new" {
		t.Fatalf("%d objects", len(got))
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// TestDF182Tiers: a graph that follows tiers counts the entries of every snapshot, each with its own bucket's rule.
func TestDF182Tiers(t *testing.T) {
	g1CDCSpecific(t, "tiers")
	df182Small(t)
	s, dir := df48Store(t)
	defer s.Close()
	mustOK(t, s.CreateBucket("c"))
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "snapshot", Bucket: "b", Tier: "warm"}, {Scope: "snapshot", Bucket: "c", Tier: "cold"}, {Scope: "history", Tier: "cold"}}}))
	for i := range 40 {
		for _, b := range []string{"b", "c"} {
			_, err := s.PutObject(b, fmt.Sprintf("k%02d", i), b4Body(i, 3000), "text/plain", nil)
			mustOK(t, err)
		}
	}
	mark := func(name string) {
		t.Helper()
		s.maintMu.Lock()
		defer s.maintMu.Unlock()
		ep, err := s.maintBegin()
		mustOK(t, err)
		defer s.maintEnd(ep)
		opt := defaultMaintOptions()
		opt.reuse = true
		var rep MaintReport
		tg, _ := s.maintPlacementTargets(&PlacementReport{})
		jEnd, _ := s.journalEnd()
		rr, err := s.markLive(ep, &maintMark{ep: ep, jEnd: jEnd}, opt, tg, &rep)
		if err != nil || !rr.OK() || s.graph == nil || s.graph.leaves {
			t.Fatalf("%s: %q %v %+v", name, rep.GraphMark, err, rr.Issues)
		}
		seen := df117Observed(t, s)
		if len(seen) != s.graph.chunks.live {
			t.Fatalf("%s (%s): %d chunks live, want %d", name, rep.GraphMark, s.graph.chunks.live, len(seen))
		}
		for sum, w := range seen {
			if got, live := tg.of(sum); !live || got.t != w.t {
				t.Fatalf("%s (%s): chunk %x at %v (live %v), want %v", name, rep.GraphMark, sum[:4], got.t, live, w.t)
			}
		}
	}
	var ids []string
	mark("first")
	for round := range 5 {
		for _, b := range []string{"b", "c"} {
			ids = append(ids, df182Snap(t, s, b, "").SnapshotID)
		}
		for i := range 40 {
			if i%5 == round {
				_, err := s.PutObject([]string{"b", "c"}[round%2], fmt.Sprintf("k%02d", i), b4Body(1000*round+i, 3000), "text/plain", nil)
				mustOK(t, err)
			}
		}
		mark(fmt.Sprint("round ", round))
		if round > 1 {
			mustOK(t, s.deleteSnapshot(ids[0]))
			ids = ids[1:]
			mark(fmt.Sprint("deleted ", round))
		}
	}
}

// TestDF182Concurrent: writers, snapshots of one scope and of parts of it, deletions and maintenance at once. A writer numbers its
// writes, so a snapshot that has write n of it has no older state of any other key of that writer's.
func TestDF182Concurrent(t *testing.T) {
	df182Small(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	const writers, keys = 4, 40
	stop := make(chan struct{})
	var bg, wg sync.WaitGroup
	fail := func(err error) {
		if err != nil {
			t.Error(err)
		}
	}
	for w := range writers {
		for k := range keys {
			_, err := s.PutObject("b", fmt.Sprintf("p/w%d/k%02d", w, k), fmt.Appendf(nil, "%d", k), "", nil)
			mustOK(t, err)
		}
		bg.Go(func() {
			for n := keys; ; n++ { // write n goes to key n mod keys
				select {
				case <-stop:
					return
				default:
				}
				_, err := s.PutObject("b", fmt.Sprintf("p/w%d/k%02d", w, n%keys), fmt.Appendf(nil, "%d", n), "", nil)
				fail(err)
			}
		})
	}
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
			}
			_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 95, TargetBytes: 1 << 20})
			fail(err)
			plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: new(1)})
			fail(err)
			fail(s.ApplyHistoryPrune(&plan))
		}
	})
	var mu sync.Mutex
	var ids []string
	for g := range 4 {
		wg.Go(func() {
			for i := range 40 {
				sum := df182Snap(t, s, "b", []string{"p", "p", "", "p/w1"}[g])
				mu.Lock()
				ids = append(ids, sum.SnapshotID)
				var old string
				if len(ids) > 6 {
					old = ids[i%2]
					ids = slices.Delete(ids, i%2, i%2+1)
				}
				mu.Unlock()
				if old != "" {
					fail(s.deleteSnapshot(old))
				}
			}
		})
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	mustOK(t, s.Close())
	_, err := gcCollect(dir, true)
	mustOK(t, err)
	s = b4OpenMaint(t, dir)
	for _, id := range ids {
		last := map[string]map[int]bool{}
		for k, v := range df182Have(t, s, id) {
			var n int
			fmt.Sscan(v, &n)
			if last[k[:4]] == nil {
				last[k[:4]] = map[int]bool{}
			}
			last[k[:4]][n] = true
		}
		for w, set := range last {
			got := slices.Sorted(maps.Keys(set))
			if len(got) != keys || got[keys-1]-got[0] != keys-1 {
				t.Fatalf("%s: %s is not one moment: %v", id, w, got)
			}
		}
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// TestDF182Cuts: a stop before the nodes are durable, between nodes and root, or after the root, leaves the snapshot absent or whole,
// and nothing that a collection does not remove.
func TestDF182Cuts(t *testing.T) {
	df182Small(t)
	for _, point := range []string{hookSnapCatalogNodes, hookBundleSnapshotWritten} {
		for _, first := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s-%v", point, first), func(t *testing.T) {
				dir := t.TempDir()
				s := b4OpenMaint(t, dir)
				mustOK(t, s.CreateBucket("b"))
				for i := range 50 {
					_, err := s.PutObject("b", fmt.Sprint("k", i), fmt.Append(nil, i), "", nil)
					mustOK(t, err)
				}
				old := ""
				if !first {
					old = df182Snap(t, s, "b", "").SnapshotID
					_, err := s.PutObject("b", "k7", []byte("new"), "", nil)
					mustOK(t, err)
				}
				id := newUUIDv7()
				crashed := false
				func() {
					defer func() { testHook = nil; crashed = recover() != nil }()
					testHook = func(p string) {
						if p == point {
							panic("cut")
						}
					}
					s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b"}, s.publishSnapshotFrame)
				}()
				if !crashed {
					t.Fatal("the cut was not reached")
				}
				s.Close()
				_, err := gcCollect(dir, true)
				mustOK(t, err)
				s = b4OpenMaint(t, dir)
				defer s.Close()
				if old != "" {
					if got := df182Have(t, s, old); len(got) != 50 || got["k7"] != "7" {
						t.Fatalf("the snapshot before: %v", got)
					}
				}
				if point == hookBundleSnapshotWritten {
					if got := df182Have(t, s, id); len(got) != 50 || (got["k7"] == "new") == first {
						t.Fatalf("the snapshot: %v", got)
					}
				} else if _, err := s.readSnapshot(id); !errors.Is(err, errNoSuchSnapshot) {
					t.Fatalf("a snapshot without its root: %v", err)
				}
				if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
					t.Fatalf("verify: %v %+v", err, res)
				}
				if got := df182Have(t, s, df182Snap(t, s, "b", "").SnapshotID); len(got) != 50 {
					t.Fatalf("%d objects afterwards", len(got))
				}
			})
		}
	}
}

// df182Reseal gives an edited root a valid checksum.
func df182Reseal(b []byte) []byte {
	return binary.LittleEndian.AppendUint32(b[:len(b)-4], crc32.Checksum(b[:len(b)-4], crc32.MakeTable(crc32.Castagnoli)))
}

// TestDF182Damage: a damaged root or node, a root that says what its map does not hold, and a store without the marker are errors
// for readers and issues that stop a collection; a peer gives a lost node back.
func TestDF182Damage(t *testing.T) {
	df182Small(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	for i := range 200 {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i), fmt.Append(nil, "content ", i), "", nil)
		mustOK(t, err)
	}
	id := df182Snap(t, s, "b", "").SnapshotID
	mustOK(t, s.DeleteObject("b", "k000"))
	other := df182Snap(t, s, "b", "").SnapshotID
	path := s.snapshotPath(id)
	orig, err := os.ReadFile(path)
	mustOK(t, err)
	le := binary.LittleEndian
	for name, bad := range map[string][]byte{
		"flipped":   func() []byte { b := bytes.Clone(orig); b[40] ^= 1; return b }(),
		"truncated": orig[:len(orig)-3],
		"version":   func() []byte { b := bytes.Clone(orig); b[4] = 9; return df182Reseal(b) }(),
		"objects":   func() []byte { b := bytes.Clone(orig); le.PutUint64(b[32:], 199); return df182Reseal(b) }(),
		"bytes":     func() []byte { b := bytes.Clone(orig); le.PutUint64(b[40:], 1); return df182Reseal(b) }(),
		"node":      func() []byte { b := bytes.Clone(orig); b[50] ^= 1; return df182Reseal(b) }(),
		"level":     func() []byte { b := bytes.Clone(orig); b[84]++; return df182Reseal(b) }(),
		"identity":  func() []byte { b := bytes.Clone(orig); b[9] ^= 1; return df182Reseal(b) }(),
		"spare":     func() []byte { b := bytes.Clone(orig); b[6] = 1; return df182Reseal(b) }(),
	} {
		mustOK(t, os.WriteFile(path, bad, 0o600))
		s.snapMemoForget(id)
		if _, err := s.readSnapshot(id); err == nil {
			t.Fatalf("%s: read", name)
		}
		rr, err := s.computeReachability(false)
		mustOK(t, err)
		if rr.OK() || rr.deletionSafe() {
			t.Fatalf("%s: a scan finds nothing, or would collect: %+v", name, rr.Issues)
		}
		if rep, err := s.maintainOnline(context.Background(), MaintOptions{GC: true}); err == nil && rep.ManifestsDeleted > 0 {
			t.Fatalf("%s: a pass deleted %d manifests", name, rep.ManifestsDeleted)
		}
		if _, err := s.readSnapshot(other); err != nil {
			t.Fatalf("%s: the other snapshot: %v", name, err)
		}
	}
	mustOK(t, os.WriteFile(path, orig, 0o600))
	s.formatMu.Lock()
	marked := s.format.Features
	s.format.Features = slices.DeleteFunc(slices.Clone(marked), func(x string) bool { return x == snapCatFeature })
	s.formatMu.Unlock()
	if _, err := s.readSnapshot(id); !errors.Is(err, errSnapshotCorrupt) {
		t.Fatalf("without the marker: %v", err)
	}
	s.formatMu.Lock()
	s.format.Features = marked
	s.formatMu.Unlock()
	want := df182Have(t, s, id)

	// Nodes: one lost, in a store of which a peer has all.
	peerDir := filepath.Join(t.TempDir(), "peer")
	s.sealSegments()
	mustOK(t, s.Close())
	mustOK(t, os.CopyFS(peerDir, os.DirFS(dir)))
	peer := df120Peer(t, peerDir, nil)
	s = b4OpenMaint(t, dir)
	n := 0
	df182Closure(t, s, id, map[[32]byte]bool{}, func(string, [32]byte) {}, func(sum [32]byte, _ int64) {
		if n++; n%4 == 1 { // the top first
			defer df140Damage(t, s, sum)
		}
	})
	mustOK(t, s.Close())
	s = b4OpenMaint(t, dir)
	if _, err := s.readSnapshot(id); err == nil {
		t.Fatal("read over a damaged node")
	}
	if rr, err := s.computeReachability(false); err != nil || rr.OK() || rr.deletionSafe() {
		t.Fatalf("a scan with damaged nodes: %v %+v", err, rr.Issues)
	}
	mustOK(t, s.Close())
	so, err := OpenStore(dir)
	mustOK(t, err)
	s = so
	if st, err := s.repairFromPeer(repairConfig{Peer: peer}); err != nil || !st.PostRepairOK || st.Repaired == 0 {
		t.Fatalf("repair: %v %+v", err, st)
	}
	if got := df182Have(t, s, id); !maps.Equal(got, want) {
		t.Fatal("the repaired snapshot differs")
	}
}

// TestDF182Forms: what a catalog cannot give back exactly, small scopes and stores without the marker keep the descriptor; every form
// reads the same and has the same portable bytes; the store's feature list fences the first catalog.
func TestDF182Forms(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	if s.format.SnapshotCatalogs != "auto" || slices.Contains(s.format.Features, snapCatFeature) {
		t.Fatalf("a new store: %+v", s.format)
	}
	mustOK(t, s.CreateBucket("b"))
	for i := range 40 {
		_, err := s.PutObject("b", fmt.Sprintf("p%d/k%02d", i%2, i), fmt.Append(nil, i), "text/plain", nil)
		mustOK(t, err)
	}
	if sum := df182Snap(t, s, "b", "p0"); sum.Commitment != "" || len(s.snapScopes.by) != 0 || slices.Contains(s.format.Features, snapCatFeature) {
		t.Fatalf("a small scope: %+v, %d logs", sum, len(s.snapScopes.by))
	}
	entries, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	base := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC), SourceBucket: "b", Entries: entries}
	for name, x := range map[string]struct {
		edit    func(d *snapshotDescriptorV1)
		catalog bool
	}{
		"plain":           {func(d *snapshotDescriptorV1) {}, true},
		"multipart etag":  {func(d *snapshotDescriptorV1) { d.Entries[3].ETag = strings.Repeat("a", 32) + "-7" }, true},
		"upper-case etag": {func(d *snapshotDescriptorV1) { d.Entries[3].ETag = strings.Repeat("A", 32) }, true},
		"empty strings":   {func(d *snapshotDescriptorV1) { d.Entries[3].ETag, d.Entries[3].ContentType = "", "" }, true},
		"odd characters":  {func(d *snapshotDescriptorV1) { d.Entries[39].Key = "z\x00<\u2028>"; d.Entries[3].ContentType = "\n" }, true},
		"another zone":    {func(d *snapshotDescriptorV1) { d.CreatedAt = d.CreatedAt.In(time.FixedZone("", 3600)) }, false},
		"far future":      {func(d *snapshotDescriptorV1) { d.CreatedAt = time.Date(5000, 1, 1, 0, 0, 0, 0, time.UTC) }, false},
		"no bucket":       {func(d *snapshotDescriptorV1) { d.SourceBucket = "" }, false},
		"upper-case digest": {func(d *snapshotDescriptorV1) {
			d.Entries[5].ManifestSHA256 = strings.ToUpper(d.Entries[5].ManifestSHA256)
		}, false},
		"long row": {func(d *snapshotDescriptorV1) { d.Entries[5].ContentType = strings.Repeat("x", snapCatRowMax) }, false},
		"long key": {func(d *snapshotDescriptorV1) { d.Entries[39].Key = strings.Repeat("z", snapCatNameMax+1) }, false},
	} {
		d := base
		d.Entries, d.SnapshotID = slices.Clone(entries), newUUIDv7()
		x.edit(&d)
		frame, err := encodeSnapshotDescriptor(d)
		mustOK(t, err)
		data, c, err := s.snapshotForm(d, frame)
		mustOK(t, err)
		if (c != nil) != x.catalog || c == nil && !bytes.Equal(data, frame) {
			t.Fatalf("%s: catalog %v", name, c != nil)
		}
		mustOK(t, s.publishSnapshotData(d.SnapshotID, data))
		if _, got, err := s.readSnapshotFrame(d.SnapshotID); err != nil || !bytes.Equal(got, frame) {
			t.Fatalf("%s: other portable bytes (%v)", name, err)
		}
		if got, err := s.readSnapshot(d.SnapshotID); err != nil || len(got.Entries) != 40 || !reflect.DeepEqual(got.Entries, d.Entries) {
			t.Fatalf("%s: %v", name, err)
		}
		mustOK(t, s.deleteSnapshot(d.SnapshotID))
	}
	// Valid JSON in another layout, as an import may bring it, stays as it came.
	base.SnapshotID = newUUIDv7()
	frame, err := encodeSnapshotDescriptor(base)
	mustOK(t, err)
	body := append([]byte("{ "), frame[snapshotHeaderSize+1:len(frame)-4]...)
	wire := binary.BigEndian.AppendUint32(bytes.Clone(frame[:6]), uint32(len(body)))
	wire = append(wire, body...)
	wire = binary.BigEndian.AppendUint32(wire, crc32.Checksum(wire, castagnoliTable))
	d, err := decodeSnapshotDescriptor(wire)
	mustOK(t, err)
	if data, c, err := s.snapshotForm(d, wire); err != nil || c != nil || !bytes.Equal(data, wire) {
		t.Fatalf("other JSON: catalog %v, %v", c != nil, err)
	}
}

// TestDF182Log: logs are bounded in scopes and keys, one snapshot at a time owns one, a key is in the logs of all scopes that hold it
// and in no other, and scopes that keep no catalog push none out.
func TestDF182Log(t *testing.T) {
	var l snapScopes
	cat := &snapCatalog{objects: 10}
	for i := range snapScopeMax + 5 {
		lo := fmt.Sprintf("b\x00%05d/", i)
		sc, base, _ := l.begin(lo)
		if sc == nil || base != nil {
			t.Fatal("a new scope")
		}
		if again, _, _ := l.begin(lo); again != nil {
			t.Fatal("two owners of a log")
		}
		l.end(sc, cat)
	}
	if len(l.by) != snapScopeMax || l.by["b\x0000004/"] != nil || l.by["b\x0000005/"] == nil {
		t.Fatalf("%d logs", len(l.by))
	}
	for i := range 20 {
		sc, _, _ := l.begin(fmt.Sprintf("small\x00%d/", i))
		l.end(sc, nil)
	}
	if len(l.by) != snapScopeMax || l.by["b\x0000005/"] == nil {
		t.Fatal("scopes without a catalog took the place of others")
	}
	whole, _, _ := l.begin("b\x00")
	l.end(whole, cat)
	below, _, _ := l.begin("b\x0000100/d/")
	l.end(below, cat)
	for _, k := range []string{"00100/x", "00100/x", "00100/d/e/f", "001000", "00100/d"} {
		l.note("b\x00" + k)
	}
	l.note("c\x0000100/y")
	for lo, n := range map[string]int{"b\x00": 4, "b\x0000100/": 3, "b\x0000100/d/": 1, "b\x0000101/": 0} {
		if got := len(l.by[lo].keys); got != n {
			t.Fatalf("%q: %d keys, want %d", lo, got, n)
		}
	}
	sc, base, keys := l.begin("b\x0000100/")
	if base != cat || len(keys) != 3 {
		t.Fatalf("logged %v", keys)
	}
	for i := range snapScopeKeys + 1 { // while the snapshot is being made
		l.note(fmt.Sprint("b\x0000100/", i))
	}
	l.end(sc, cat)
	if _, base, _ = l.begin("b\x0000100/"); base != nil {
		t.Fatal("a log that lost keys has a base")
	}
}

// df182Pair is two served stores; between sees every request to the second.
func df182Pair(t *testing.T) (a, b *Store, ca, cb syncClientConfig, between *func(r *http.Request) bool) {
	a, b = b4OpenMaint(t, t.TempDir()), b4OpenMaint(t, t.TempDir())
	t.Cleanup(func() { a.Close(); b.Close() })
	ca = df145Serve(t, a)
	srv, signer := newTestServerAndSignerFor(t, b)
	between = new(func(r *http.Request) bool)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f := *between; f != nil && f(r) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	cb = ca
	cb.Endpoint, cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	return a, b, ca, cb, between
}

// TestDF182Transfer: a snapshot goes to another server as its catalog, under the same root, by the nodes, manifests and chunks that
// the other lacks, through failures and collections there; a server that writes no catalogs gets the descriptor.
func TestDF182Transfer(t *testing.T) {
	df182Small(t)
	a, b, ca, cb, between := df182Pair(t)
	mustOK(t, a.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(182, 2))
	put := func(k string, n int) {
		_, err := a.PutObject("b", k, genRandomBytes(rng.Int64(), n), "text/plain", nil)
		mustOK(t, err)
	}
	for i := range 300 {
		put(fmt.Sprintf("p/k%04d", i), 200+i)
	}
	put("p/large", 700_000)
	send := func(id string) (RootTransferResult, error) {
		return transferRoot(rootTransferConfig{Source: ca, Dest: cb, Snapshot: true, ID: id, Workers: 3})
	}
	same := func(id string) {
		t.Helper()
		if w := df182Have(t, a, id); !maps.Equal(df182Have(t, b, id), w) || len(w) < 300 {
			t.Fatal("the snapshot differs at the destination")
		}
		_, x, err := a.readSnapshotFrame(id)
		mustOK(t, err)
		if _, y, err := b.readSnapshotFrame(id); err != nil || !bytes.Equal(x, y) {
			t.Fatalf("the descriptor differs: %v", err)
		}
	}
	// Requests fail for good and what was sent is collected, until one attempt after the other has brought everything.
	first := df182Snap(t, a, "b", "p")
	var mu sync.Mutex
	n := 0
	for try := 0; ; try++ {
		*between = func(r *http.Request) bool {
			mu.Lock()
			n++
			bad, sweep := n > 3 && rng.IntN(5) == 0, rng.IntN(6) == 0
			mu.Unlock()
			if sweep {
				_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true})
				if err != nil {
					t.Error(err)
				}
			}
			return bad
		}
		res, err := send(first.SnapshotID)
		if err == nil {
			if !res.Catalog || res.Commitment != first.Commitment || res.Status != "imported" {
				t.Fatalf("sent: %+v", res)
			}
			break
		}
		if _, err := b.readSnapshot(first.SnapshotID); !errors.Is(err, errNoSuchSnapshot) {
			t.Fatalf("an incomplete snapshot is there: %v", err)
		}
		if try > 200 {
			t.Fatal(err)
		}
	}
	*between = nil
	same(first.SnapshotID)
	if res, err := send(first.SnapshotID); err != nil || res.Status != "present" || res.Chunks != 0 || res.Manifests != 0 {
		t.Fatalf("again: %+v %v", res, err)
	}
	// The next generation: three rows of it.
	put("p/k0007", 100)
	put("p/k0150", 100)
	put("p/new", 100)
	mustOK(t, a.DeleteObject("b", "p/k0200"))
	second := df182Snap(t, a, "b", "p")
	res, err := send(second.SnapshotID)
	if err != nil || res.Manifests != 3 || res.Bytes > 12_000 || res.Chunks > 20 {
		t.Fatalf("the second generation: %+v %v", res, err)
	}
	same(second.SnapshotID)
	// The base of the destination goes, the snapshot stays.
	mustOK(t, b.deleteSnapshot(first.SnapshotID))
	_, err = b.maintainOnline(context.Background(), MaintOptions{GC: true})
	mustOK(t, err)
	same(second.SnapshotID)
	if vr, err := b.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}

	// Refused: another root under a present ID, a catalog whose rows contradict the manifests or whose counts are wrong.
	c, err := a.snapCatalogAt(second.SnapshotID)
	mustOK(t, err)
	x := *c
	x.created = x.created.Add(1)
	x.seal()
	if _, err := b.SnapshotImportCatalog(x.raw); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("another snapshot under the ID: %v", err)
	}
	x.id, x.objects = newUUIDv7(), x.objects+1
	x.seal()
	if _, err := b.SnapshotImportCatalog(x.raw); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("wrong counts: %v", err)
	}
	d, err := b.readSnapshot(second.SnapshotID)
	mustOK(t, err)
	d.SnapshotID = newUUIDv7()
	d.Entries[4].Size++
	_, lie, err := b.snapshotForm(d, nil)
	mustOK(t, err)
	if _, err := b.SnapshotImportCatalog(lie.raw); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a row that contradicts its manifest: %v", err)
	}

	// A destination that keeps to descriptors.
	b.writeSnapCatalogs = false
	put("p/more", 50)
	third := df182Snap(t, a, "b", "p")
	if res, err := send(third.SnapshotID); err != nil || res.Catalog || res.Status != "imported" || df182Raw(t, b, third.SnapshotID) != nil {
		t.Fatalf("as a descriptor: %+v %v", res, err)
	}
	same(third.SnapshotID)
	b.writeSnapCatalogs = true
	if res, err := send(third.SnapshotID); err != nil || res.Status != "present" {
		t.Fatalf("present as a descriptor: %+v %v", res, err)
	}
	if vr, err := b.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}

// TestDF182Portable: bundles and archives carry the descriptor between stores of either form; restores read a catalog.
func TestDF182Portable(t *testing.T) {
	df182Small(t)
	a, b, ca, _, _ := df182Pair(t)
	mustOK(t, a.CreateBucket("b"))
	for i := range 80 {
		_, err := a.PutObject("b", fmt.Sprintf("p/k%03d", i), fmt.Append(nil, "body ", i), "text/plain", nil)
		mustOK(t, err)
	}
	id := df182Snap(t, a, "b", "p").SnapshotID
	want := df182Have(t, a, id)
	var out bytes.Buffer
	_, err := a.exportBundle(id, &out, false)
	mustOK(t, err)
	for _, on := range []bool{true, false} {
		dst := b4OpenMaint(t, t.TempDir())
		defer dst.Close()
		dst.writeSnapCatalogs = on
		// A store in use: an import leaves one that was never written to at its level, and so without catalogs (DF130).
		mustOK(t, dst.CreateBucket("x"))
		_, err := dst.PutObject("x", "k", []byte("k"), "", nil)
		mustOK(t, err)
		_, err = dst.importBundle(bytes.NewReader(out.Bytes()))
		mustOK(t, err)
		if (df182Raw(t, dst, id) != nil) != on || !maps.Equal(df182Have(t, dst, id), want) {
			t.Fatalf("imported (catalogs %v): another snapshot or form", on)
		}
		var again bytes.Buffer
		_, err = dst.exportBundle(id, &again, false)
		mustOK(t, err)
		if !bytes.Equal(again.Bytes(), out.Bytes()) {
			t.Fatalf("exported again (catalogs %v): other bytes", on)
		}
		if on { // its map is the source's, which has the same objects
			if _, x := df182Digests(t, a, id); x == "" || x != func() string { _, y := df182Digests(t, dst, id); return y }() {
				t.Fatal("equal scopes have different maps")
			}
		}
	}
	mustOK(t, a.CreateBucket("r"))
	dest := ca
	dest.Bucket = "r"
	res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: ca, SnapshotID: id, Dest: dest, DestPrefix: "q"})
	if err != nil || !res.OK() || res.Replicated != 80 {
		t.Fatalf("restore: %+v %v", res, err)
	}
	for k, v := range want {
		if e, got, err := a.GetObject("r", "q"+strings.TrimPrefix(k, "p")); err != nil || string(got) != v {
			t.Fatalf("restored %s: %v %v", k, e, err)
		}
	}
	_ = b
}

func FuzzDF182Catalog(f *testing.F) {
	c := &snapCatalog{id: "0190a000-0000-7000-8000-000000000001", created: time.Unix(5, 6).UTC(), bucket: "b", prefix: "p", objects: 2, bytes: 9, tree: volRef{n: 90, level: 1}}
	c.seal()
	f.Add(c.raw, uint8(0))
	r := snapRow{size: 7, etag: strings.Repeat("0a", 16), ctype: "text/plain"}
	o := snapRow{size: 0, etag: "x-1"}
	leaf := &ftNode{kind: snapMap, keys: []string{"a", "ab"}, vals: [][]byte{r.encode(), o.encode()}}
	f.Add(leaf.encode(), uint8(0))
	f.Add((&ftNode{kind: snapMap, level: 1, keys: []string{"a", "b"}, kids: []volRef{{n: 50}, {n: 60}}}).encode(), uint8(1))
	f.Add(r.encode(), uint8(0))
	f.Fuzz(func(t *testing.T, b []byte, level uint8) {
		if c, err := parseSnapCatalog(b); err == nil && !bytes.Equal(c.raw, b) {
			t.Fatal("a root has two forms")
		}
		if len(b) > 4 && isSnapCatalog(b) {
			parseSnapCatalog(df182Reseal(bytes.Clone(b)))
		}
		if n, err := snapMap.parse(b, level); err == nil {
			if !slices.IsSorted(n.keys) || !bytes.Equal(n.encode(), b) {
				t.Fatal("a node has two forms")
			}
			if _, err := snapParseEdges(b, level); err != nil && level == 0 {
				t.Fatal(err)
			}
		}
		if r, err := snapDecodeRow(b); err == nil && !bytes.Equal(r.encode(), b) {
			t.Fatalf("a row has two forms: %x %+v", b, r)
		}
	})
}
