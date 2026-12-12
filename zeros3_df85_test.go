package main

// DF85: small quiet segments sealed once their rent is paid, and small packs
// merged online in seal order.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// df85Age moves the modification time of every file under dir/sub back by d:
// all the engine can see of d passing.
func df85Age(t *testing.T, dir, sub string, d time.Duration) {
	t.Helper()
	es, err := os.ReadDir(filepath.Join(dir, sub))
	mustOK(t, err)
	for _, e := range es {
		p := filepath.Join(dir, sub, e.Name())
		fi, err := os.Stat(p)
		mustOK(t, err)
		mustOK(t, os.Chtimes(p, fi.ModTime().Add(-d), fi.ModTime().Add(-d)))
	}
}

func df85Put(t *testing.T, s *Store, want map[string][]byte, k string, b []byte) {
	t.Helper()
	_, err := s.PutObject("b", k, b, "text/plain", nil)
	mustOK(t, err)
	want[k] = b
}

func df85Pass(t *testing.T, s *Store, opt MaintOptions) MaintReport {
	t.Helper()
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	return rep
}

// df85Sealed counts the sealed packs not retired.
func df85Sealed(s *Store) (n int) {
	st := s.packSnap()
	for i, p := range st.packs {
		if !p.open && (st.gone == nil || !st.isGone(uint32(i))) {
			n++
		}
	}
	return n
}

