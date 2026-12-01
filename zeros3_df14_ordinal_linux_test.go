//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func df14Open(t *testing.T, dir, lane string) *Store {
	t.Helper()
	s, err := openStoreWithFeatures(dir, true, true, false, lane == "generation", lane == "tags",
		storeResearch{locatorOrdinals: lane == "ordinals"})
	mustOK(t, err)
	if s.locatorFromGeneration.Load() != (lane != "canonical") {
		s.Close()
		t.Fatalf("locator did not load expected generation for %s", lane)
	}
	return s
}

func df14MetadataFixture(t *testing.T, count, batch int, duplicates bool) string {
	t.Helper()
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	if err := os.MkdirAll(tierPackDir(dir, tierHot), 0755); err != nil {
		t.Fatal(err)
	}
	raw := func(i int) []byte {
		var data [8]byte
		binary.LittleEndian.PutUint64(data[:], uint64(i))
		return data[:]
	}
	for base := 0; base < count; base += batch {
		k := min(count-base, batch)
		b, err := s.newPackBuilder(tierHot, nil, k+1)
		mustOK(t, err)
		if duplicates && base > 0 {
			b.Add(sha256.Sum256(raw(0)), raw(0))
		}
		for i := range k {
			b.Add(sha256.Sum256(raw(base+i)), raw(base+i))
		}
		tmp, _, err := b.Finish()
		mustOK(t, err)
		mustOK(t, os.Rename(tmp, filepath.Join(tierPackDir(dir, tierHot), hex.EncodeToString(b.sum[:])+packFileSuffix)))
	}
	mustOK(t, s.Close())
	return dir
}

func df14Digest(i int) [32]byte {
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], uint64(i))
	return sha256.Sum256(raw[:])
}

func TestDF14OrdinalExact(t *testing.T) {
	for _, n := range []int{0, 1, 1103} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := df14MetadataFixture(t, n, 149, true)
			// Tiny sorted spills exercise all intermediate merge passes.
			_, err := buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), 7)
			mustOK(t, err)
			path := filepath.Join(dir, locatorOrdinalName)
			fromSpills, err := os.ReadFile(path)
			mustOK(t, err)
			_, err = buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), max(1, n+32))
			mustOK(t, err)
			onePass, err := os.ReadFile(path)
			mustOK(t, err)
			if !bytes.Equal(fromSpills, onePass) {
				t.Fatal("sort working-set or merge order changed the generation bytes")
			}
			old := df14Open(t, dir, "canonical")
			store := df14Open(t, dir, "ordinals")
			defer old.Close()
			defer store.Close()
			if got := store.packSnap().distinct(); got != n {
				t.Fatalf("matched lookup population %d, want %d", got, n)
			}
			for i := range n {
				id := df14Digest(i)
				want, got := old.packLocs(id), store.packLocs(id)
				if !reflect.DeepEqual(want, got) || len(got) == 0 {
					t.Fatalf("record %d copies differ: old=%v new=%v", i, want, got)
				}
				// 16-bit tag and bucket preserved, full SHA changed.
				id[31] ^= 1
				if _, ok := store.packLookup(id); ok {
					t.Fatal("equal-tag unknown accepted")
				}
			}
			var gathered [][32]byte
			for id := range store.packSnap().primaries() {
				gathered = append(gathered, *id)
			}
			if len(gathered) != n || !slices.IsSortedFunc(gathered, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
				t.Fatal("ordinal iteration differs from canonical order")
			}
		})
	}
}

