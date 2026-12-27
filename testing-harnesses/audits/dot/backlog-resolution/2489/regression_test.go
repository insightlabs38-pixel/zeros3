package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeCapturedOwnerCopies2489(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	home := t.TempDir()
	root := filepath.Join(home, "source")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 3; i++ {
		p := filepath.Join(home, fmt.Sprintf("domain-%d", i))
		must(os.Mkdir(p, 0700))
		ds = append(ds, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: ds, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	var owners []string
	add := func(n int) {
		for i := len(owners); i < n; i++ {
			b := fmt.Sprintf("data-%03d", i)
			must(s.CreateBucket(b))
			at := i * 32768
			_, e := s.PutObject(b, "actual-source", raw[at:at+32768], "application/octet-stream", nil)
			must(e)
			o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%03d", i)})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:" + b}})
			must(e)
			owners = append(owners, o.ID)
		}
	}
	stage := func(label string, count int, mutate bool, dsRead []string) {
		before, e := s.recoveryState()
		must(e)
		if len(before.Settings.Owners) != count {
			t.Fatal("actual owner count")
		}
		start := time.Now()
		r, e := s.protectSync(context.Background(), 0, func() (*liveSet, error) {
			x, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !x.OK() {
				return nil, fmt.Errorf("actual closure")
			}
			return x.liveSet(), nil
		}, nil)
		must(e)
		captureWall := time.Since(start)
		if r.Meta == nil || !r.Meta.Published {
			t.Fatal("actual native capture", r.Meta)
		}
		if mutate {
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: owners[0], Name: "after-capture"})
			must(e)
			live, e := s.recoveryState()
			must(e)
			if len(live.Settings.Owners) != 1 || live.Settings.Owners[0].Name != "after-capture" || before.Settings.Owners[0].Name == live.Settings.Owners[0].Name {
				t.Fatal("actual live owner name mutation not detected")
			}
			// Ordinary check deliberately tolerates additional roots and
			// compares membership/state rather than name; use exact sealed
			// declaration as the mutation oracle here.
			live.Taken = before.Taken
			x, e := live.seal()
			must(e)
			y, e := before.seal()
			must(e)
			if bytes.Equal(x, y) {
				t.Fatal("exact live owner declaration unchanged")
			}
		}
		restoredPath := filepath.Join(home, "restored-"+label)
		full, vr, e := protectRestore(context.Background(), dsRead, "", restoredPath)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		x, e := OpenStoreShared(restoredPath)
		must(e)
		p, e := x.recoveryState()
		must(e)
		p.Taken = before.Taken
		want, e := p.seal()
		must(e)
		ref, e := before.seal()
		must(e)
		if !bytes.Equal(want, ref) {
			t.Fatal("exact full captured plan", before.compare(p))
		}
		ids, e := x.rootIDs(fileTreeKind)
		must(e)
		expected := map[[32]byte]int64{}
		var heads []*FileTreeRoot
		for _, id := range ids {
			if !isOwnerID(id) {
				continue
			}
			r, e := x.FileTreeRootAt(id, 0)
			must(e)
			heads = append(heads, r)
			ns, e := x.ftNeeds(r, nil)
			must(e)
			for _, n := range ns {
				expected[n.sha] = int64(n.length)
			}
		}
		must(x.Close())
		pl, set, e := protRestorePlaces(dsRead, "")
		must(e)
		m, e := openMendSource(pl)
		must(e)
		if m.g.Seq != full.Seq || m.g.JournalSeq != p.JournalSeq || m.g.StoreID != p.Store {
			t.Fatal("source cut identity")
		}
		var bodyBytes int64
		for sum, n := range expected {
			ent := m.at(protChunkRel(sum))
			if ent == nil || ent.size != n {
				t.Fatalf("actual native owner copy not captured %x", sum)
			}
			b, e := m.bytes(ent)
			must(e)
			if int64(len(b)) != n || sha256.Sum256(b) != sum {
				t.Fatal("native captured owner copy exact proof")
			}
			bodyBytes += n
		}
		if count > 0 {
			// Removing the selected replica from a private test-only descriptor
			// view models an older capture without this copy. Nothing in source
			// domains changes, no fallback to an unrelated body is permitted.
			saved := m.ents
			var drop string
			for h := range expected {
				drop = protChunkRel(h)
				break
			}
			var incomplete []protMetaEnt
			for _, ent := range m.ents {
				if ent.path != drop {
					incomplete = append(incomplete, ent)
				}
			}
			m.ents = incomplete
			if e = protectedPlanOwnerCopies(context.Background(), m, filepath.Join(home, "missing-"+label), heads); e == nil {
				t.Fatal("older missing owner closure silently accepted")
			}
			m.ents = saved
		}
		m.r.close()
		pl.close()
		now := time.Now()
		native, e := makeProtectedRecoveryPlan(context.Background(), dsRead, set)
		must(e)
		elapsed := time.Since(now)
		if native.ProtectedOrigin == nil || native.ProtectedOrigin.Generation != full.Seq || len(native.Uncovered) != len(native.Roots) || len(native.Sources) != 0 || len(native.Settings.Owners) != count {
			t.Fatal("actual metadata-only scope")
		}
		bare := *native
		bare.ProtectedOrigin = nil
		bare.Uncovered = nil
		bare.FromPlan = nil
		bare.Taken = p.Taken
		doc, e := bare.seal()
		must(e)
		if !bytes.Equal(doc, want) {
			t.Fatal("exact captured owner plan", p.compare(&bare))
		}
		if label == "churn" {
			doc, e := native.seal()
			must(e)
			path := filepath.Join(home, "plan.json")
			must(os.WriteFile(path, doc, 0600))
			dest := filepath.Join(home, "run")
			c, e := runRecovery(path, dest, recoveryOptions{Domains: dsRead})
			must(e)
			if !c.Same {
				t.Fatal("actual complete native generation recovery", c)
			}
			z, e := OpenStoreShared(dest)
			must(e)
			v, e := z.Verify(true)
			must(e)
			must(z.Close())
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		}
		t.Logf("stage=%s ownerCount=%d roots=%d exactOwnerChunks=%d exactOwnerBytes=%d captureNewBytes=%d captureReadBytes=%d nativeMetaWritten=%d generation=%d sourceDomains=%d captureWall=%s nativePlanWall=%s fullRestoreHelper=%d fullRestoreBytes=%d", label, count, len(native.Roots), len(expected), bodyBytes, r.Meta.NewBytes, r.Meta.ReadBytes, r.Meta.Encoded.Written, full.Seq, len(dsRead), captureWall, elapsed, full.HelperBytes, full.Bytes)
		must(os.RemoveAll(restoredPath))
	}
	must(s.CreateBucket("unowned"))
	_, e = s.PutObject("unowned", "source", raw[:65536], "application/octet-stream", nil)
	must(e)
	stage("no-owner", 0, false, ds)
	add(1)
	stage("one", 1, true, ds[:2])
	add(32)
	stage("32", 32, false, ds)
	add(128)
	stage("128", 128, false, ds)
	for i := 0; i < 16; i++ {
		_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: owners[i], Name: fmt.Sprintf("renamed-%03d", i)})
		must(e)
	}
	stage("churn", 128, false, ds[:2])
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
