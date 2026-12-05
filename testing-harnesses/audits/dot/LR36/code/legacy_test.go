package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func lr36LegacyRun(t testing.TB, dir string, generation uint64, rows []authSimilarityEntry) authSimilarityStageRun {
	t.Helper()
	slices.SortFunc(rows, func(a, b authSimilarityEntry) int {
		if a.feature < b.feature {
			return -1
		}
		if a.feature > b.feature {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	// Old valid ZSR1 files can use the full directory even for a small run.
	// Chronological fixtures use the independent historical wire shape, not
	// changed input checks or handcrafted disagreement.
	layout := authSimilarityGeometry(16)
	raw := make([]byte, int(layout.base)+len(rows)*layout.entry+4)
	copy(raw, authSimilarityRunMagic)
	binary.LittleEndian.PutUint64(raw[4:], generation)
	binary.LittleEndian.PutUint64(raw[12:], uint64(len(rows)))
	pos := 0
	for bucket := 0; bucket <= 1<<layout.prefix; bucket++ {
		binary.LittleEndian.PutUint32(raw[layout.header+4*bucket:], uint32(pos))
		for pos < len(rows) && int(rows[pos].feature>>48) == bucket {
			pos++
		}
	}
	for i, r := range rows {
		v := raw[int(layout.base)+i*layout.entry:]
		binary.LittleEndian.PutUint64(v, r.feature&layout.mask)
		binary.LittleEndian.PutUint32(v[layout.entry-4:], r.id)
	}
	binary.LittleEndian.PutUint32(raw[len(raw)-4:], crc32.Checksum(raw[:len(raw)-4], castagnoliTable))
	f, e := os.CreateTemp(dir, "legacy-*.zsr")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(raw); e != nil {
		f.Close()
		t.Fatal(e)
	}
	mustOKTB(t, f.Sync())
	mustOKTB(t, f.Close())
	return authSimilarityStageRun{Name: filepath.Base(f.Name()), Postings: uint32(len(rows)), SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
}
func lr36AllLegacy(t testing.TB, dir string, n int) (authSimilarityStageReport, []authSimilarityEntry) {
	t.Helper()
	r := authSimilarityStageReport{Generation: 9723}
	var lines []authSimilarityEntry
	for i := range 8 {
		p := ma54Posts(i, n)
		lines = append(lines, p...)
		r.Runs = append(r.Runs, lr36LegacyRun(t, dir, r.Generation, p))
	}
	return r, lines
}
func TestLR36LegacyBounds(t *testing.T) {
	for _, n := range []int{1, 384, 8192} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			dir := t.TempDir()
			r, lines := lr36AllLegacy(t, dir, n)
			var expected bytes.Buffer
			mustOK(t, writeAuthSimilarityRun(&expected, r.Generation, lines))
			mustOK(t, compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch))
			if len(r.Runs) != 1 || r.Runs[0].SHA256 != fmt.Sprintf("%x", sha256.Sum256(expected.Bytes())) {
				t.Fatalf("legacy receipt mismatch: %+v", r)
			}
			t.Logf("LR36LEGACY rows=%d complete_file_sha=%s", len(lines), r.Runs[0].SHA256)
		})
	}
}
func BenchmarkLR36Legacy(b *testing.B) {
	for _, n := range []int{384, 8192} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			src, work := b.TempDir(), b.TempDir()
			orig, _ := lr36AllLegacy(b, src, n)
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				dir, e := os.MkdirTemp(work, "legacy")
				if e != nil {
					b.Fatal(e)
				}
				r := orig
				r.Runs = slices.Clone(orig.Runs)
				for _, d := range r.Runs {
					mustOKTB(b, os.Link(filepath.Join(src, d.Name), filepath.Join(dir, d.Name)))
				}
				b.StartTimer()
				if e := compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch); e != nil || len(r.Runs) != 1 {
					b.Fatalf("legacy compaction %v", e)
				}
				b.StopTimer()
				mustOKTB(b, os.RemoveAll(dir))
				b.StartTimer()
			}
		})
	}
}