func TestDF14OrdinalFallbackAndPublication(t *testing.T) {
	dir, want := b4Fixture(t, 16, 72<<10)
	format := fb06Format(t, dir)
	build := func() {
		_, err := buildOrdinalLocator(t.Context(), dir, format, 64)
		mustOK(t, err)
	}
	build()
	path := filepath.Join(dir, locatorOrdinalName)
	baseline, err := os.ReadFile(path)
	mustOK(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := buildOrdinalLocator(ctx, dir, format, 64); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled build got %v", err)
	}
	still, err := os.ReadFile(path)
	mustOK(t, err)
	if !bytes.Equal(baseline, still) {
		t.Fatal("cancelled build replaced a verified generation")
	}
	s := df14Open(t, dir, "ordinals")
	ix := s.packSnap().levels[0]
	var digest [32]byte
	for rec := range ix.iterPrimaries() {
		digest = rec.sum
		break
	}
	bad, err := os.OpenFile(path, os.O_RDWR, 0600)
	mustOK(t, err)
	_, err = bad.WriteAt([]byte{0xff, 0xff, 0xff, 0xff}, ix.disk.base)
	mustOK(t, err)
	mustOK(t, bad.Close())
	if _, yes := s.packLookup(digest); !yes || ix.disk.fallback.Load() == nil {
		t.Fatal("invalid ordinal failed to trigger canonical verified fallback")
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())

	build()
	s = df14Open(t, dir, "ordinals")
	ix = s.packSnap().levels[0]
	rec := ix.find(&digest)
	if rec == nil {
		t.Fatal("missing known digest")
	}
	p := s.packSnap().packs[rec.packIdx()]
	mustOK(t, s.Close())
	stamp := time.Now().Add(-time.Hour)
	mustOK(t, os.Chtimes(p.path, stamp, stamp))
	s, err = openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{locatorOrdinals: true})
	mustOK(t, err)
	if s.locatorFromGeneration.Load() {
		t.Fatal("stale pack binding accepted")
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	build()

	s = df14Open(t, dir, "ordinals")
	defer s.Close()
	var race sync.WaitGroup
	for range 4 {
		race.Go(func() {
			for range 32 {
				if _, ok := s.packLookup(digest); !ok {
					t.Error("atomic replacement lost an existing immutable key")
				}
			}
		})
	}
	build()
	race.Wait()
	b4Check(t, s, want)
}

func df14OrdinalBuildReceipt(t *testing.T, dir, family, lane string, batch int) {
	t.Helper()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	io, cpu, wall := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
	var scratch, predecessor int64
	oldHook := testHook
	testHook = func(point string) {
		if oldHook != nil {
			oldHook(point)
		}
		if point != hookLocatorBeforePublish {
			return
		}
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || path == dir {
				return err
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			top, _, _ := strings.Cut(rel, string(os.PathSeparator))
			if strings.HasPrefix(top, ".locator-ord-") || strings.HasPrefix(top, ".locator-ord1-") || top == locatorOrdinalName {
				if d.Type().IsRegular() {
					info, err := d.Info()
					if err != nil {
						return err
					}
					block := info.Sys().(*syscall.Stat_t).Blocks * 512
					if top == locatorOrdinalName {
						predecessor += block
					} else {
						scratch += block
					}
				}
				return nil
			}
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		})
		mustOK(t, err)
	}
	defer func() { testHook = oldHook }()
	_, err := buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), batch)
	close(done)
	high := <-peak
	mustOK(t, err)
	runtime.ReadMemStats(&after)
	wire, alloc := df14FileAllocation(t, filepath.Join(dir, locatorOrdinalName))
	df0Log(t, "DF14_BUILD_ORDINAL", map[string]any{"family": family, "mode": lane, "run_records": batch,
		"wire_bytes": wire, "allocated": alloc, "wall_ns": time.Since(wall).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
		"heap_start": before.HeapAlloc, "peak_heap": high, "allocated_heap": after.TotalAlloc - before.TotalAlloc,
		"staging_allocated_at_publish": scratch, "prior_generation_allocated": predecessor,
		"io": satDiff(io, satCounterFile("/proc/self/io"))})
}

