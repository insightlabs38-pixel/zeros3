package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// DF46: deterministic cold layout (packLead order) and cold carry -- a cold
// replacement that keeps a source pack's dictionary copies that pack's LZRC
// records unchanged, and source dictionary families stay in batches of their own.

// df46ColdRecords maps every LZRC record (codec 6) of the cold packs to its stored
// payload, and lists the cold packs' dictionary digests.
func df46ColdRecords(t *testing.T, s *Store) (map[[32]byte][]byte, map[[32]byte]bool) {
	t.Helper()
	recs, dicts := map[[32]byte][]byte{}, map[[32]byte]bool{}
	for _, p := range s.packSnap().packs {
		if p.tier != tierCold {
			continue
		}
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			switch e.codec {
			case packCodecNative:
				recs[e.sha] = slices.Clone(b[e.off : e.off+uint64(e.stored)])
			case packCodecNativeDict:
				if int(e.logical) <= nativeDictMaxBytes && !bytes.HasPrefix(b[e.off:], []byte(nativeDictCopyMagic)) {
					dicts[e.sha] = true
				}
			}
		}
	}
	return recs, dicts
}

// df46Gone picks the deleted keys: about 1 in 20 (light: the family keeps its
// dictionary outright) or 1 in 2 (heavy: the guarded DF33 trials decide).
func df46Gone(k string, heavy bool) bool {
	if heavy {
		return k[len(k)-1]%2 == 0
	}
	return k[len(k)-1] == '0' && k[len(k)-2]%2 == 0
}

// df46Shrink deletes objects (df46Gone), drops history, collects and repacks
// the cold tier; it returns the repack's result.
func df46Shrink(t *testing.T, dir string, objs map[string][]byte, heavy bool) RepackResult {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range slices.Sorted(func(y func(string) bool) {
		for k := range objs {
			if !y(k) {
				return
			}
		}
	}) {
		if df46Gone(k, heavy) {
			if err := s.DeleteObject("b", k); err != nil {
				t.Fatal(err)
			}
			delete(objs, k)
		}
	}
	s.maintPruneHistory(0)
	s.Close()
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	return b5Repack(t, dir, repackOptions{Tier: "cold"})
}

// TestDF46ColdCarryTransports: after deletes, a cold repack keeps the source
// pack's dictionary and copies every surviving LZRC record byte for byte; reads,
// verify -deep and a reopen with cold caches are exact; with cold carry off the
// same content is re-encoded (the M1-only arm) and reads identically.
func TestDF46ColdCarryTransports(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // asserts physical cold records and dictionaries
	for _, c := range []struct{ on, heavy bool }{{true, false}, {false, false}, {true, true}} {
		on, heavy := c.on, c.heavy
		t.Run(fmt.Sprint("carry=", on, ",heavy=", heavy), func(t *testing.T) {
			saved := coldCarryEnabled
			coldCarryEnabled = on
			defer func() { coldCarryEnabled = saved }()
			objs := df33SmallObjects(400)
			if !heavy {
				// Deleted objects hold bytes no dictionary sampled, so the kept one
				// passes DF47's dead screen and live cover (TestDF47KeepRefusedForDeletedBytes).
				objs = df47Covered(objs, false)
			}
			dir := df23Native(t, objs)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			before, dicts := df46ColdRecords(t, s)
			s.Close()
			if len(before) == 0 || len(dicts) == 0 {
				t.Fatalf("no cold LZRC records (%d) or dictionary (%d)", len(before), len(dicts))
			}
			res := df46Shrink(t, dir, objs, heavy)
			df33ResetDicts()
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			after, dictsAfter := df46ColdRecords(t, s)
			same := 0
			for sum, p := range after {
				if q, ok := before[sum]; ok && bytes.Equal(p, q) {
					same++
				}
			}
			if on && heavy {
				// half the records gone: the guarded trials chose a fresh
				// dictionary here, so nothing was copied (deterministic fixture).
				if res.DictsKept != 0 || res.RecordsTransported != 0 {
					t.Fatalf("heavy deletion kept %d dictionaries, transported %d", res.DictsKept, res.RecordsTransported)
				}
			} else if on {
				// Data records keep their dictionary; the manifests leave the mixed
				// source pack for a pack of their own, too small for its dictionary.
				if res.RecordsTransported == 0 || res.DictsKept == 0 || res.RecordsTransported != same || 2*same < len(after) {
					t.Fatalf("transported %d, dictionaries kept %d; %d of %d records unchanged", res.RecordsTransported, res.DictsKept, same, len(after))
				}
				kept := 0
				for d := range dictsAfter {
					if dicts[d] {
						kept++
					}
				}
				if kept != res.DictsKept {
					t.Fatalf("%d source dictionaries survive, %d reported kept", kept, res.DictsKept)
				}
			} else if res.RecordsTransported != 0 || res.DictsKept != 0 {
				t.Fatalf("carry off: transported %d, kept %d", res.RecordsTransported, res.DictsKept)
			}
			b5CheckAll(t, s, objs)
			if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
				t.Fatalf("verify -deep: %v %v", err, vr.Issues)
			}
		})
	}
}

