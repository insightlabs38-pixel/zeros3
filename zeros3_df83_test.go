package main

// DF83: compression trials and discretionary maintenance under foreground load.

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// df83Record is a small structured record: alone it compresses a little,
// under a shared context much more.
func df83Record(r *rand.Rand) []byte {
	words := []string{"alpha", "beta", "gamma", "pending", "done", "failed", "west", "east"}
	return fmt.Appendf(nil, `{"id":"%016x","ts":%d,"user":"u%05d","status":%q,"items":[{"sku":"S%06d","qty":%d}],"note":%q}`,
		r.Uint64(), 1797000000+r.IntN(1e6), r.IntN(50000), words[r.IntN(len(words))], r.IntN(1e6), 1+r.IntN(9), words[r.IntN(len(words))])
}

// In a pack that paid for a small-record context, encode tries the preset
// coding first and codes a record alone only when the preset trial fails.
// The stored record is never longer than the independent coding on these
// families, decodes exactly, and incompressible records stay raw.
func TestDF83PresetFirstCoding(t *testing.T) {
	noPackRefs(t) // DF137: these records would share a reference
	r := rand.New(rand.NewPCG(83, 1))
	recs := map[[32]byte][]byte{}
	var batch []compactCandidate
	add := func(b []byte) {
		sum := sha256Sum(b)
		recs[sum] = b
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(b))})
	}
	for range 3000 {
		add(df83Record(r))
	}
	for i := range 40 {
		add(b4Body(i, 64+r.IntN(2000))) // incompressible
	}
	read := func(sum [32]byte) ([]byte, error) { return recs[sum], nil }
	comp := newBlockCompressor(true, 0)
	d := chooseSmallRecordContext(batch, read, comp)
	if d == nil {
		t.Fatal("no small-record context for a schema-sharing batch")
	}
	comp.blk, comp.preset = d, true
	var preset, raw int
	for _, c := range batch {
		data := recs[c.sum]
		out, codec := comp.encode(data)
		out = append([]byte(nil), out...)
		comp.blk, comp.preset = nil, false
		alone, aloneCodec := comp.encode(data)
		aloneLen := len(alone)
		comp.blk, comp.preset = d, true
		if len(out) > aloneLen {
			t.Fatalf("record of %d bytes: stored %d (codec %d) > %d coded alone (codec %d)", len(data), len(out), codec, aloneLen, aloneCodec)
		}
		switch codec {
		case packCodecPreset:
			preset++
		case packCodecRaw:
			raw++
		}
	}
	if preset < 2900 || raw < 35 {
		t.Fatalf("preset %d, raw %d of %d records", preset, raw, len(batch))
	}
	// A staged pack of the batch decodes and hashes every record exactly.
	l := newAuthLab(t)
	skip := func(_ compactCandidate, err error) error { return err }
	staged, entries, err := l.s.stagePack(tierHot, batch, read, skip, newPackCompressor())
	mustOK(t, err)
	presets, contexts := df35Codecs(entries)
	if contexts != 2 || presets < 2900 {
		t.Fatalf("staged pack: %d preset records, %d contexts", presets, contexts)
	}
	_, got, err := verifyPackFile(staged)
	mustOK(t, err)
	if len(got) != len(entries) {
		t.Fatalf("verified %d of %d records", len(got), len(entries))
	}
}

// optionalFanout narrows a window after foreground activity and returns to
// the full fan-out only after two quiet windows.
func TestDF83OptionalFanoutPolicy(t *testing.T) {
	var g fgGate
	var narrowed int
	f := g.optionalFanout(&narrowed)
	if w := f(4); w != 4 {
		t.Fatalf("idle store: %d workers, want 4", w)
	}
	g.enter()
	g.exit()
	if w := f(4); w != 1 {
		t.Fatalf("after a request: %d workers, want 1", w)
	}
	if w := f(4); w != 1 {
		t.Fatalf("first quiet window: %d workers, want 1 (hysteresis)", w)
	}
	if w := f(4); w != 4 {
		t.Fatalf("second quiet window: %d workers, want 4", w)
	}
	g.enter() // in flight across windows
	for range 3 {
		if w := f(4); w != 1 {
			t.Fatalf("request in flight: %d workers", w)
		}
	}
	g.exit()
	if f(1) != 1 || narrowed != 5 {
		t.Fatalf("narrowed %d windows, want 5", narrowed)
	}
}

