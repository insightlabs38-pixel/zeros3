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
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ma4Packs(tb testing.TB, n, each int, copies bool) (string, []packInventoryFile) {
	tb.Helper()
	root := tb.TempDir()
	dir := tierPackDir(root, tierHot)
	if err := os.MkdirAll(tierTmpDir(root, tierHot), 0755); err != nil {
		tb.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		tb.Fatal(err)
	}
	for base := 0; base < n; base += each {
		k := min(n-base, each)
		b, err := (&Store{root: root}).newPackBuilder(tierHot, nil, k+1)
		if err != nil {
			tb.Fatal(err)
		}
		if copies && base > 0 {
			b.Add(df14Digest(0), df18Payload(0))
		}
		for j := base; j < base+k; j++ {
			b.Add(df14Digest(j), df18Payload(j))
		}
		p, _, err := b.Finish()
		if err != nil {
			tb.Fatal(err)
		}
		if err := os.Rename(p, filepath.Join(dir, hex.EncodeToString(b.sum[:])+packFileSuffix)); err != nil {
			tb.Fatal(err)
		}
	}
	files, err := listPackInventory(root, 1)
	if err != nil {
		tb.Fatal(err)
	}
	for i := range files {
		files[i].hint = packRecordHint(files[i].path)
	}
	return root, files
}

func ma4Runs(tb testing.TB, n, each, batch int, copies bool) (*locRunSet, *packState, []packInventoryFile) {
	tb.Helper()
	root, files := ma4Packs(tb, n, each, copies)
	rs := newLocRunSet(root, "ma4", true)
	tb.Cleanup(rs.close)
	old := locResidentRecords
	locResidentRecords = batch
	err := rs.build(files)
	locResidentRecords = old
	if err != nil {
		tb.Fatal(err)
	}
	st, rest, err := rs.bind(files)
	if err != nil || len(rest) != 0 || len(st.levels) == 0 {
		tb.Fatalf("bind: %v, uncovered=%d, levels=%d", err, len(rest), len(st.levels))
	}
	return rs, st, files
}

func BenchmarkMA4Run(b *testing.B) {
	for _, n := range []int{16384, 65536} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rs, st, files := ma4Runs(b, n, 256, n/2, true)
			b.Run("scan", func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					k := 0
					for range st.primaries() {
						k++
					}
					if k != n {
						b.Fatal(k)
					}
				}
			})
			b.Run("merge", func(b *testing.B) {
				s := &Store{locRuns: rs}
				b.ReportAllocs()
				for range b.N {
					out, err := s.writeLocRunOp(st, locRunOp{kind: "merge"}, st.levels)
					if err != nil || out == nil {
						b.Fatal(err)
					}
					if out.run.count != n+len(files)-1 {
						b.Fatal(out.run.count)
					}
					out.run.f.Close()
					if err := os.Remove(filepath.Join(rs.dir, out.run.name)); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func BenchmarkMA4Bind(b *testing.B) {
	for _, n := range []int{64, 512} {
		rs, st, files := ma4Runs(b, n*8, 8, 512, true)
		empty := newLocRunSet(b.TempDir(), "ma4-empty", true)
		b.Cleanup(empty.close)
		b.Run(fmt.Sprintf("%d/bound", n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				got, rest, err := rs.bind(files)
				if err != nil || len(rest) != 0 || len(got.packs) != n || len(got.levels) != len(st.levels) {
					b.Fatal(err, len(rest), len(got.packs))
				}
			}
		})
		b.Run(fmt.Sprintf("%d/empty", n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				got, rest, err := empty.bind(files)
				if err != nil || len(rest) != n || len(got.packs) != 0 {
					b.Fatal(err, len(rest), len(got.packs))
				}
			}
		})
	}
}

func ma4Spills(tb testing.TB, runs, n int, shared bool) ([]string, []locatorOrdinalRow) {
	tb.Helper()
	dir := tb.TempDir()
	all := make([]locatorOrdinalRow, 0, runs*n)
	paths := make([]string, 0, runs)
	for k := range runs {
		rows := make([]locatorOrdinalRow, n)
		for j := range rows {
			id := j*runs + k
			if shared && j%4 == 0 {
				id = j
			}
			sum := df14Digest(id)
			copy(rows[j][:], sum[:])
			binary.LittleEndian.PutUint32(rows[j][32:], uint32(k*n+j))
		}
		slices.SortFunc(rows, ordinalRowCmp)
		all = append(all, rows...)
		data := make([]byte, 0, n*locatorOrdinalSpill)
		for _, row := range rows {
			data = append(data, row[:]...)
		}
		path := filepath.Join(dir, fmt.Sprint(k))
		if err := os.WriteFile(path, data, 0600); err != nil {
			tb.Fatal(err)
		}
		paths = append(paths, path)
	}
	slices.SortFunc(all, ordinalRowCmp)
	return paths, all
}

func BenchmarkMA4Ordinal(b *testing.B) {
	for _, runs := range []int{2, 8, 32} {
		b.Run(fmt.Sprint(runs), func(b *testing.B) {
			paths, want := ma4Spills(b, runs, 4096/runs*16, true)
			ctx := context.Background()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				k := 0
				err := mergeOrdinalRuns(ctx, paths, func(r locatorOrdinalRow) error { k++; return nil })
				if err != nil || k != len(want) {
					b.Fatal(err, k)
				}
			}
		})
	}
}