// df46Carry builds a coldCarry over the cold packs of the store in dir, whose
// files are first copied (so a test can damage them) to dir/df46-*.
func df46Carry(t *testing.T, dir string, damage func(path string, entries []packEntry)) (*coldCarry, map[[32]byte][]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	recs, _ := df46ColdRecords(t, s)
	live := map[string]bool{}
	for sum := range recs {
		live[hex.EncodeToString(sum[:])] = true
	}
	st := s.packSnap()
	var doomed []packUsage
	entries, paths := map[int32][]packEntry{}, map[int32]string{}
	for i, p := range st.packs {
		if p.tier != tierCold {
			continue
		}
		_, es, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p.path)
		cp := filepath.Join(t.TempDir(), fmt.Sprintf("df46-%d", i))
		if err := os.WriteFile(cp, b, 0o644); err != nil {
			t.Fatal(err)
		}
		if damage != nil {
			damage(cp, es)
		}
		doomed = append(doomed, packUsage{idx: int32(i), tier: tierCold, ID: p.id})
		entries[int32(i)], paths[int32(i)] = es, cp
	}
	return newColdCarry(doomed, entries, paths, liveSetFromMap(live), nil, true, false), recs
}

func df46Flip(t *testing.T, path string, off int64) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b [1]byte
	f.ReadAt(b[:], off)
	b[0] ^= 0x40
	f.WriteAt(b[:], off)
}

// TestDF46ColdCarryRefusesDamage: a transported payload is decoded and checked
// against its digest, and a kept dictionary must decode to its digest: a damaged
// record or dictionary stream is a miss (the ordinary read and encode path),
// never a copied payload; intact records of the same pack still transport; a
// dictionary other than the one keepDict loaded never transports.
func TestDF46ColdCarryRefusesDamage(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // damages a physical LZRC record and asserts dictionary transport
	objs := df33SmallObjects(300)
	dir := df23Native(t, objs)
	var victim [32]byte
	cc, recs := df46Carry(t, dir, func(path string, es []packEntry) {
		for _, e := range es {
			if victim != ([32]byte{}) {
				return // one damaged record in all
			}
			if e.codec == packCodecNative && e.stored > packBlockHeader+64 {
				victim = e.sha
				df46Flip(t, path, int64(e.off)+int64(e.stored)-8)
				return
			}
		}
	})
	defer cc.close()
	var batch []compactCandidate
	for sum := range recs {
		batch = append(batch, compactCandidate{sum: sum, size: int64(cc.recs[sum].e.logical)})
	}
	slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	d, ok := cc.keepDict(batch, func([32]byte) ([]byte, error) { return nil, os.ErrNotExist })
	if !ok || d == nil {
		t.Fatalf("intact dictionary not kept: %v %v", d, ok)
	}
	n := 0
	for _, c := range batch {
		p, _, _, ok := cc.transport(c.sum, d, nativeBlockLog)
		if c.sum == victim || cc.recs[c.sum].dict != d.sha {
			if ok {
				t.Fatalf("record %x (damaged: %v) of another dictionary family transported", c.sum[:6], c.sum == victim)
			}
			continue
		}
		if !ok || !bytes.Equal(p, recs[c.sum]) {
			t.Fatalf("intact record %x: ok %v", c.sum[:6], ok)
		}
		n++
	}
	if n == 0 || victim == ([32]byte{}) || cc.recs[victim].dict != d.sha && cc.recs[victim].dict != ([32]byte{}) && len(cc.dicts) < 2 {
		t.Fatal("nothing transported or no victim")
	}
	other := &packDict{sha: d.sha, data: d.data, stream: d.stream, model: d.model}
	for _, c := range batch {
		if _, _, _, ok := cc.transport(c.sum, other, nativeBlockLog); ok {
			t.Fatal("transported under a dictionary keepDict did not load")
		}
		if _, _, _, ok := cc.transport(c.sum, d, nativeBlockLog+1); ok {
			t.Fatal("transported across block sizes")
		}
	}

	// A damaged dictionary stream: no dictionary is kept, nothing transports.
	cc2, _ := df46Carry(t, dir, func(path string, es []packEntry) {
		for _, e := range es {
			if e.codec == packCodecNativeDict {
				df46Flip(t, path, int64(e.off)+int64(e.stored)/2)
				return
			}
		}
	})
	defer cc2.close()
	if d, ok := cc2.keepDict(batch, func([32]byte) ([]byte, error) { return nil, os.ErrNotExist }); ok {
		t.Fatalf("a damaged dictionary was kept: %v", d)
	}
}

