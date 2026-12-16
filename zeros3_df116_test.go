package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// DF116: ZN7 construction admission. Containers that cannot meet a profile's read budgets are not encoded
// (zn7Settle / zn7MayMeetBudget), and checkpoints stored one key per step are offered containers over
// same-layout models of other keys (zn7FamilyNear), keeping the family's newest member at its own record.

// df116Steps stores the float checkpoints of zn7Versions under one key per step (a cross-key series).
func df116Steps(t *testing.T, n int) (*authLab, []string, [][]byte) {
	l := newAuthLab(t)
	vs := zn7Versions(311, n)
	var keys []string
	for i, v := range vs {
		k := fmt.Sprintf("run/step%03d/model.safetensors", i)
		l.put(k, v)
		keys = append(keys, k)
	}
	l.reclaim()
	return l, keys, vs
}

// df116ReadAll reads every key whole and at the DF110 range set and compares with the original bytes.
func df116ReadAll(t *testing.T, l *authLab, keys []string, vs [][]byte) {
	t.Helper()
	for i, k := range keys {
		_, man, err := l.s.HeadObject("b", k)
		if err != nil {
			t.Fatal(err)
		}
		for _, rg := range append(df110RangeSet(vs[i], uint64(i)), [2]int64{0, int64(len(vs[i])) - 1}) {
			got, err := df110Read(l.s, man, rg[0], rg[1])
			if err != nil || !bytes.Equal(got, vs[i][rg[0]:rg[1]+1]) {
				t.Fatalf("%s range %d-%d: %v (%d bytes)", k, rg[0], rg[1], err, len(got))
			}
		}
	}
}

// TestDF116ZN7BudgetScreenExact is the differential oracle of the screen: over read and whole budgets from
// unreachable to slack, on a one-key history and a cross-key series, the plan with the screen equals the plan
// that encodes every container (objective, bytes, deltas), and the screen holds back at least one container
// somewhere and none where the budget is slack.
func TestDF116ZN7BudgetScreenExact(t *testing.T) {
	type budget struct {
		profile       string
		sparse, whole float64
	}
	budgets := []budget{{"hot", 0, 0}, {"mixed", 1.5, 0}, {"mixed", 3, 0}, {"mixed", 8, 0}, {"mixed", 50, 0},
		{"mixed", 0, 1.5}, {"mixed", 0, 3}, {"mixed", 0, 10}, {"mixed", 4, 4}, {"archive", 2.5, 2}, {"archive", 1e6, 1e6}}
	for _, layout := range []string{"key", "steps"} {
		var l *authLab
		if layout == "key" {
			l, _ = df110History(t)
		} else {
			l, _, _ = df116Steps(t, 4)
		}
		screened, slack := 0, false
		for _, b := range budgets {
			plan := func(noScreen bool) OptimizeReport {
				p := defaultServeOptimizePolicy()
				p.Apply = false
				p.Profile, p.ReadBudget, p.WholeBudget = b.profile, b.sparse, b.whole
				rgZN7NoScreen = noScreen
				rep, err := l.s.AuthorityOptimize(context.Background(), p)
				rgZN7NoScreen = false
				if err != nil {
					t.Fatalf("%s %+v: %v", layout, b, err)
				}
				return rep
			}
			on, off := plan(false), plan(true)
			if math.Abs(on.Planned.Objective-off.Planned.Objective) > 1e-6*math.Max(1, off.Planned.Objective) ||
				on.Planned.Bytes != off.Planned.Bytes || on.Planned.Deltas != off.Planned.Deltas {
				t.Fatalf("%s %+v: the screen changed the plan: %+v vs %+v (zn7 %+v)", layout, b, on.Planned, off.Planned, on.ZN7)
			}
			var n int
			if on.ZN7 != nil {
				n = on.ZN7.Screened
			}
			if off.ZN7 == nil || off.ZN7.Screened != 0 || off.ZN7.Options+off.ZN7.CacheHits == 0 {
				t.Fatalf("%s %+v: the control screened or offered nothing: %+v", layout, b, off.ZN7)
			}
			screened += n
			if b.sparse >= 1e6 {
				slack = n == 0 && on.ZN7 != nil && on.ZN7.Options+on.ZN7.CacheHits == off.ZN7.Options+off.ZN7.CacheHits
			}
			t.Logf("%s %+v: screened %d, objective %.0f, deltas %d", layout, b, n, on.Planned.Objective, on.Planned.Deltas)
		}
		if screened == 0 || !slack {
			t.Fatalf("%s: screened %d over the sweep, slack budget unscreened %v", layout, screened, slack)
		}
	}
}

