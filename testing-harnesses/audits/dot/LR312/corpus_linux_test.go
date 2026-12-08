package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type lr312File struct {
	key   string
	b     []byte
	sum   [32]byte
	sk    []uint64
	price int64
}

func lr312Read(t *testing.T, file string) []lr312File {
	t.Helper()
	f, e := os.Open(file)
	mustOK(t, e)
	defer f.Close()
	g, e := gzip.NewReader(f)
	mustOK(t, e)
	defer g.Close()
	z := tar.NewReader(g)
	var out []lr312File
	for {
		h, e := z.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, k, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 2048 || h.Size > 65536 || path.Clean(k) != k || strings.HasPrefix(k, "../") {
			continue
		}
		b, e := io.ReadAll(z)
		mustOK(t, e)
		if int64(len(b)) != h.Size {
			t.Fatal("release corpus read incomplete")
		}
		out = append(out, lr312File{k, b, sha256.Sum256(b), authFeatures(b, 16), packPriceLen(b) + packRecordHeaderSize + packIndexEntrySize})
	}
	slices.SortFunc(out, func(a, b lr312File) int { return strings.Compare(a.key, b.key) })
	return out
}
func lr312Score(a, b []uint64) int {
	var c, i, j int
	for i < len(a) && j < len(b) {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			c++
			i++
			j++
		}
	}
	return c
}
func TestLR312CrossReleasePricing(t *testing.T) {
	root := os.Getenv("LR304_CORPUS")
	if root == "" {
		t.Skip("exact paired public archives needed")
	}
	for _, row := range []struct{ name, prev, now string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	} {
		t.Run(row.name, func(t *testing.T) {
			prior := lr312Read(t, filepath.Join(root, row.prev))
			current := lr312Read(t, filepath.Join(root, row.now))
			byKey := map[string]*lr312File{}
			present := map[[32]byte]bool{}
			for i := range prior {
				byKey[prior[i].key] = &prior[i]
			}
			for i := range current {
				present[current[i].sum] = true
			}
			var changed []*lr312File
			for i := range current {
				q := &current[i]
				if old := byKey[q.key]; old != nil && old.sum != q.sum {
					changed = append(changed, q)
				}
			}
			const k = 4
			type item struct {
				p     *lr312File
				old   bool
				score int
			}
			type cost struct{ now, after int64 }
			type sums struct {
				paid, after  int64
				selectedHist int
				trials       int
			}
			acc := map[string]*sums{}
			for _, m := range []string{"neutral", "reserve-cross", "prior-only", "same-key"} {
				acc[m] = &sums{}
			}
			start := time.Now()
			var measured, swapped, attempts int
			var self int64
			for i := 0; i < len(changed) && measured < 32; i += max(1, len(changed)/32) {
				q := changed[i]
				measured++
				self += q.price
				var any []item
				for _, lane := range []struct {
					files []lr312File
					old   bool
				}{{prior, true}, {current, false}} {
					for j := range lane.files {
						p := &lane.files[j]
						if p.sum == q.sum {
							continue
						}
						score := 2 * lr312Score(q.sk, p.sk)
						if score > 0 && p.key == q.key {
							score++
						}
						if score != 0 {
							any = append(any, item{p, lane.old, score})
						}
					}
				}
				slices.SortFunc(any, func(a, b item) int {
					if a.score != b.score {
						return b.score - a.score
					}
					if c := bytes.Compare(a.p.sum[:], b.p.sum[:]); c != 0 {
						return c
					}
					return strings.Compare(a.p.key, b.p.key)
				})
				uniq := map[[32]byte]bool{}
				neutral := make([]item, 0, k)
				oldOnly, cross := make([]item, 0, k), make([]item, 0, k)
				for _, e := range any {
					if !uniq[e.p.sum] && len(neutral) < k {
						neutral = append(neutral, e)
						uniq[e.p.sum] = true
					}
					if !e.old {
						continue
					}
					has := func(list []item) bool {
						return slices.ContainsFunc(list, func(z item) bool { return z.p.sum == e.p.sum })
					}
					if len(oldOnly) < k && !has(oldOnly) {
						oldOnly = append(oldOnly, e)
					}
					if len(cross) < k && e.p.key != q.key && !present[e.p.sum] && !has(cross) {
						cross = append(cross, e)
					}
				}
				protected := slices.Clone(neutral)
				if len(cross) > 0 && !slices.ContainsFunc(protected, func(e item) bool { return e.p.sum == cross[0].p.sum }) {
					if len(protected) == k {
						protected = protected[:k-1]
					}
					protected = append(protected, cross[0])
					swapped++
				}
				cache := map[[32]byte]cost{}
				for _, lane := range []struct {
					name  string
					short []item
				}{
					{"neutral", neutral}, {"reserve-cross", protected}, {"prior-only", oldOnly}, {"same-key", []item{{p: byKey[q.key], old: true}}},
				} {
					best, after := q.price, q.price
					historical := false
					for _, e := range lane.short {
						p := e.p
						c, seen := cache[p.sum]
						if !seen {
							d, x := dwDcoreBuildIndex([][]byte{p.b}, dwDcoreDefaultParams())
							mustOK(t, x)
							ops := d.Match(q.b)
							blob, refs, x := xdEncodeOps([]xdSrc{{p.sum, p.b}}, xdFromDw(ops), q.b, 64<<10)
							mustOK(t, x)
							got, x := xdApplyForTest(blob, p.b)
							mustOK(t, x)
							if !bytes.Equal(got, q.b) {
								t.Fatal("envelope failed exact round-trip")
							}
							c.now = int64(len(blob)) + packRecordHeaderSize + packIndexEntrySize
							c.after = c.now
							if len(refs) > 0 && !present[p.sum] {
								c.after += p.price
							}
							cache[p.sum] = c
							attempts++
						}
						if c.now < best {
							best, historical = c.now, c.after > c.now
						}
						after = min(after, c.after)
					}
					w := acc[lane.name]
					w.paid += best
					w.after += after
					w.trials += len(lane.short)
					if historical {
						w.selectedHist++
					}
				}
			}
			if measured < 12 {
				t.Fatal("too few versioned held files")
			}
			for _, m := range []string{"neutral", "reserve-cross", "prior-only", "same-key"} {
				a := acc[m]
				t.Logf("LR312 family=%s mode=%s files=%d injected=%d distinctEncodes=%d self=%d retained=%d pruneAware=%d oldDependency=%d trialSlots=%d elapsedNS=%d exact=true", row.name, m, measured, swapped, attempts, self, a.paid, a.after, a.selectedHist, a.trials, time.Since(start).Nanoseconds())
			}
		})
	}
}