// TestDF46Families: records of one source dictionary family of at least min
// logical bytes form their own group, in order; smaller families and records
// without a cold source share the first group.
func TestDF46Families(t *testing.T) {
	k := func(i byte) [32]byte { return [32]byte{i} }
	cc := &coldCarry{recs: map[[32]byte]coldCarryRec{}}
	da, db, dc := [32]byte{0xa}, [32]byte{0xb}, [32]byte{0xc}
	var g []compactCandidate
	for i := byte(1); i <= 30; i++ {
		var d [32]byte
		switch {
		case i <= 10:
			d = da
		case i <= 20:
			d = db
		case i <= 22:
			d = dc
		}
		if i <= 22 {
			cc.recs[k(i)] = coldCarryRec{dict: d}
		}
		g = append(g, compactCandidate{sum: k(i), size: 100})
	}
	out := cc.families(g, 1000, 0)
	if len(out) != 3 || len(out[0]) != 10 || len(out[1]) != 10 || len(out[2]) != 10 ||
		out[1][0].sum != k(1) || out[2][0].sum != k(11) || out[0][0].sum != k(21) {
		t.Fatalf("groups %d: %v", len(out), out)
	}
	if out := cc.families(g, 2000, 0); len(out) != 1 || len(out[0]) != 30 || out[0][0].sum != k(1) {
		t.Fatalf("no family reaches min: %d groups", len(out))
	}
	if out := cc.families(g, 1000, 1); len(out) != 1 { // records with no stored bytes: consolidation's floor merges them
		t.Fatalf("stored floor: %d groups", len(out))
	}
	only := g[:10]
	if out := cc.families(only, 1, 0); len(out) != 1 || len(out[0]) != 10 {
		t.Fatalf("one family: %v", out)
	}
}

// TestDF46PackLead: the lead is the first live data record in physical order,
// skipping dictionaries and records data rejects.
func TestDF46PackLead(t *testing.T) {
	es := []packEntry{{sha: [32]byte{9}, codec: packCodecNativeDict}, {sha: [32]byte{5}, codec: packCodecNative}, {sha: [32]byte{3}, codec: packCodecRaw}, {sha: [32]byte{1}, codec: packCodecRaw}}
	if l := packLead(es, func(s [32]byte) bool { return s != [32]byte{5} }); l != ([32]byte{3}) {
		t.Fatalf("lead %x", l[:1])
	}
	if l := packLead(es, func([32]byte) bool { return false }); l != ([32]byte{}) {
		t.Fatalf("no data: lead %x", l[:1])
	}
}

// TestDF46ColdLayoutDeterministic: two stores ingest the same objects into the
// same sealed segments (their manifests differ in timestamps, so their pack IDs
// and ID order differ), and a cold rebalance into small packs gives the same
// cold packs, byte for byte (DF46 Phase A: the layout used to follow pack-ID
// order). Not covered: a maintenance repack between them, whose batch cuts count
// manifest bytes, which differ with the timestamps (DF46 LEDGER D46-D9).
func TestDF46ColdLayoutDeterministic(t *testing.T) {
	g1CDCSpecific(t, "layout") // compares physical cold packs
	objs := df33SmallObjects(500)
	keys := slices.Sorted(func(y func(string) bool) {
		for k := range objs {
			if !y(k) {
				return
			}
		}
	})
	build := func() []string {
		dir := t.TempDir()
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		for i, k := range keys {
			if _, err := s.PutObject("b", k, objs[k], "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			if i%50 == 49 {
				s.sealSegments()
			}
		}
		s.Close()
		if _, err := tierInit(dir, tierCold); err != nil {
			t.Fatal(err)
		}
		if _, err := tierPolicySet(dir, tierPolicyRule{Scope: "current", Tier: "cold"}); err != nil {
			t.Fatal(err)
		}
		if _, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 700 << 10, Compress: true}); err != nil {
			t.Fatal(err)
		}
		names, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*"+packFileSuffix))
		for i := range names {
			names[i] = filepath.Base(names[i])
		}
		slices.Sort(names)
		s, err = OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		b5CheckAll(t, s, objs)
		return names
	}
	a, b := build(), build()
	if len(a) < 1 || !slices.Equal(a, b) {
		t.Fatalf("cold packs differ between identical ingests:\n%v\n%v", a, b)
	}
}

