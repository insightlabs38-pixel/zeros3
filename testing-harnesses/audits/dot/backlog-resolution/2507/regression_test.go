package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogProtectionClassTransition2507(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if child := os.Getenv("ZS_PROT_CLASS_TRANSITION_2507"); child != "" {
		s, e := OpenStore(child)
		must(e)
		testHook = func(p string) {
			if p == "protect-synced" {
				os.Exit(73)
			}
		}
		_, e = s.protectSync(context.Background(), 1, nil, nil)
		must(e)
		t.Fatal("actual process cut not reached")
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	root := filepath.Join(t.TempDir(), "store")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	for _, b := range []string{"gold", "normal"} {
		must(s.CreateBucket(b))
		for i := 0; i < 32; i++ {
			at := i * 65536
			if b == "normal" {
				at += 4 << 20
			}
			_, e := s.PutObject(b, fmt.Sprintf("source-%02d", i), raw[at:at+65536], "", nil)
			must(e)
		}
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	rep, e := s.repack(&rr, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	if rep.PacksWritten < 4 {
		t.Fatal("need actual multiple packs", rep)
	}
	must(s.Close())
	must(protectInit(root, protInitOptions{K: 4, M: 1, SegmentCopies: true}))
	s, e = OpenStore(root)
	must(e)
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	type state struct {
		packs, base, strong, multiple int
		bytes                         int64
		atClass, total                int
		met                           bool
	}
	scan := func(label string, requireStrong bool) state {
		cfg, e := readProtectConfig(root)
		must(e)
		places, e := openProtPlaces(root, cfg, false)
		must(e)
		defer places.close()
		sets, e := scanProtSets(places)
		must(e)
		cl, e := s.protClassify(cfg)
		must(e)
		if !cl.complete {
			t.Fatal("actual closure", cl.why)
		}
		v := state{}
		snap := s.packSnap()
		for i, p := range snap.packs {
			if p.open || snap.isGone(uint32(i)) {
				continue
			}
			v.packs++
			hasBase, hasStrong := false, false
			for _, ps := range sets[p.id] {
				g := protGeom{k: ps.k, m: ps.m, slice: ps.slice, size: p.size}
				if !g.valid() || !ps.complete(g, places, true) {
					continue
				}
				if (protNeed{m: 1}).meets(g, true) {
					hasBase = true
				}
				if (protNeed{m: 2, whole: true}).meets(g, true) {
					hasStrong = true
				}
				for _, f := range ps.files {
					v.bytes += allocatedBytes(filepath.Join(places.all[f.place].dir, f.name))
				}
			}
			if !hasBase {
				t.Fatal("previous protection lost", p.id, label)
			}
			v.base++
			if hasStrong {
				v.strong++
			}
			if len(sets[p.id]) > 1 {
				v.multiple++
			}
			if requireStrong && cl.need(cfg, p.id).whole && !hasStrong {
				t.Fatal("final desired strong unmet", p.id)
			}
		}
		r, e := s.protectCommitments(context.Background(), true)
		must(e)
		if !r.Complete {
			t.Fatal("scan not complete")
		}
		if len(r.Roots) > 0 {
			z := r.Roots[0]
			v.atClass, v.total, v.met = z.AtClass, z.Packs, z.Met
			if z.Met && z.AtClass != z.Packs {
				t.Fatal("reported met before actual shape", z)
			}
		}
		t.Logf("stage=%s packs=%d baseAvailable=%d strongAvailable=%d overlappingShapes=%d allocated=%d desiredAtClass=%d of=%d met=%t", label, v.packs, v.base, v.strong, v.multiple, v.bytes, v.atClass, v.total, v.met)
		return v
	}
	base := scan("base", false)
	if base.strong != 0 {
		t.Fatal("unexpected strong sets")
	}
	_, e = protectSetClass(root, protClass{Root: "bucket:gold", M: 2, Whole: true}, false)
	must(e)
	want := scan("desired-only", false)
	if want.met || want.total < 2 || want.atClass != 0 {
		t.Fatal("new class receipt before sync", want)
	}
	stop := errors.New("deliberate pause after native protected pack")
	_, e = s.protectSync(context.Background(), 0, nil, func() error { return stop })
	if !errors.Is(e, stop) {
		t.Fatal("actual mid-pass pause", e)
	}
	partial := scan("pace-interrupted", false)
	if partial.met || partial.atClass < 1 || partial.atClass >= partial.total || partial.multiple < 1 {
		t.Fatal("expected partial durable replacement", partial)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	again := scan("reopen-interrupted", false)
	if again != partial {
		t.Fatal("actual partial old/new protection after restart", again, partial)
	}
	must(s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogProtectionClassTransition2507$", "-test.v")
	cmd.Env = append(os.Environ(), "ZS_PROT_CLASS_TRANSITION_2507="+root)
	out, e := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(e, &exit) || exit.ExitCode() != 73 {
		t.Fatal("actual protect process cut", e, string(out))
	}
	s, e = OpenStore(root)
	must(e)
	cut := scan("process-cut-after-sync", false)
	if cut.atClass < partial.atClass || cut.multiple == 0 {
		t.Fatal("new sets not durable before old drop", cut)
	}
	prev := cut.atClass
	var done state
	for i := 0; i < base.packs+2; i++ {
		r, e := s.protectSync(context.Background(), 1, nil, nil)
		must(e)
		v := scan(fmt.Sprintf("bounded-up-%d", i), false)
		if v.atClass < prev {
			t.Fatal("nonmonotone actual coverage", prev, v)
		}
		prev = v.atClass
		if v.met {
			done = v
			if r.More {
				t.Log("other physical work remains after requested class met")
			}
			break
		}
	}
	if !done.met || done.atClass != done.total {
		t.Fatal("bounded transition incomplete", done)
	}
	scan("strong-final", true)
	_, e = protectSetClass(root, protClass{Root: "bucket:gold", M: 1}, false)
	must(e)
	low := scan("lower-desired", false)
	if !low.met || low.strong == 0 {
		t.Fatal("strong coverage disappeared on request", low)
	}
	for i := 0; i < base.packs+2; i++ {
		r, e := s.protectSync(context.Background(), 1, nil, nil)
		must(e)
		v := scan(fmt.Sprintf("bounded-down-%d", i), false)
		if !v.met {
			t.Fatal("base protection lost during conversion", v)
		}
		if !r.More && v.strong == 0 {
			break
		}
		if i == base.packs+1 {
			t.Fatal("bounded lower conversion unfinished", v)
		}
	}
	final := scan("base-final", false)
	if final.strong != 0 || !final.met {
		t.Fatal("final exact base shape", final)
	}
	for _, b := range []string{"gold", "normal"} {
		for i := 0; i < 32; i++ {
			at := i * 65536
			if b == "normal" {
				at += 4 << 20
			}
			_, v, e := s.GetObject(b, fmt.Sprintf("source-%02d", i))
			must(e)
			if !bytes.Equal(v, raw[at:at+65536]) {
				t.Fatal("exact source bytes")
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
