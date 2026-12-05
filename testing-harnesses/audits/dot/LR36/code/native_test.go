package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func lr36Files(t testing.TB, dir string, counts []int, skew bool) (authSimilarityStageReport, []authSimilarityEntry) {
	t.Helper()
	r := authSimilarityStageReport{Generation: 12375}
	var expected []authSimilarityEntry
	for i, n := range counts {
		data := ma54Posts(i, n)
		if skew {
			for j := range data {
				if i%2 == 0 && j%4 != 0 {
					data[j].feature = 0xfedcba9876543210
				}
			}
		}
		expected = append(expected, data...)
		d, e := writeAuthSimilarityStageRun(dir, r.Generation, data)
		if e != nil {
			t.Fatal(e)
		}
		r.Runs = append(r.Runs, d)
	}
	return r, expected
}
func TestLR36EncodedBands(t *testing.T) {
	cases := []struct {
		name   string
		counts []int
		skew   bool
	}{
		{"empty", []int{0, 0, 0, 0, 0, 0, 0, 0}, false},
		{"small", []int{1, 2, 12, 0, 0, 14, 5, 7}, true},
		{"widened", []int{0, 16, 64, 129, 4096, 8192, 65000, 99000}, false},
		{"mixed-legacy", []int{245760, 0, 1, 4, 22, 64, 1000, 1200}, true},
		{"wide", []int{32000, 32000, 32000, 32000, 32000, 32000, 32000, 32000}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			r, expected := lr36Files(t, dir, c.counts, c.skew)
			var reference bytes.Buffer
			mustOK(t, writeAuthSimilarityRun(&reference, r.Generation, expected))
			mustOK(t, compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch))
			if len(r.Runs) != 1 || int(r.Runs[0].Postings) != len(expected) {
				t.Fatalf("compaction count: %+v", r)
			}
			p := filepath.Join(dir, r.Runs[0].Name)
			got, e := os.ReadFile(p)
			if e != nil || !bytes.Equal(got, reference.Bytes()) {
				t.Fatalf("wire output differs for %s: bytes=%d/%d err=%v", c.name, len(got), reference.Len(), e)
			}
			lines, e := appendAuthSimilarityRunEntries(p, r.Generation, r.Runs[0], nil)
			if e != nil || !slices.Equal(lines, expected) {
				t.Fatalf("typed output differs for %s: %v", c.name, e)
			}
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			q, e := openAuthSimilarityRun(f, int64(len(got)))
			if e != nil {
				t.Fatal(e)
			}
			digest := sha256.Sum256(got)
			if fmt.Sprintf("%x", digest) != r.Runs[0].SHA256 || q.digest != digest {
				t.Fatal("unmatched final SHA")
			}
			ids, e := q.lookup(0xfedcba9876543210, authSimilarityRunLimit)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			var need []uint32
			for _, item := range expected {
				if item.feature == 0xfedcba9876543210 {
					need = append(need, item.id)
				}
			}
			if !slices.Equal(ids, need[max(0, len(need)-authSimilarityRunLimit):]) {
				t.Fatalf("newest-hot lookup differs: %v", ids)
			}
			t.Logf("LR36BAND shape=%s count=%d output=%d p=%d sha=%x hot=%d", c.name, len(expected), len(got), q.prefix, digest, len(ids))
		})
	}
}

func TestLR36RefuseAndRetainSource(t *testing.T) {
	for _, which := range []string{"descriptor", "duplicate"} {
		t.Run(which, func(t *testing.T) {
			dir := t.TempDir()
			r := authSimilarityStageReport{Generation: 9931}
			for i := range 8 {
				run := i
				if which == "duplicate" {
					run = 0
				}
				d, e := writeAuthSimilarityStageRun(dir, r.Generation, ma54Posts(run, 32))
				if e != nil {
					t.Fatal(e)
				}
				r.Runs = append(r.Runs, d)
			}
			if which == "descriptor" {
				r.Runs[3].SHA256 = fmt.Sprintf("%064x", 0)
			}
			before := slices.Clone(r.Runs)
			e := compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch)
			if e == nil || !slices.Equal(r.Runs, before) {
				t.Fatalf("invalid staging was admitted: %v", e)
			}
			for _, d := range before {
				if _, e := os.Stat(filepath.Join(dir, d.Name)); e != nil {
					t.Fatalf("source removed on refusal: %v", e)
				}
			}
			t.Logf("LR36REFUSE case=%s error=%v", which, e)
		})
	}
}

func BenchmarkLR36Skew(b *testing.B) {
	for _, c := range []struct {
		name  string
		sizes []int
	}{
		{"even", []int{32000, 32000, 32000, 32000, 32000, 32000, 32000, 32000}},
		{"uneven", []int{245760, 0, 1, 4, 22, 64, 1000, 1200}},
	} {
		b.Run(c.name, func(b *testing.B) {
			src, work := b.TempDir(), b.TempDir()
			original, _ := lr36Files(b, src, c.sizes, true)
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				dir, e := os.MkdirTemp(work, "cycle")
				if e != nil {
					b.Fatal(e)
				}
				r := original
				r.Runs = slices.Clone(r.Runs)
				for _, d := range r.Runs {
					mustOKTB(b, os.Link(filepath.Join(src, d.Name), filepath.Join(dir, d.Name)))
				}
				b.StartTimer()
				if e = compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch); e != nil || len(r.Runs) != 1 {
					b.Fatalf("compaction %v", e)
				}
				b.StopTimer()
				mustOKTB(b, os.RemoveAll(dir))
				b.StartTimer()
			}
		})
	}
}