func TestDF14OrdinalInterrupted(t *testing.T) {
	if root := os.Getenv("ZEROS3_DF14_CUT_ROOT"); root != "" {
		testHook = func(point string) {
			if point == hookLocatorBeforePublish {
				os.Exit(73)
			}
		}
		_, err := buildOrdinalLocator(t.Context(), root, fb06Format(t, root), 8)
		t.Fatalf("failed to reach ordinal publication: %v", err)
	}
	dir, want := b4Fixture(t, 8, 80<<10)
	_, err := buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), 8)
	mustOK(t, err)
	p := filepath.Join(dir, locatorOrdinalName)
	before, err := os.ReadFile(p)
	mustOK(t, err)
	child := exec.Command(os.Args[0], "-test.run", "^TestDF14OrdinalInterrupted$")
	child.Env = append(os.Environ(), "ZEROS3_DF14_CUT_ROOT="+dir)
	raw, err := child.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 73 {
		t.Fatalf("ordinal cut: %v %s", err, raw)
	}
	after, err := os.ReadFile(p)
	mustOK(t, err)
	if !bytes.Equal(before, after) {
		t.Fatal("interrupted publish displaced the valid generation")
	}
	s := df14Open(t, dir, "ordinals")
	b4Check(t, s, want)
	mustOK(t, s.Close())
	scratch, err := filepath.Glob(filepath.Join(dir, ".locator-ord-*"))
	mustOK(t, err)
	df0Log(t, "DF14_INTERRUPTED", map[string]any{"old_generation_preserved": true, "scratch_paths": len(scratch)})
}

func TestDF14OrdinalOldReader(t *testing.T) {
	old := os.Getenv("ZEROS3_DF14_OLD")
	if old == "" {
		t.Skip("set ZEROS3_DF14_OLD to the DF13 executable")
	}
	dir, _ := b4Fixture(t, 8, 80<<10)
	_, err := buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), 64)
	mustOK(t, err)
	out, err := exec.CommandContext(t.Context(), old, "verify", "-store", dir).CombinedOutput()
	if err != nil {
		t.Fatalf("DF13 reader did not verify the unchanged pack format: %s: %v", out, err)
	}
	df0Log(t, "DF14_OLD_READER", map[string]any{"command": "verify", "exit": 0, "output": string(out)})
}

func FuzzDF14OrdinalFile(f *testing.F) {
	dir := f.TempDir()
	format := storeFormat{StoreID: "df14-fuzz", StoreFormatVersion: storeFormatVersionManaged}
	for tier := range numTiers {
		if err := os.MkdirAll(tierPackDir(dir, tier), 0755); err != nil {
			f.Fatal(err)
		}
	}
	if _, err := buildOrdinalLocator(context.Background(), dir, format, 8); err != nil {
		f.Fatal(err)
	}
	path := filepath.Join(dir, locatorOrdinalName)
	wire, err := os.ReadFile(path)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(wire)
	f.Add(wire[:locatorOrdinalHeader])
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1024 {
			return
		}
		work := t.TempDir()
		mustOK(t, os.WriteFile(filepath.Join(work, locatorOrdinalName), raw, 0600))
		cache := &packFDCache{}
		st, file, err := loadOrdinalLocator(work, format.StoreID, nil, cache)
		cache.close()
		if err != nil {
			return
		}
		mustOK(t, file.Close())
		if len(st.packs) != 0 || st.distinct() != 0 || len(st.levels) != 0 {
			t.Fatal("file authorized content absent from the pack inventory")
		}
	})
}

