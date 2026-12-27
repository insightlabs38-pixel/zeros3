package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type rootID2521 struct {
	k   *rootKind
	id  string
	gen uint64
}
type rootCut2521 struct {
	s        *Store
	ns       *recoveryNamespaceCut
	roots    []rootID2521
	snaps    []string
	lockTime time.Duration
}

func captureCut2521(ctx context.Context, s *Store) (*rootCut2521, error) {
	if s.sharedOpen {
		return nil, fmt.Errorf("in-process owner required")
	}
	// Acquire only as a group, never wait for a later lock while holding earlier
	// publication locks. This is a reference, not a new public lock order promise.
	for {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if s.commitMu.TryLock() {
			if s.snapshotMu.TryLock() {
				if s.vols.mu.TryLock() {
					if s.mu.TryLock() {
						break
					}
					s.vols.mu.Unlock()
				}
				s.snapshotMu.Unlock()
			}
			s.commitMu.Unlock()
		}
		time.Sleep(50 * time.Microsecond)
	}
	start := time.Now()
	defer s.commitMu.Unlock()
	defer s.snapshotMu.Unlock()
	defer s.vols.mu.Unlock()
	defer s.mu.Unlock()
	c := &rootCut2521{s: s, ns: &recoveryNamespaceCut{seq: s.journal.nextSeq - 1, taken: time.Now().UTC()}}
	for _, b := range s.buckets {
		c.ns.buckets = append(c.ns.buckets, RecoveryBucket{Name: b.name, Created: b.createdAt.UTC(), Versioning: b.versions, Lifecycle: b.lifecycle.record()})
	}
	c.ns.uploads = map[string]int{}
	for _, u := range s.uploads {
		c.ns.uploads[u.bucket]++
	}
	if len(c.ns.buckets) > 0 {
		v, release, e := s.nsObjectView("")
		if e != nil {
			return nil, e
		}
		c.ns.objs = v
		c.ns.release = append(c.ns.release, release)
		h, release, e := s.nsHistoryView("")
		if e != nil {
			c.ns.close()
			return nil, e
		}
		c.ns.hist = h
		c.ns.release = append(c.ns.release, release)
	}
	fail := func(e error) (*rootCut2521, error) { c.ns.close(); return nil, e }
	ent, e := os.ReadDir(filepath.Join(s.root, "snapshots"))
	if e != nil && !os.IsNotExist(e) {
		return fail(e)
	}
	for _, x := range ent {
		id, ok := strings.CutSuffix(x.Name(), ".snap")
		if !ok || !validSnapshotID(id) || x.IsDir() {
			return fail(fmt.Errorf("invalid snapshot capture %s", x.Name()))
		}
		c.snaps = append(c.snaps, id)
	}
	for _, k := range []*rootKind{volumeKind, fileTreeKind} {
		ids, e := s.rootIDs(k)
		if e != nil {
			return fail(e)
		}
		for _, id := range ids {
			gens, e := s.rootGenerations(k, id)
			if e != nil {
				return fail(e)
			}
			for _, g := range gens {
				c.roots = append(c.roots, rootID2521{k, id, g})
			}
		}
	}
	if s.snapPins == nil {
		s.snapPins = map[string]int{}
	}
	for _, id := range c.snaps {
		s.snapPins[id]++
	}
	if s.vols.readers == nil {
		s.vols.readers = map[string]int{}
	}
	for _, r := range c.roots {
		s.vols.readers[volKey(r.id, r.gen)]++
	}
	c.lockTime = time.Since(start)
	return c, nil
}
func (c *rootCut2521) close() {
	c.ns.close()
	c.s.snapshotMu.Lock()
	for _, id := range c.snaps {
		if c.s.snapPins[id]--; c.s.snapPins[id] <= 0 {
			delete(c.s.snapPins, id)
		}
	}
	c.s.snapshotMu.Unlock()
	c.s.vols.mu.Lock()
	for _, r := range c.roots {
		k := volKey(r.id, r.gen)
		if c.s.vols.readers[k]--; c.s.vols.readers[k] <= 0 {
			delete(c.s.vols.readers, k)
		}
	}
	c.s.vols.mu.Unlock()
}
func (c *rootCut2521) materialize() (*RecoveryPlan, error) {
	p := &RecoveryPlan{Taken: c.ns.taken, JournalSeq: c.ns.seq}
	roots, e := c.s.recoveryNamespaceRoots(c.ns)
	if e != nil {
		return nil, e
	}
	p.Roots = roots
	p.Settings.Buckets = c.ns.buckets
	for _, id := range c.snaps {
		d, e := c.s.readSnapshotSummary(id)
		if e != nil {
			return nil, e
		}
		sum, e := c.s.snapshotCommitment(id)
		if e != nil {
			return nil, e
		}
		p.Roots = append(p.Roots, RecoveryRoot{Kind: "snapshot", ID: d.SnapshotID, Commitment: fmt.Sprintf("%x", sum), Bucket: d.SourceBucket, Prefix: d.SourcePrefix, Objects: d.ObjectCount})
	}
	for _, x := range c.roots {
		r, e := c.s.typedRoot(x.k, x.id, x.gen)
		if e != nil {
			return nil, e
		}
		p.Roots = append(p.Roots, RecoveryRoot{Kind: x.k.name(), ID: x.id, Generation: x.gen, Commitment: fmt.Sprintf("%x", r.commit)})
	}
	p.sort()
	return p, nil
}
func TestBacklogCombinedRootCut2521(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	for _, count := range []int{2, 32} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			for i := 0; i < count; i++ {
				b := fmt.Sprintf("bucket-%d", i)
				must(s.CreateBucket(b))
				_, e = s.PutObject(b, "body", raw[i*1024:i*1024+1024], "", nil)
				must(e)
			}
			tree, e := s.FileTreeCreate()
			must(e)
			vol, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			must(e)
			snap := func() string {
				id := newUUIDv7()
				_, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "bucket-0"}, s.publishSnapshotData)
				must(e)
				return id
			}
			id := snap()
			publish := func(i int) error {
				tr, e := s.FileTreeRootAt(tree.Tree, 0)
				if e != nil {
					return e
				}
				vr, e := s.VolumeRootAt(vol.Volume, 0)
				if e != nil {
					return e
				}
				tag := fmt.Sprintf("joint-%d", i)
				q := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://bucket-0/body", Text: &tag}, {Put: "s3://bucket-1/body", Text: &tag}}, Roots: []TransactionRoot{{Tree: tr.Tree, Expect: tr.Gen, Commitment: fmt.Sprintf("%x", tr.commit), Do: []FileTreeOp{{Op: "put", Path: "/body", Data: []byte(tag)}}}, {Volume: vr.Volume, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: raw[i*4096 : i*4096+4096]}}}}}}}
				_, e = s.Transact(t.Context(), q)
				return e
			}
			must(publish(1))
			before, e := s.recoveryState()
			must(e)
			cut, e := captureCut2521(t.Context(), s)
			must(e)
			must(publish(2))
			_ = snap()
			// Captured roots are pinned against normal deletion even after new publication.
			if e = s.dropSnapshot(id); e == nil {
				t.Fatal("captured snapshot deleted")
			}
			if e = s.FileTreeDeleteGeneration(tree.Tree, 2); e == nil {
				t.Fatal("captured tree deleted")
			}
			if e = s.VolumeDeleteGeneration(vol.Volume, 2); e == nil {
				t.Fatal("captured volume deleted")
			}
			got, e := cut.materialize()
			must(e)
			if got.JournalSeq != before.JournalSeq || !reflect.DeepEqual(got.Roots, before.Roots) || !reflect.DeepEqual(got.Settings.Buckets, before.Settings.Buckets) {
				t.Fatal("old complete root/namespace cut changed")
			}
			hold := cut.lockTime
			cut.close()
			must(s.dropSnapshot(id))
			must(s.FileTreeDeleteGeneration(tree.Tree, 2))
			must(s.VolumeDeleteGeneration(vol.Volume, 2))
			// A single concurrent publisher records each stable post-transaction oracle; captured cuts
			// are later materialized after the writer finishes, while pinned.
			type result struct {
				p *RecoveryPlan
				e error
			}
			results := make(chan result, 12)
			start, e := s.recoveryState()
			must(e)
			results <- result{start, nil}
			go func() {
				defer close(results)
				for i := 3; i < 11; i++ {
					if e := publish(i); e != nil {
						results <- result{nil, e}
						return
					}
					p, e := s.recoveryState()
					results <- result{p, e}
					if e != nil {
						return
					}
				}
			}()
			var captures []*rootCut2521
			for i := 0; i < 12; i++ {
				c, e := captureCut2521(t.Context(), s)
				must(e)
				captures = append(captures, c)
			}
			oracle := map[uint64]*RecoveryPlan{}
			for x := range results {
				must(x.e)
				oracle[x.p.JournalSeq] = x.p
			}
			for _, c := range captures {
				g, e := c.materialize()
				must(e)
				p := oracle[g.JournalSeq]
				if p == nil || !reflect.DeepEqual(g.Roots, p.Roots) || !reflect.DeepEqual(g.Settings.Buckets, p.Settings.Buckets) {
					t.Fatal("concurrent exact same instant", g.JournalSeq)
				}
				c.close()
			}
			t.Logf("actual buckets=%d old roots=%d captured lock=%s concurrent verified=%d distinct transaction cuts=%d", count, len(got.Roots), hold, len(captures), len(oracle))
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