func TestMA4OrdinalExact(t *testing.T) {
	for _, runs := range []int{0, 1, 2, 8, 32} {
		paths, want := ma4Spills(t, runs, 277, true)
		k := 0
		err := mergeOrdinalRuns(t.Context(), paths, func(r locatorOrdinalRow) error {
			if k == len(want) || r != want[k] {
				t.Fatalf("runs=%d row=%d differs", runs, k)
			}
			k++
			return nil
		})
		if err != nil || k != len(want) {
			t.Fatal(err, k)
		}
		if runs != 0 {
			stop := errors.New("consumer stopped")
			err = mergeOrdinalRuns(t.Context(), paths, func(locatorOrdinalRow) error { return stop })
			if !errors.Is(err, stop) {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			err = mergeOrdinalRuns(ctx, paths, func(locatorOrdinalRow) error { t.Fatal("emitted despite cancellation"); return nil })
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		}
	}
}

func TestMA4RunAgreement(t *testing.T) {
	rs, st, files := ma4Runs(t, 4096, 128, 2100, true)
	want, err := loadPackInventory(files)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for sum, loc := range st.primaries() {
		addr, ok := want.lookup(*sum)
		if !ok || addr.tier != loc.tier {
			t.Fatal("primary differs")
		}
		data, err := st.readPacked(*sum, loc)
		if err != nil || len(data) != 8 || df14Digest(int(binary.LittleEndian.Uint64(data))) != *sum {
			t.Fatal(err)
		}
		if !slices.Equal(df21Copies(st, *sum), df21Copies(want, *sum)) {
			t.Fatal("copies differ")
		}
		found++
	}
	if found != 4096 {
		t.Fatal(found)
	}
	out, err := (&Store{locRuns: rs}).writeLocRunOp(st, locRunOp{kind: "merge"}, st.levels)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	defer out.run.f.Close()
	next := &packState{packs: st.packs, levels: []*locIndex{{run: out.level}}}
	a := st.primaries()
	b := next.primaries()
	var keys [][32]byte
	a(func(sum *[32]byte, loc packLoc) bool { keys = append(keys, *sum); return true })
	k := 0
	b(func(sum *[32]byte, loc packLoc) bool {
		if k == len(keys) || !bytes.Equal(sum[:], keys[k][:]) || !slices.Equal(df21Copies(st, *sum), df21Copies(next, *sum)) {
			t.Fatalf("merge differs at %d", k)
		}
		k++
		return true
	})
	if k != len(keys) {
		t.Fatal(k)
	}
}

func BenchmarkMA4Scrub(b *testing.B) {
	for _, spec := range []struct {
		each       int
		compressed bool
	}{{32, false}, {2048, false}, {256, true}} {
		b.Run(fmt.Sprintf("%d_compressed_%t", spec.each, spec.compressed), func(b *testing.B) {
			root := b.TempDir()
			for _, dir := range []string{tierPackDir(root, tierHot), tierTmpDir(root, tierHot)} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					b.Fatal(err)
				}
			}
			s := &Store{root: root}
			var comp *packCompressor
			if spec.compressed {
				comp = newBlockCompressor(true, 0)
			}
			{
				p, err := s.newPackBuilder(tierHot, comp, spec.each)
				if err != nil {
					b.Fatal(err)
				}
				data := bytes.Repeat([]byte("ordinary compressible ZeroS3 qualification fixture. "), 64)
				for j := range spec.each {
					binary.LittleEndian.PutUint64(data, uint64(j))
					payload := data
					if !spec.compressed {
						payload = data[:96]
					}
					p.Add(sha256.Sum256(payload), payload)
				}
				path, _, err := p.Finish()
				if err != nil {
					b.Fatal(err)
				}
				if err := os.Rename(path, filepath.Join(tierPackDir(root, tierHot), hex.EncodeToString(p.sum[:])+packFileSuffix)); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				report, err := scrubSealedPacks(root, 1, 0, 1, "")
				if err != nil || report.IssueCount != 0 || report.IndexedRecords != spec.each {
					b.Fatalf("scrub: %v, %+v", err, report)
				}
			}
		})
	}
}