func TestDF14UpdateLifecycle(t *testing.T) {
	const n = 131073
	dir := df14MetadataFixture(t, n, 8192, true)
	format := fb06Format(t, dir)
	df14BuildV2(t, dir, format, "tiny-relocation-before", "metadata")
	df14OrdinalBuildReceipt(t, dir, "tiny-relocation-before", "metadata", locatorOrdinalRunRecords)
	ordinalPath := filepath.Join(dir, locatorOrdinalName)
	_, prior := df14FileAllocation(t, ordinalPath)
	s := df14Open(t, dir, "ordinals")
	loc, ok := s.packLookup(df14Digest(n - 1))
	if !ok {
		t.Fatal("small pack was absent before relocation")
	}
	p := s.packSnap().packs[loc.pack]
	if p.records != 2 {
		t.Fatalf("control moves exactly two indexed locations, got %d", p.records)
	}
	mustOK(t, s.movePack(p.id, tierHot, tierWarm))
	if after, found := s.packLookup(df14Digest(n - 1)); !found || after.tier != tierWarm {
		t.Fatal("live locator did not use exact relocated pack")
	}
	format = s.formatSnapshot()
	mustOK(t, s.Close())
	s, err := openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{locatorOrdinals: true})
	mustOK(t, err)
	if s.locatorFromGeneration.Load() {
		t.Fatal("relocation did not fence the previous immutable generation")
	}
	if loc, found := s.packLookup(df14Digest(n - 1)); !found || loc.tier != tierWarm {
		t.Fatal("stale generation fallback lost the relocated key")
	}
	mustOK(t, s.Close())

	df14BuildV2(t, dir, format, "tiny-relocation-rebuild", "metadata")
	df14OrdinalBuildReceipt(t, dir, "tiny-relocation-rebuild", "metadata", locatorOrdinalRunRecords)
	_, after := df14FileAllocation(t, ordinalPath)
	s = df14Open(t, dir, "ordinals")
	defer s.Close()
	if loc, found := s.packLookup(df14Digest(n - 1)); !found || loc.tier != tierWarm || s.packSnap().distinct() != n {
		t.Fatal("rebuilt generation differs from canonical live identities")
	}
	df0Log(t, "DF14_RELOCATION", map[string]any{"moved_records": p.records, "population": n,
		"old_ordinal_allocated": prior, "new_ordinal_allocated": after, "rename_coexistence_lower_bound": prior + after,
		"stale_generation_refused": true})
}

func TestDF14NativeGC(t *testing.T) {
	items := df12Generated()["synthetic-edit-move"]
	l := df14Seed(t, "ordinal-native-gc", "cdc", items)
	snapshot := df14Snapshot(t, l)
	format := l.s.formatSnapshot()
	l.close()
	_, err := buildOrdinalLocator(t.Context(), l.dir, format, 32)
	mustOK(t, err)
	l.s = df14Open(t, l.dir, "ordinals")
	defer l.close()
	for _, object := range items[:len(items)-1] {
		mustOK(t, l.s.DeleteObject("b", object.key))
		delete(l.want, object.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.verifyOK("ordinal native snapshot-pinned roots")
	mustOK(t, l.s.deleteSnapshot(snapshot))
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.close()
	l.s, err = openStoreWithFeatures(l.dir, true, true, false, false, false, storeResearch{locatorOrdinals: true})
	mustOK(t, err)
	if l.s.locatorFromGeneration.Load() {
		t.Fatal("stale ordinal generation was accepted after GC")
	}
	l.verifyOK("ordinal native post-GC closure")
	l.exact("ordinal native retained identity")
}

func TestDF14OrdinalPackRowCorruption(t *testing.T) {
	dir := df14MetadataFixture(t, 400, 100, true)
	_, err := buildOrdinalLocator(t.Context(), dir, fb06Format(t, dir), 32)
	mustOK(t, err)
	s := df14Open(t, dir, "ordinals")
	defer s.Close()
	sum := df14Digest(0)
	loc, hit := s.packLookup(sum)
	if !hit {
		t.Fatal("expected repeat identity")
	}
	p := s.packSnap().packs[loc.pack]
	f, err := os.OpenFile(p.path, os.O_RDWR, 0600)
	mustOK(t, err)
	entries, _, err := readPackLayout(f, p.size)
	mustOK(t, err)
	identity, err := readPackIndexIdentity(f, p.size)
	mustOK(t, err)
	at := slices.IndexFunc(entries, func(e packEntry) bool { return e.sha == sum })
	if at < 0 {
		t.Fatal("native pack did not contain its reported identity")
	}
	row := int64(identity.offset) + int64(at)*packIndexEntrySize
	_, err = f.WriteAt([]byte{sum[0] ^ 1}, row)
	mustOK(t, err)
	mustOK(t, f.Close())
	next, found := s.packLookup(sum)
	if !found || next.pack == loc.pack || s.packSnap().levels[0].disk.fallback.Load() == nil {
		t.Fatal("pack-row corruption did not recover the exact duplicate through native indexes")
	}
	got, err := s.casRead(sum)
	mustOK(t, err)
	if sha256.Sum256(got) != sum {
		t.Fatal("wrong bytes after pack-row corruption")
	}
}