func df85Random(seed, n int) []byte {
	r := rand.New(rand.NewPCG(uint64(seed), 85))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// A small quiet segment is sealed only once gain x quiet time reaches the
// rent: not on the first look, not while young, then on the first pass after
// it falls due; the next pass compresses the sealed pack and the store settles.
func TestDF85SmallSegmentRent(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 40 {
		df85Put(t, s, want, fmt.Sprintf("k%03d", i), df72Text(i, 8<<10))
	}
	opt := df72TestOpts()
	rep := df85Pass(t, s, opt)
	if rep.RotatedBytes != 0 || rep.RotateDue == nil {
		t.Fatalf("first look: rotated or no due time: %+v", rep)
	}
	due := *rep.RotateDue
	wait := time.Until(due)
	if wait < 30*time.Minute || wait > 48*time.Hour {
		t.Fatalf("due in %v for a ~200 KB gain", wait)
	}
	if rep = df85Pass(t, s, opt); rep.RotatedBytes != 0 || rep.RotateDue == nil || !rep.RotateDue.Equal(due) {
		t.Fatalf("young quiet segment: %+v", rep)
	}
	df85Age(t, dir, "segments", wait-time.Minute)
	if rep = df85Pass(t, s, opt); rep.RotatedBytes != 0 {
		t.Fatalf("rotated a minute before its rent was paid: %+v", rep)
	}
	df85Age(t, dir, "segments", 2*time.Minute)
	if rep = df85Pass(t, s, opt); rep.RotatedBytes == 0 || !rep.continuation() {
		t.Fatalf("paid segment not rotated: %+v", rep)
	}
	if rep = df85Pass(t, s, opt); rep.PacksWritten == 0 || rep.PacksRetired != 1 {
		t.Fatalf("sealed segment not compressed: %+v", rep)
	}
	if rep = df85Pass(t, s, opt); !rep.foundNothing() || rep.RotatedBytes != 0 || rep.RotateDue != nil {
		t.Fatalf("store did not settle: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// Incompressible live records do not pay for a pack, however long they wait;
// once enough of them die, the dead bytes pay and the pass after the seal
// reclaims them.
func TestDF85IncompressibleWaitsForDeath(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 40 {
		df85Put(t, s, want, fmt.Sprintf("k%03d", i), df85Random(i, 8<<10))
	}
	opt := df72TestOpts()
	for range 2 {
		if rep := df85Pass(t, s, opt); rep.RotatedBytes != 0 || rep.RotateDue != nil {
			t.Fatalf("incompressible segment priced as paying: %+v", rep)
		}
	}
	df85Age(t, dir, "segments", 10000*time.Hour)
	if rep := df85Pass(t, s, opt); rep.RotatedBytes != 0 || rep.RotateDue != nil {
		t.Fatalf("incompressible segment sealed by age alone: %+v", rep)
	}
	for i := range 30 {
		k := fmt.Sprintf("k%03d", i)
		mustOK(t, s.DeleteObject("b", k))
		delete(want, k)
	}
	b4Prune(t, s)
	df85Pass(t, s, opt) // the deletes are the segment's newest records: first look
	df85Age(t, dir, "segments", 10000*time.Hour)
	var rotated, reclaimed int64
	for range 4 {
		rep := df85Pass(t, s, opt)
		rotated += rep.RotatedBytes
		reclaimed += rep.BytesReclaimed
	}
	if rotated == 0 || reclaimed == 0 {
		t.Fatalf("dead segment not sealed and reclaimed: rotated %d reclaimed %d", rotated, reclaimed)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// Quiet time is the segment file's: a restart neither resets it nor needs a
// record of it, and the first passes after the restart seal a paid segment.
func TestDF85RentSurvivesRestart(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 40 {
		df85Put(t, s, want, fmt.Sprintf("k%03d", i), df72Text(i, 8<<10))
	}
	opt := df72TestOpts()
	rep := df85Pass(t, s, opt)
	if rep.RotateDue == nil {
		t.Fatalf("no due time: %+v", rep)
	}
	wait := time.Until(*rep.RotateDue)
	mustOK(t, s.Close()) // below segMinSealBytes: kept open across the restart
	before, err := os.ReadDir(dir)
	mustOK(t, err)
	df85Age(t, dir, "segments", wait+time.Minute)
	s = b4OpenMaint(t, dir)
	if n := df85Sealed(s); n != 0 {
		t.Fatalf("close sealed a small segment: %d packs", n)
	}
	var rotated int64
	for range 2 {
		rotated += df85Pass(t, s, opt).RotatedBytes
	}
	if rotated == 0 {
		t.Fatal("paid segment not sealed within two passes of a restart")
	}
	after, err := os.ReadDir(dir)
	mustOK(t, err)
	had := map[string]bool{"packs": true} // made by the first pack
	for _, e := range before {
		had[e.Name()] = true
	}
	for _, e := range after {
		if !had[e.Name()] {
			t.Fatalf("store root gained %s across the rotation", e.Name())
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// The scheduled runner's idle gate skips an idle store until a small
// segment's rent falls due, then lets the pass that seals it run.
func TestDF85IdleGateWakesWhenDue(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	defer func(v float64) { segRotateRentHours = v }(segRotateRentHours)
	segRotateRentHours = 2e-4 // a ~200 KB gain falls due in a few seconds
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 40 {
		df85Put(t, s, want, fmt.Sprintf("k%03d", i), df72Text(i, 8<<10))
	}
	opt := df72TestOpts()
	var rep MaintReport
	for range 3 {
		if rep = df85Pass(t, s, opt); s.maintIdleAt.Load() != nil {
			break
		}
	}
	k := s.maintIdleAt.Load()
	if k == nil || rep.RotateDue == nil || !k.due.Equal(*rep.RotateDue) {
		t.Fatalf("idle state does not carry the due time: %+v %+v", k, rep)
	}
	if time.Until(k.due) < 200*time.Millisecond {
		t.Skipf("due too soon to observe the gate (%v)", time.Until(k.due))
	}
	if !s.maintIdle() {
		t.Fatal("store not idle before its segment fell due")
	}
	deadline := time.Now().Add(time.Minute)
	for s.maintIdle() {
		if time.Now().After(deadline) {
			t.Fatal("idle gate never opened")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if time.Now().Before(k.due) {
		t.Fatal("gate opened before the due time")
	}
	if rep = df85Pass(t, s, opt); rep.RotatedBytes == 0 {
		t.Fatalf("pass after the due time did not seal: %+v", rep)
	}
}

// Operator opt-outs stay off: without RecompressRaw (or Repack, or Compress)
// no small segment is priced or sealed and no small pack is merged; Close
// still leaves a small segment open.
func TestDF85OptOutStaysOff(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	for _, off := range []string{"raw", "repack", "compress"} {
		t.Run(off, func(t *testing.T) {
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			mustOK(t, s.CreateBucket("b"))
			want := map[string][]byte{}
			for j := range smallMergeFanIn + 2 { // small sealed packs
				for i := range 3 {
					df85Put(t, s, want, fmt.Sprintf("p%02d-%d", j, i), df72Text(j*10+i, 6<<10))
				}
				s.sealSegments()
			}
			for i := range 40 {
				df85Put(t, s, want, fmt.Sprintf("k%03d", i), df72Text(i, 8<<10))
			}
			packs := df85Sealed(s)
			opt := df72TestOpts()
			switch off {
			case "raw":
				opt.RecompressRaw = false
			case "repack":
				opt.Repack = false
			case "compress":
				opt.Compress = false
			}
			df85Pass(t, s, opt)
			df85Age(t, dir, "segments", 10000*time.Hour)
			for range 3 {
				if rep := df85Pass(t, s, opt); rep.RotatedBytes != 0 || rep.RotateDue != nil || rep.SmallMerged != 0 || rep.PacksWritten != 0 {
					t.Fatalf("opted-out pass sealed, priced or merged: %+v", rep)
				}
			}
			if n := df85Sealed(s); n != packs {
				t.Fatalf("packs %d -> %d with %s off", packs, n, off)
			}
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
			if n := df85Sealed(s); n != packs {
				t.Fatalf("close sealed the small segment: %d -> %d packs", packs, n)
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// Small sealed packs, each compressed on its own as a quiet small segment's
// pack is, merge eight at a time in seal order, so fewer than eight remain;
// current objects, an overwritten version kept by a snapshot and deleted
// objects it keeps read back exactly, and the store settles.
func TestDF85SmallPackMerge(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts packs of CDC chunks
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	opt := df72TestOpts()
	merged, most := 0, 0
	settle := func() {
		t.Helper()
		for range 8 {
			rep := df85Pass(t, s, opt)
			merged += rep.SmallMerged
			if rep.foundNothing() {
				return
			}
		}
		t.Fatal("passes did not settle")
	}
	var snapID string
	snapWant := map[string][]byte{}
	for j := range 3*smallMergeFanIn + 2 {
		for i := range 3 {
			df85Put(t, s, want, fmt.Sprintf("p%02d-%d", j, i), df72Text(j*10+i, 6<<10))
		}
		if j%5 == 4 { // overwrite: the older version dies in an earlier pack
			df85Put(t, s, want, fmt.Sprintf("p%02d-0", j-2), df72Text(1000+j, 6<<10))
		}
		s.sealSegments()
		settle()
		most = max(most, df85Sealed(s))
		if j == smallMergeFanIn+1 {
			entries, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			snapID = newUUIDv7()
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID,
				CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
			for k, b := range want {
				snapWant[k] = b
			}
			for i := range 4 { // deleted after the snapshot: kept by it
				k := fmt.Sprintf("p%02d-1", i)
				mustOK(t, s.DeleteObject("b", k))
				delete(want, k)
			}
			df85Put(t, s, want, "p01-0", df72Text(2000, 6<<10)) // the snapshot keeps the old one
		}
	}
	if n := df85Sealed(s); merged < 2*smallMergeFanIn || n >= smallMergeFanIn || most > smallMergeFanIn+1 {
		t.Fatalf("merge: %d merged, %d packs at the end, %d at most", merged, n, most)
	}
	for k, b := range want {
		if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s after merges: %v", k, err)
		}
	}
	d, err := s.readSnapshot(snapID)
	mustOK(t, err)
	if len(d.Entries) != len(snapWant) {
		t.Fatalf("snapshot holds %d entries, want %d", len(d.Entries), len(snapWant))
	}
	for _, e := range d.Entries {
		sha, err := decodeHexSHA256(e.ManifestSHA256)
		mustOK(t, err)
		man, err := s.readVerifiedManifest(e.ManifestUUID, sha)
		mustOK(t, err)
		got, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
		if err != nil || !bytes.Equal(got, snapWant[e.Key]) {
			t.Fatalf("snapshot %s after merges: %v", e.Key, err)
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// maintMergeSmall picks, per tier, the run of smallMergeFanIn packs
// consecutive in seal order with the fewest bytes, leaving out packs already
// selected; fewer than smallMergeFanIn small packs merge nothing.
func TestDF85MergeRunSelection(t *testing.T) {
	dir := t.TempDir()
	base := time.Now().Add(-100 * time.Hour)
	st := &packState{}
	var us []packUsage
	sizes := []int64{50, 60, 900, 40, 40, 40, 40, 40, 40, 40, 40, 70} // KB; index 2 a merged pack
	for i, kb := range sizes {
		p := filepath.Join(dir, fmt.Sprintf("p%02d", i))
		mustOK(t, os.WriteFile(p, nil, 0o644))
		at := base.Add(time.Duration(i) * time.Hour)
		mustOK(t, os.Chtimes(p, at, at))
		st.packs = append(st.packs, packInfo{id: fmt.Sprintf("id%02d", 11-i), path: p}) // IDs against time order
		us = append(us, packUsage{idx: int32(i), ID: fmt.Sprintf("id%02d", 11-i), Size: kb << 10, LiveRecords: 1})
	}
	var rep MaintReport
	sel := maintMergeSmall(st, us, nil, &rep)
	got := map[int32]bool{}
	for _, u := range sel {
		got[u.idx] = true
		if !u.optional || u.gain < segPackCost {
			t.Fatalf("merge source not discretionary or without gain: %+v", u)
		}
	}
	for i := 3; i <= 10; i++ {
		if !got[int32(i)] {
			t.Fatalf("run %v, want packs 3..10", got)
		}
	}
	if len(sel) != smallMergeFanIn || rep.SmallMerged != smallMergeFanIn {
		t.Fatalf("selected %d (%d)", len(sel), rep.SmallMerged)
	}
	// Packs 3..10 already selected (say, reclaimed): four remain, no run.
	if sel2 := maintMergeSmall(st, us, sel, &rep); len(sel2) != len(sel) {
		t.Fatalf("merged %d with fewer than %d free small packs", len(sel2)-len(sel), smallMergeFanIn)
	}
	if sel3 := maintMergeSmall(st, us[:smallMergeFanIn-1], nil, &rep); len(sel3) != 0 {
		t.Fatalf("merged %d of %d small packs", len(sel3), smallMergeFanIn-1)
	}
}

// A process killed anywhere in sealing a small quiet segment (seal written,
// synced, renamed, published) or in merging small packs (carried, condemned,
// swapped, drained, unlinked) loses no acknowledged object, verifies deep,
// and its passes after a restart converge.
func TestDF85CrashCuts(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts segments and packs of CDC chunks
	cuts := map[string][]string{
		"rotate": {hookSegSealWritten, hookSegSealSynced, hookSegBeforeRename, hookSegAfterRename, hookSegSealed},
		"merge": {hookPackValidated, hookPackAfterRename, hookMaintCarried, hookMaintCondemned, hookMaintSwapped,
			hookMaintDrained, hookMaintBeforePackUnlink, hookMaintRetired},
	}
	for _, mode := range []string{"rotate", "merge"} {
		for _, point := range cuts[mode] {
			t.Run(mode+"/"+point, func(t *testing.T) {
				dir := t.TempDir()
				s := b4OpenMaint(t, dir)
				mustOK(t, s.CreateBucket("b"))
				want := map[string][]byte{}
				opt := df72TestOpts()
				if mode == "merge" { // smallMergeFanIn compressed small packs, the last compressed alone
					for j := range smallMergeFanIn {
						for i := range 3 {
							df85Put(t, s, want, fmt.Sprintf("p%02d-%d", j, i), df72Text(j*10+i, 6<<10))
						}
						s.sealSegments()
						df85Pass(t, s, opt)
					}
				}
				for i := range 40 {
					df85Put(t, s, want, fmt.Sprintf("k%03d", i), df72Text(100+i, 8<<10))
				}
				if mode == "rotate" {
					df85Pass(t, s, opt)
				} else if n := df85Sealed(s); n != smallMergeFanIn {
					t.Fatalf("setup merged early: %d packs", n)
				}
				mustOK(t, s.Close())
				if mode == "rotate" {
					df85Age(t, dir, "segments", 10000*time.Hour)
				}
				cmd := exec.Command(os.Args[0], "-test.run=^TestDF85HelperProcess$", "-test.timeout=300s")
				cmd.Env = append(os.Environ(), "ZS3_DF85_DIR="+dir, "ZS3_DF85_POINT="+point)
				out, err := cmd.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 93 {
					t.Fatalf("cut not reached: %v\n%s", err, out)
				}
				b4Verify(t, dir, want)
				s = b4OpenMaint(t, dir)
				df85Age(t, dir, "segments", 10000*time.Hour)
				settled := false
				for range 6 {
					if rep := df85Pass(t, s, opt); rep.foundNothing() && rep.RotatedBytes == 0 {
						settled = true
						break
					}
				}
				if !settled {
					t.Fatal("passes after the cut do not converge")
				}
				if n := df85Sealed(s); n >= smallMergeFanIn {
					t.Fatalf("%d sealed packs after recovery", n)
				}
				mustOK(t, s.Close())
				b4Verify(t, dir, want)
			})
		}
	}
}

func TestDF85HelperProcess(t *testing.T) {
	dir, point := os.Getenv("ZS3_DF85_DIR"), os.Getenv("ZS3_DF85_POINT")
	if dir == "" {
		return
	}
	var inPass atomic.Bool
	testHook = func(p string) {
		if p == point && inPass.Load() {
			os.Exit(93)
		}
	}
	s := b4OpenMaint(t, dir)
	inPass.Store(true)
	for range 3 { // after a restart the first look at a segment only prices it
		_, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
	}
	t.Fatalf("passes finished without reaching %s", point)
}