// TestDF116ZN7Family: a checkpoint series stored one key per step gets containers over its neighbours; the
// newest step keeps its own record; every step reads exactly through reclaim, reopen and deep verify; a second
// pass is a no-op; deleting a step another one is coded against keeps the reads exact; without family
// nomination nothing is offered (the pre-DF116 behaviour).
func TestDF116ZN7Family(t *testing.T) {
	l0, _, _ := df116Steps(t, 4)
	rgZN7NoFamily = true
	rep, err := l0.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false))
	rgZN7NoFamily = false
	if err != nil || zn7Containers(t, l0.s) != 0 || (rep.ZN7 != nil && rep.ZN7.Options != 0) {
		t.Fatalf("control: %v, containers %d, stats %+v", err, zn7Containers(t, l0.s), rep.ZN7)
	}

	l, keys, vs := df116Steps(t, 4)
	rep, err = l.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false))
	if err != nil || rep.Failed != 0 {
		t.Fatalf("optimize: %v failed %d", err, rep.Failed)
	}
	n := zn7Containers(t, l.s)
	if n == 0 || rep.ZN7 == nil || rep.ZN7.Family == 0 {
		t.Fatalf("no family container: %d, stats %+v", n, rep.ZN7)
	}
	newest := keys[len(keys)-1]
	for _, ch := range rep.Changes {
		if ch.Key == newest && ch.To != "cdc" {
			t.Fatalf("the newest step changed form: %+v", ch)
		}
	}
	t.Logf("containers %d, stats %+v, prepared %d", n, *rep.ZN7, rep.PreparedEncodes)
	for _, ch := range rep.Changes {
		if ch.To == "zn7" && ch.Depth >= 2 && rep.PreparedEncodes == 0 {
			t.Fatalf("a container over a changed base was encoded after its base moved: %+v", rep.Changes)
		}
	}
	df116ReadAll(t, l, keys, vs)
	l.verifyOK("family")
	l.reclaim()
	l.close()
	l.open()
	df116ReadAll(t, l, keys, vs)
	again, err := l.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false))
	if err != nil || again.Applied != 0 || again.Failed != 0 || zn7Containers(t, l.s) != n {
		t.Fatalf("second pass: %v applied %d failed %d", err, again.Applied, again.Failed)
	}
	// Transfer the oldest step (a container whose bases are other keys' objects) to a peer: refused without
	// the zn7 feature, exact on a peer with it.
	sum := sha256.Sum256(vs[0])
	var wire bytes.Buffer
	if err := l.s.ExportAuthorityClosureFor(sum, l.s.AuthorityCaps(), nil, &wire); err != nil {
		t.Fatal(err)
	}
	noZN7 := l.s.AuthorityCaps()
	noZN7.Features = slices.DeleteFunc(slices.Clone(noZN7.Features), func(f string) bool { return f == authZN7Feature })
	if err := l.s.ExportAuthorityClosureFor(sum, noZN7, nil, io.Discard); err == nil {
		t.Fatal("a container closure exported to a peer without the zn7 feature")
	}
	dst := newAuthLab(t)
	if err := dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())); err != nil {
		t.Fatal(err)
	}
	dst.put(keys[0], vs[0])
	df116ReadAll(t, dst, keys[:1], vs[:1])
	dst.verifyOK("imported")
	dst.close()
	// Delete a middle step: a container naming it keeps it as a base.
	if err := l.s.DeleteObject("b", keys[1]); err != nil {
		t.Fatal(err)
	}
	l.reclaim()
	rest := []string{keys[0], keys[2], keys[3]}
	restV := [][]byte{vs[0], vs[2], vs[3]}
	df116ReadAll(t, l, rest, restV)
	l.verifyOK("after delete")
	if _, err := l.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false)); err != nil {
		t.Fatal(err)
	}
	l.reclaim()
	l.close()
	l.open()
	df116ReadAll(t, l, rest, restV)
	l.verifyOK("replanned")
}

