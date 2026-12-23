package main

// DF72: deferred compression in ordinary maintenance (raw pack screen).

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df72Text is compressible, varied source-like text.
func df72Text(seed, n int) []byte {
	r := rand.New(rand.NewPCG(uint64(seed), 72))
	words := []string{"func", "return", "if", "err", "nil", "for", "range", "struct", "map", "string", "int64", "store", "pack", "record"}
	b := make([]byte, 0, n+16)
	for len(b) < n {
		b = append(b, words[r.IntN(len(words))]...)
		b = append(b, " \n\t(){}"[r.IntN(7)])
		if r.IntN(9) == 0 {
			b = strconv.AppendInt(b, int64(r.IntN(1e6)), 10)
		}
	}
	return b[:n]
}

// df72Segments writes n objects of size bytes from gen through segments,
// seals them and returns the open maintainer with the bodies by key.
func df72Segments(t *testing.T, dir string, n, size int, gen func(i, n int) []byte) (*Store, map[string][]byte) {
	t.Helper()
	s := b4OpenMaint(t, dir)
	if _, ok := s.buckets["b"]; !ok {
		mustOK(t, s.CreateBucket("b"))
	}
	want := map[string][]byte{}
	for i := range n {
		k := fmt.Sprintf("k%04d", i)
		want[k] = gen(i, size)
		_, err := s.PutObject("b", k, want[k], "text/plain", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	return s, want
}

func df72Usages(t *testing.T, s *Store) []packUsage {
	t.Helper()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	return s.packUsagesLive(rr.liveSet())
}

func df72TestOpts() MaintOptions {
	o := defaultMaintOptions()
	o.Wait = 20 * time.Second
	return o
}

// The default pass compresses a sealed fully raw pack; the next pass finds
// nothing (the replacement is coded) and leaves the store idle.
func TestDF72DefaultPassCompressesRawPacks(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 64, 20<<10, df72Text)
	first, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if first.RawProbeBytes == 0 || first.PacksWritten == 0 || first.PacksRetired == 0 || first.RawDeclined != 0 ||
		first.BytesWritten*2 > first.RawCandidateBytes {
		t.Fatalf("raw pack not compressed: %+v", first)
	}
	second, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if !second.foundNothing() || second.RawProbeBytes != 0 || second.RawCandidateBytes != 0 {
		t.Fatalf("second pass not idle: %+v", second)
	}
	if !s.maintIdle() {
		t.Fatal("store not idle after a pass that found nothing")
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// An incompressible fully raw pack is sampled once per process and never
// rewritten; the pass that remembers it is idle.
func TestDF72IncompressibleSampledOnce(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 48, 20<<10, func(i, n int) []byte { return b4Body(i, n) })
	for round := range 2 {
		first, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		if (first.RawProbeBytes == 0) != (round > 0) || first.RawDeclined == 0 || first.PacksWritten != 0 || first.PacksRetired != 0 {
			t.Fatalf("round %d: incompressible pack not declined: %+v", round, first)
		}
		second, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		if !second.foundNothing() || second.RawProbeBytes != 0 || second.PacksWritten != 0 {
			t.Fatalf("round %d: declined pack sampled or rewritten again: %+v", round, second)
		}
		mustOK(t, s.Close())
		s = b4OpenMaint(t, dir) // the sample survives a restart (DF155)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// A pack whose writer coded any record is never a raw candidate: its raw
// records were already tried (DF47).
func TestDF72CodedPackNotSampled(t *testing.T) {
	dir := t.TempDir()
	old := smallObjectSegments
	smallObjectSegments = false
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 24 {
		k := fmt.Sprintf("k%02d", i)
		want[k] = b4Body(i, 16<<10)
		if i%2 == 0 {
			want[k] = df72Text(i, 16<<10)
		}
		_, err := s.PutObject("b", k, want[k], "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	smallObjectSegments = old
	opt := defaultCompactOptions()
	opt.MinBytes = 1
	_, err = compactStore(dir, opt)
	mustOK(t, err)
	s = b4OpenMaint(t, dir)
	us := df72Usages(t, s)
	if len(us) == 0 || us[0].CompressedRecs == 0 || us[0].CompressedRecs == us[0].Records {
		t.Fatalf("fixture is not one mixed coded pack: %+v", us)
	}
	rep, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if rep.RawCandidateBytes != 0 || rep.RawProbeBytes != 0 || rep.PacksWritten != 0 {
		t.Fatalf("coded pack screened or rewritten: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// RecompressRaw false keeps raw packs raw (an explicit policy); the source
// pack and byte budgets bound a pass and rank fully dead packs first.
func TestDF72OptOutAndBudgets(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 32, 20<<10, df72Text)
	s2 := s
	for i := range 32 { // a second sealed raw pack
		k := fmt.Sprintf("x%04d", i)
		want[k] = df72Text(1000+i, 20<<10)
		_, err := s2.PutObject("b", k, want[k], "text/plain", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	off := df72TestOpts()
	off.RecompressRaw = false
	rep, err := s.maintainOnline(context.Background(), off)
	mustOK(t, err)
	if rep.RawCandidateBytes != 0 || rep.PacksWritten != 0 {
		t.Fatalf("opt-out rewrote raw packs: %+v", rep)
	}
	one := df72TestOpts()
	one.MaxSourcePacks = 1
	rep, err = s.maintainOnline(context.Background(), one)
	mustOK(t, err)
	if rep.PacksRetired != 1 || rep.PacksDeferred != 1 || !rep.continuation() {
		t.Fatalf("pack budget: %+v", rep)
	}
	bytes := df72TestOpts()
	bytes.MaxRewriteBytes = 1 // admits no rewrite
	rep, err = s.maintainOnline(context.Background(), bytes)
	mustOK(t, err)
	if rep.PacksRetired != 0 || rep.PacksDeferred != 1 {
		t.Fatalf("byte budget: %+v", rep)
	}
	rep, err = s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if rep.PacksRetired != 1 || rep.PacksDeferred != 0 {
		t.Fatalf("last raw pack: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// A quiet active segment of at least segMinSealBytes is sealed after the
// second pass that sees it unchanged; a write in between postpones it, and
// the first look keeps the store from counting as idle.
func TestDF72QuietSegmentRotation(t *testing.T) {
	defer func(v int64) { segMinSealBytes = v }(segMinSealBytes)
	segMinSealBytes = 256 << 10
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	put := func(i int) {
		k := fmt.Sprintf("k%04d", i)
		want[k] = df72Text(i, 24<<10)
		_, err := s.PutObject("b", k, want[k], "text/plain", nil)
		mustOK(t, err)
	}
	for i := range 16 {
		put(i)
	}
	pass := func() MaintReport {
		rep, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		return rep
	}
	if rep := pass(); rep.RotatedBytes != 0 || s.maintIdle() {
		t.Fatalf("first look rotated or left the store idle: %+v", rep)
	}
	put(16)
	if rep := pass(); rep.RotatedBytes != 0 {
		t.Fatalf("a growing segment was rotated: %+v", rep)
	}
	rep := pass()
	if rep.RotatedBytes < segMinSealBytes || !rep.continuation() {
		t.Fatalf("quiet segment not rotated: %+v", rep)
	}
	rep = pass()
	if rep.PacksWritten == 0 || rep.PacksRetired != 1 {
		t.Fatalf("rotated segment not compressed: %+v", rep)
	}
	if rep = pass(); rep.RotatedBytes != 0 || !rep.foundNothing() {
		t.Fatalf("store did not settle: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// An ordinary `repack -apply` (RawMinBenefit at its default) compresses fully
// raw packs that pay and leaves incompressible ones; 0 turns it off.
func TestDF72RepackRawMinBenefit(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	for _, tc := range []struct {
		name    string
		gen     func(i, n int) []byte
		benefit float64
		rewrite bool
	}{
		{"text", df72Text, archiveMinBenefit, true},
		{"text-off", df72Text, 0, false},
		{"entropy", func(i, n int) []byte { return b4Body(i, n) }, archiveMinBenefit, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s, want := df72Segments(t, dir, 48, 20<<10, tc.gen)
			mustOK(t, s.Close())
			res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: defaultRepackMaxLivePercent,
				Compress: true, RawMinBenefit: tc.benefit})
			mustOK(t, err)
			if got := res.PacksRewritten > 0; got != tc.rewrite || tc.benefit > 0 && (res.RawCandidates == 0 || res.BenefitProbeBytes == 0) {
				t.Fatalf("rewrite %v, want %v: %+v", got, tc.rewrite, res)
			}
			if tc.rewrite && res.BytesWritten*2 > res.BytesDeleted {
				t.Fatalf("rewrite did not pay: %+v", res)
			}
			b4Verify(t, dir, want)
		})
	}
}

// The screen's decision for packs of text and random records mixed in known
// shares: a pack is admitted when its estimated saving reaches a quarter.
func TestDF72ScreenMixtures(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	for _, tc := range []struct {
		textPerTen int
		admit      bool
	}{{0, false}, {1, false}, {6, true}, {10, true}} {
		t.Run(strconv.Itoa(tc.textPerTen), func(t *testing.T) {
			dir := t.TempDir()
			s, want := df72Segments(t, dir, 80, 12<<10, func(i, n int) []byte {
				if i%10 < tc.textPerTen {
					return df72Text(i, n)
				}
				return b4Body(i, n)
			})
			rep, err := s.maintainOnline(context.Background(), df72TestOpts())
			mustOK(t, err)
			if got := rep.PacksRetired > 0; got != tc.admit {
				t.Fatalf("admitted %v, want %v: %+v", got, tc.admit, rep)
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// Readers verify every byte and writers keep writing and deleting while
// passes compress the store; nothing acknowledged is lost.
func TestDF72CompressWhileServing(t *testing.T) {
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 96, 16<<10, df72Text)
	keys := make([]string, 0, len(want))
	initial := map[string][]byte{} // read only by the readers
	for k, v := range want {
		keys = append(keys, k)
		initial[k] = v
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for g := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(g), 3))
			for {
				select {
				case <-stop:
					return
				default:
				}
				k := keys[r.IntN(len(keys))]
				_, got, err := s.GetObject("b", k)
				if err != nil || string(got) != string(initial[k]) {
					t.Errorf("read %s during compression: %v", k, err)
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			k := fmt.Sprintf("w%04d", i)
			body := df72Text(5000+i, 8<<10)
			if _, err := s.PutObject("b", k, body, "text/plain", nil); err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			want[k] = body
			if i%3 == 0 {
				d := fmt.Sprintf("w%04d", i/2)
				if _, ok := want[d]; ok {
					if err := s.DeleteObject("b", d); err != nil {
						t.Error(err)
					}
					delete(want, d)
				}
			}
			mu.Unlock()
			if i%40 == 0 {
				s.sealSegments() // new raw packs for the next pass
			}
		}
	}()
	compressed := 0
	for range 6 {
		rep, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		compressed += rep.PacksWritten
	}
	close(stop)
	wg.Wait()
	if compressed == 0 {
		t.Fatal("no pass compressed anything")
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// A process exit at any publication or retirement boundary of a compressing
// pass leaves a store that reopens, deep-verifies and reads exactly; the next
// passes converge without rewriting the replacement again.
func TestDF72CompressCrashCuts(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	cuts := []string{hookMaintMarked, hookPackValidated, hookPackAfterRename, hookMaintCarried, hookMaintCondemned,
		hookMaintSwapped, hookMaintDrained, hookMaintBeforePackUnlink, hookMaintRetired}
	for _, point := range cuts {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, want := df72Segments(t, dir, 48, 20<<10, df72Text)
			mustOK(t, s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF72HelperProcess$", "-test.timeout=300s")
			cmd.Env = append(os.Environ(), "ZS3_DF72_DIR="+dir, "ZS3_DF72_POINT="+point)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 93 {
				t.Fatalf("cut not reached: %v\n%s", err, out)
			}
			b4Verify(t, dir, want)
			s = b4OpenMaint(t, dir)
			for range 3 {
				_, err := s.maintainOnline(context.Background(), df72TestOpts())
				mustOK(t, err)
			}
			last, err := s.maintainOnline(context.Background(), df72TestOpts())
			mustOK(t, err)
			if !last.foundNothing() {
				t.Fatalf("passes after the cut do not converge: %+v", last)
			}
			for _, u := range df72Usages(t, s) {
				if u.rawCandidate() {
					t.Fatalf("raw pack left after recovery: %+v", u)
				}
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// On a small dedicated filesystem (ZEROS3_DF26_FULL), a compressing pass that
// would leave too little free space defers its rewrite and fails nothing;
// once space returns the next pass compresses. Every read stays exact.
func TestDF72CompressNearFullDisk(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs of CDC chunks
	dir := os.Getenv("ZEROS3_DF26_FULL")
	if dir == "" {
		t.Skip("set ZEROS3_DF26_FULL to an empty directory on a small dedicated filesystem")
	}
	root, filler := filepath.Join(dir, "df72"), filepath.Join(dir, "filler")
	t.Cleanup(func() { os.RemoveAll(root); os.Remove(filler) })
	s, want := df72Segments(t, root, 160, 24<<10, df72Text)
	var st syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &st))
	free := int64(st.Bavail) * int64(st.Bsize)
	floor := spaceFloorAuto(int64(st.Blocks) * int64(st.Bsize))
	f, err := os.Create(filler) // leave a quarter of the floor plus about a quarter of the raw pack
	mustOK(t, err)
	buf := make([]byte, 1<<20)
	for left := free - floor/4 - 1<<20; left > 0; left -= int64(len(buf)) {
		if _, err := f.Write(buf[:min(int64(len(buf)), left)]); err != nil {
			break
		}
	}
	mustOK(t, f.Sync())
	mustOK(t, f.Close())
	rep, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if rep.SpaceDeferred == 0 || rep.PacksWritten != 0 || rep.PacksRetired != 0 {
		t.Fatalf("near-full pass did not defer the rewrite: %+v", rep)
	}
	b4Check(t, s, want)
	mustOK(t, os.Remove(filler))
	rep, err = s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if rep.PacksWritten == 0 || rep.PacksRetired == 0 {
		t.Fatalf("pass after space returned did not compress: %+v", rep)
	}
	mustOK(t, s.Close())
	b4Verify(t, root, want)
}

func TestDF72HelperProcess(t *testing.T) {
	dir, point := os.Getenv("ZS3_DF72_DIR"), os.Getenv("ZS3_DF72_POINT")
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
	_, err := s.maintainOnline(context.Background(), df72TestOpts())
	t.Fatalf("pass finished without reaching %s: %v", point, err)
}

// TestDF72Estimate compares rawSampler's estimate with the exact saving of
// every fully raw pack of ZEROS3_DF72_STORE (opened read-only).
func TestDF72Estimate(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF72_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF72_STORE")
	}
	s, err := openStoreWith(dir, false, true, false)
	mustOK(t, err)
	defer s.Close()
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	live := rr.liveSet()
	st := s.packSnap()
	r := newRawSampler(st, live, 0)
	defer r.close()
	comp := newBlockCompressor(true, 0)
	for _, u := range s.packUsagesLive(live) {
		if !u.rawCandidate() {
			continue
		}
		f, err := r.saving(u, math.MaxInt64)
		mustOK(t, err)
		_, es, err := loadPackFile(st.packs[u.idx].path)
		mustOK(t, err)
		var in, saved int64
		for _, e := range es {
			if !live.has(e.sha) {
				continue
			}
			loc := packLoc{pack: u.idx, tier: u.tier, codec: e.codec, logical: e.logical, stored: e.stored, off: e.off}
			data, err := st.readPackedH(e.sha, loc, &r.handles)
			mustOK(t, err)
			in += int64(len(data))
			if out, c := comp.encode(data); c != packCodecRaw {
				saved += int64(len(data) - len(out))
			}
		}
		t.Logf(`{"store":%q,"pack":%q,"size":%d,"live_logical":%d,"est":%.4f,"exact":%.4f}`, filepath.Base(dir), u.ID[:12], u.Size, in, f, float64(saved)/float64(max(1, in)))
	}
	t.Logf(`{"store":%q,"sampled":%d}`, filepath.Base(dir), r.read)
}