// TestDF46ColdCarryKill: a real process SIGKILL while a cold repack transports
// records (mid-staging, before publication, after the rename, before the first
// source pack is removed) leaves every surviving object exact and verify -deep
// clean; the next repack still keeps the dictionary and transports.
func TestDF46ColdCarryKill(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // asserts transported cold records
	opt := repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}
	if cut := os.Getenv("ZEROS3_DF46_KILL"); cut != "" {
		n, _ := strconv.Atoi(os.Getenv("ZEROS3_DF46_KILL_AT"))
		testHook = func(point string) {
			if point == cut {
				if n--; n <= 0 {
					syscall.Kill(os.Getpid(), syscall.SIGKILL)
				}
			}
		}
		_, err := repackStore(os.Getenv("ZEROS3_DF46_STORE"), opt)
		t.Fatalf("missed the requested cut: %v", err)
	}
	for _, c := range []struct {
		cut string
		at  int
	}{{hookPackRecordWritten, 60}, {hookPackBeforePublish, 1}, {hookPackAfterRename, 1}, {hookBeforePackDelete, 1}} {
		t.Run(c.cut, func(t *testing.T) {
			objs := df47Covered(df33SmallObjects(400), false) // see TestDF46ColdCarryTransports
			dir := df23Native(t, objs)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			for k := range objs {
				if df46Gone(k, false) {
					if err := s.DeleteObject("b", k); err != nil {
						t.Fatal(err)
					}
					delete(objs, k)
				}
			}
			s.maintPruneHistory(0)
			s.Close()
			if _, err := gcCollect(dir, true); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF46ColdCarryKill$")
			child.Env = append(os.Environ(), "ZEROS3_DF46_KILL="+c.cut, "ZEROS3_DF46_KILL_AT="+strconv.Itoa(c.at), "ZEROS3_DF46_STORE="+dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", c.cut, err, out)
			}
			check := func() {
				df33ResetDicts()
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				b5CheckAll(t, s, objs)
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
				}
			}
			check()
			res, err := repackStore(dir, opt)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := gcCollect(dir, true); err != nil {
				t.Fatal(err)
			}
			check()
			if c.cut != hookBeforePackDelete && c.cut != hookPackAfterRename && res.RecordsTransported == 0 {
				t.Fatalf("the repack after the kill transported nothing: %+v", res)
			}
		})
	}
}

// TestDF46ConsolidationNotSplit: with consolidation on, small cold packs merge
// (their families are under its stored-bytes floor) and a second pass finds
// nothing to do; family batching never splits what consolidation merged.
func TestDF46ConsolidationNotSplit(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts physical cold packs
	objs := df33SmallObjects(600)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, objs)
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	b5Repack(t, dir, repackOptions{Tier: "cold", TargetBytes: 256 << 10})
	count := func() int {
		names, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*"+packFileSuffix))
		return len(names)
	}
	before := count()
	if before < 3 {
		t.Fatalf("%d cold packs; the fixture needs several", before)
	}
	opt := repackOptions{Tier: "cold", TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true, ConsolidateBelow: 1 << 20, ConsolidateMin: 2}
	if _, err := repackStore(dir, opt); err != nil {
		t.Fatal(err)
	}
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	after := count()
	if after >= before {
		t.Fatalf("consolidation left %d of %d cold packs", after, before)
	}
	res, err := repackStore(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	if res.PacksWritten != 0 && count() != after {
		t.Fatalf("second pass rewrote: %+v", res)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

// TestDF46SelectKeep: without a kept dictionary the selection is DF33's; a kept
// dictionary is trial coded and wins with a large enough credit, and is never
// chosen when it loses by more than its credit.
func TestDF46SelectKeep(t *testing.T) {
	b, read := df33Batch(df33Values(df33BigObjects(600)))
	base := selectNativeDict(b, read, nativeDictMaxBytes)
	if d := selectNativeDictKeep(b, read, nativeDictMaxBytes, nil, 0); d == nil || base == nil || d.sha != base.sha {
		t.Fatalf("no kept dictionary changed the choice: %v %v", d, base)
	}
	other, oread := df33Batch(df33Values(df33SmallObjects(300)))
	keep := selectNativeDict(other, oread, nativeDictMaxBytes) // chosen for other data
	if keep == nil {
		t.Fatal("no dictionary for the other batch")
	}
	if d := selectNativeDictKeep(b, read, nativeDictMaxBytes, keep, 1<<40); d != keep {
		t.Fatal("a kept dictionary with an overwhelming credit lost")
	}
	if d := selectNativeDictKeep(b, read, nativeDictMaxBytes, keep, 0); d == keep || d == nil || d.sha != base.sha {
		t.Fatalf("a mismatched kept dictionary without credit was chosen: %v", d)
	}
}