// TestDF116RawSampleSlices: a fully raw pack of 192 KiB records alternating incompressible bytes and skewed planes
// (a model representation's mantissa and exponent planes) is estimated within reach of its true saving, and the
// screen admits its rewrite; sampling whole records read one record of the pack (the DF72 sampler, logged).
func TestDF116RawSampleSlices(t *testing.T) {
	l := newAuthLab(t)
	r := rand.New(rand.NewPCG(116, 1))
	p := l.s.newPackSink(64 << 20)
	live := map[string]bool{}
	for i := range 128 {
		rec := make([]byte, 192<<10)
		if i%2 == 0 {
			for j := range rec {
				rec[j] = byte(r.Uint32())
			}
		} else {
			rec = df110Planes(uint64(i), 192<<10)
		}
		sum := sha256.Sum256(rec)
		live[fmt.Sprintf("%x", sum)] = true
		if err := p.Put(sum, rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Flush(); err != nil {
		t.Fatal(err)
	}
	ls := liveSetFromMap(live)
	st := l.s.packSnap()
	var checked int
	for _, u := range l.s.packUsagesLive(ls) {
		if !u.rawCandidate() || st.packs[u.idx].open || u.LiveRecords < 8 {
			continue
		}
		_, es, err := loadPackFile(st.packs[u.idx].path)
		if err != nil {
			t.Fatal(err)
		}
		sm := newRawSampler(st, ls, 0)
		var logical, saved int64
		for _, e := range es {
			data, err := st.readPackedH(e.sha, packLoc{pack: u.idx, tier: u.tier, codec: e.codec, logical: e.logical, stored: e.stored, off: e.off}, &sm.handles)
			if err != nil {
				t.Fatal(err)
			}
			logical += int64(len(data))
			if out, codec := sm.comp.encode(data); codec != packCodecRaw {
				saved += int64(len(data) - len(out))
			}
		}
		sm.close()
		truth := float64(saved) / float64(logical)
		est := func(whole bool) (float64, int64) {
			rawSampleWhole = whole
			defer func() { rawSampleWhole = false }()
			sm := newRawSampler(st, ls, 0)
			defer sm.close()
			f, err := sm.saving(u, rawPassSampleBytes)
			if err != nil {
				t.Fatal(err)
			}
			return f, sm.read
		}
		fs, rs := est(false)
		fw, rw := est(true)
		admit := func(f float64) bool { return float64(u.gainOf(f)) >= archiveMinBenefit*float64(u.Size) }
		t.Logf("pack %d records: true %.3f, slices %.3f (%d bytes read), whole records %.3f (%d bytes read)", len(es), truth, fs, rs, fw, rw)
		if math.Abs(fs-truth) > 0.2 || admit(fs) != admit(truth) || rs > rawSamplePackBytes {
			t.Fatalf("slice estimate %.3f (read %d) for a true saving of %.3f", fs, rs, truth)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no fully raw pack of the fixture")
	}
}

// TestDF116LooseCompressionPays: live loose files of 20-36 KiB whose filesystem slack alone never paid for
// packing (DF101's rule priced them raw) join a pack once their compression is counted; with the DF101
// pricing (maintLooseSampleOn=false) they stay loose, and incompressible files of the same sizes stay loose
// either way. Reads and deep verify stay exact.
func TestDF116LooseCompressionPays(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts loose chunk files
	for _, c := range []struct {
		name          string
		text, sampled bool
		packed        bool
	}{{"text", true, true, true}, {"text-df101", true, false, false}, {"random", false, true, false}} {
		t.Run(c.name, func(t *testing.T) {
			old := maintLooseSampleOn
			maintLooseSampleOn = c.sampled
			defer func() { maintLooseSampleOn = old }()
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			mustOK(t, s.CreateBucket("b"))
			want := map[string][]byte{}
			df85Put(t, s, want, "seed", df72Text(1, 2<<10))
			s.sealSegments()
			oldSeg := smallObjectSegments
			smallObjectSegments = false
			r := rand.New(rand.NewPCG(116, 2))
			for i := range 40 {
				n := 20<<10 + r.IntN(16<<10)
				b := df72Text(100+i, n)[:n]
				if !c.text {
					b = make([]byte, n)
					for j := range b {
						b[j] = byte(r.Uint32())
					}
				}
				df85Put(t, s, want, fmt.Sprintf("k%03d", i), b)
			}
			smallObjectSegments = oldSeg
			before := df101LiveLoose(t, s, dir)
			if before < 40 {
				t.Fatalf("fixture has %d live loose files", before)
			}
			df101Age(t, dir, 1000*time.Hour)
			rep := df85Pass(t, s, df72TestOpts())
			left := df101LiveLoose(t, s, dir)
			t.Logf("%s: %d live loose files, packed %d, %d left", c.name, before, rep.LoosePacked, left)
			// A file filling its last block to within a record header has no slack and stays loose (DF101).
			if c.packed != (rep.LoosePacked >= before*9/10 && left <= before/10) || !c.packed && rep.LoosePacked != 0 {
				t.Fatalf("%s: packed %d of %d, %d left", c.name, rep.LoosePacked, before, left)
			}
			b4Check(t, s, want)
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}