// A compress-only pass under foreground load is narrowed, completes and
// converges; a pass with reclaimable packs is never narrowed. Exact reads
// and verify follow both (native and retire-all lanes).
func TestDF83CompressOnlyPassYieldsToForeground(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs
	dir := t.TempDir()
	s, want := df72Segments(t, dir, 400, 6<<10, df72Text)
	// Foreground readers and a writer run through the pass, marked as the
	// HTTP server marks requests; the windows alternate between modes.
	stop := make(chan struct{})
	done := make(chan map[string][]byte)
	keys := slices.Sorted(maps.Keys(want))
	go func() {
		put := map[string][]byte{}
		for i := 0; ; i++ {
			select {
			case <-stop:
				done <- put
				return
			default:
			}
			s.fg.enter()
			k := keys[i%len(keys)]
			_, got, err := s.GetObject("b", k)
			if err != nil || string(got) != string(want[k]) {
				t.Errorf("GET %s during the pass: %v", k, err)
			}
			if i%16 == 0 {
				nk := fmt.Sprintf("fg%05d", i)
				put[nk] = df72Text(5000+i, 3000)
				if _, err := s.PutObject("b", nk, put[nk], "text/plain", nil); err != nil {
					t.Errorf("PUT during the pass: %v", err)
				}
			}
			s.fg.exit()
		}
	}()
	rep, err := s.maintainOnline(context.Background(), df72TestOpts())
	close(stop)
	maps.Copy(want, <-done)
	mustOK(t, err)
	if rep.PacksRetired == 0 || rep.PacksWritten == 0 {
		t.Fatalf("compress-only pass did no work: %+v", rep)
	}
	if rep.OptionalNarrowed == 0 {
		t.Fatalf("compress-only pass under load was not narrowed: %+v", rep)
	}
	s.sealSegments() // the objects written during the pass
	for i := 0; ; i++ {
		again, err := s.maintainOnline(context.Background(), df72TestOpts())
		mustOK(t, err)
		if again.foundNothing() {
			break
		}
		if i == 3 {
			t.Fatalf("no convergence after the loaded pass: %+v", again)
		}
	}
	again, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if !again.foundNothing() || again.RawProbeBytes != 0 || again.PacksWritten != 0 {
		t.Fatalf("a converged store was probed or rewritten again: %+v", again)
	}
	// Reclaimable work: delete most objects, so the compressed pack is
	// mostly dead; a pass under load must run at full fan-out.
	n := 0
	for k := range want {
		if n++; n%4 == 0 {
			continue
		}
		mustOK(t, s.DeleteObject("b", k))
		delete(want, k)
	}
	s.sealSegments()
	s.maintPruneHistory(0)
	s.fg.enter()
	rep, err = s.maintainOnline(context.Background(), df72TestOpts())
	s.fg.exit()
	mustOK(t, err)
	if rep.PacksRetired == 0 {
		t.Fatalf("reclaim pass retired nothing: %+v", rep)
	}
	if rep.PacksWritten == 0 {
		t.Fatalf("reclaim pass carried nothing: %+v", rep)
	}
	if rep.OptionalNarrowed != 0 {
		t.Fatalf("a pass with reclaimable packs was narrowed: %+v", rep)
	}
	for k, b := range want {
		_, got, err := s.GetObject("b", k)
		mustOK(t, err)
		if string(got) != string(b) {
			t.Fatalf("%s: content differs", k)
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}
