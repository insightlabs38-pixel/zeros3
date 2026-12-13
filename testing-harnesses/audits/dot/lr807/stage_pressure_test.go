package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type lr807Forecast struct {
	pack, records int
	bytes         int64
}

// Model only offline raw, same-tier carry with no format migration or
// reconstruction order. The pessimistic arm assumes no outside copy.
// The checked arm uses the existing exact proof and claims exact staging
// only on inputs for which apply succeeds.
func lr807Predict(t *testing.T, s *Store, d []packUsage, l *liveSet, target int64) (full, checked lr807Forecast, metaNS, proofNS int64) {
	before := time.Now()
	d = slices.Clone(d)
	skip := map[int32]bool{}
	rows := map[int32][]packEntry{}
	lead := map[int32][32]byte{}
	for _, u := range d {
		info, e, err := loadPackFile(s.packSnap().packs[u.idx].path)
		mustOK(t, err)
		if info.id != u.ID {
			t.Fatal("snapshot mismatch", u.ID, info.id)
		}
		skip[u.idx] = true
		rows[u.idx] = e
		lead[u.idx] = packLead(e, func(k [32]byte) bool { return l.has(k) && !l.hasManifest(k) })
	}
	slices.SortFunc(d, func(a, b packUsage) int {
		x, y := lead[a.idx], lead[b.idx]
		return cmp.Or(cmp.Compare(a.tier, b.tier), bytes.Compare(x[:], y[:]), cmp.Compare(a.idx, b.idx))
	})
	var all, need [numTiers][]compactCandidate
	seen := map[[32]byte]bool{}
	for _, u := range d {
		for _, e := range rows[u.idx] {
			if l.has(e.sha) && !seen[e.sha] {
				seen[e.sha] = true
				all[u.tier] = append(all[u.tier], compactCandidate{sum: e.sha, size: int64(e.logical)})
			}
		}
	}
	predict := func(groups [numTiers][]compactCandidate) lr807Forecast {
		var o lr807Forecast
		for tier, items := range groups {
			// Cold manifest/data split must precede the same logical batching.
			set := [][]compactCandidate{items}
			if tier == int(tierCold) && l.anyManifests() {
				var m, g []compactCandidate
				for _, c := range items {
					if l.hasManifest(c.sum) {
						m = append(m, c)
					} else {
						g = append(g, c)
					}
				}
				set = [][]compactCandidate{g, m}
			}
			for _, v := range set {
				var total, tail int64
				n := 0
				for _, c := range v {
					total += c.size
					tail += c.size + packRecordHeaderSize
					if tail >= target {
						n++
						tail = 0
					}
				}
				if tail > 0 && (n == 0 || tail >= target/packMinFraction) {
					n++
				}
				o.pack += n
				o.records += len(v)
				o.bytes += total + int64(len(v))*s.newPackRecordBytes() + int64(n)*packFixedBytes
			}
		}
		return o
	}
	full = predict(all)
	metaNS = time.Since(before).Nanoseconds()
	before = time.Now()
	h := &packHandles{}
	defer h.close()
	for k, v := range all {
		for _, c := range v {
			if _, e := s.casReadH(c.sum, skip, h); e != nil {
				need[k] = append(need[k], c)
			}
		}
	}
	checked = predict(need)
	proofNS = time.Since(before).Nanoseconds()
	return
}

func lr807Corpus(t *testing.T, path string) [][]byte {
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	a := tar.NewReader(z)
	var out [][]byte
	for len(out) < 192 {
		hdr, e := a.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if hdr.Typeflag != tar.TypeReg || hdr.Size < 8192 || hdr.Size > 2<<20 {
			continue
		}
		d, e := io.ReadAll(a)
		mustOK(t, e)
		for len(d) >= 4096 && len(out) < 192 {
			end := min(len(d), 4096+findCDCBoundary(d[4096:])/3)
			if end < 4096 {
				t.Fatal("invalid fixture boundary")
			}
			out = append(out, d[:end])
			d = d[end:]
		}
	}
	if len(out) < 192 {
		t.Fatal("small source", len(out))
	}
	return out
}

func TestLR807RawStageForecastOnRepack(t *testing.T) {
	for _, corpus := range []string{"curl", "libarchive"} {
		data := lr807Corpus(t, os.Getenv("LR807_"+strings.ToUpper(corpus)))
		for _, packed := range []bool{false, true} {
			for _, dups := range []bool{false, true} {
				name := corpus
				if packed {
					name += "/compressed-source"
				} else {
					name += "/raw-source"
				}
				if dups {
					name += "/outside-copy"
				} else {
					name += "/unique"
				}
				t.Run(name, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					mustOK(t, e)
					defer s.Close()
					var enc *packCompressor
					if packed {
						enc = newPackCompressor()
					}
					keys := map[string]bool{}
					seen := map[[32]byte]bool{}
					keep := map[[32]byte][]byte{}
					pos := 0
					for i := 0; i < 24; i++ {
						b, e := s.newPackBuilder(tier(i%3), enc, 5)
						mustOK(t, e)
						for j := 0; j < 5; j++ {
							for {
								if pos >= len(data) {
									t.Fatal("not enough unique data")
								}
								d := data[pos]
								pos++
								k := sha256.Sum256(d)
								if seen[k] {
									continue
								}
								seen[k] = true
								b.Add(k, d)
								if j < 3 {
									keys[hex.EncodeToString(k[:])] = true
									keep[k] = d
									if dups && (i+j)%6 == 0 {
										mustOK(t, s.casRepairPublish(k, d))
									}
								}
								break
							}
						}
						p, en, e := b.Finish()
						mustOK(t, e)
						_, e = s.publishPackExact(tier(i%3), p, en, &b.sum)
						mustOK(t, e)
					}
					rr := reachabilityResult{ReferencedChunks: keys, JournalOK: true}
					o := repackOptions{TargetBytes: 96 << 10, MaxLivePercent: 100, DryRun: true}
					start := time.Now()
					estimate, e := s.repack(&rr, o)
					mustOK(t, e)
					cheapNS := time.Since(start).Nanoseconds()
					if len(estimate.Selected) != 24 {
						t.Fatal("wrong selection", len(estimate.Selected))
					}
					initial := hashDirs(t, s.root, "packs")
					full, checked, metaNS, proofNS := lr807Predict(t, s, estimate.Selected, rr.liveSet(), o.TargetBytes)
					if initial != hashDirs(t, s.root, "packs") {
						t.Fatal("forecast modified packs")
					}
					var peak, allocated int64
					var syncs int
					withTestHook(t, func(p string) {
						if p != hookPackAfterSync {
							return
						}
						var logical, physical int64
						syncs++
						for j := range numTiers {
							dir := tierTmpDir(s.root, tier(j))
							e := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
								if os.IsNotExist(err) {
									return nil
								}
								if err != nil {
									return err
								}
								if d.IsDir() || !strings.HasPrefix(d.Name(), "pack-") || !strings.HasSuffix(d.Name(), ".tmp") {
									return nil
								}
								st, e := d.Info()
								if e != nil {
									return e
								}
								logical += st.Size()
								physical += st.Sys().(*syscall.Stat_t).Blocks * 512
								return nil
							})
							mustOK(t, e)
						}
						peak = max(peak, logical)
						allocated = max(allocated, physical)
					})
					o.DryRun = false
					report, e := s.repack(&rr, o)
					mustOK(t, e)
					if syncs != checked.pack || peak != checked.bytes || report.PacksWritten != checked.pack || report.BytesWritten != checked.bytes || report.RecordsCopied != checked.records {
						t.Fatal("forecast did not match actual", checked, report.PacksWritten, report.BytesWritten, report.RecordsCopied, peak, syncs)
					}
					if peak > full.bytes || syncs > full.pack || checked.records > full.records {
						t.Fatal("unexpected pessimistic result", full, checked)
					}
					if (checked.records < full.records) != dups {
						t.Fatal("outside copy control not exercised", full, checked)
					}
					mustOK(t, s.Close())
					re, e := OpenStore(dir)
					mustOK(t, e)
					defer re.Close()
					for k, w := range keep {
						d, e := re.casRead(k)
						if e != nil || !bytes.Equal(d, w) {
							t.Fatal("reopened bytes changed", k, e)
						}
					}
					t.Logf("LR807 %s stock=%d/%d/%d meta=%d/%d/%d proof=%d/%d/%d stage_logical=%d stage_allocated=%d survivors=%d ns=%d/%d/%d",
						name, estimate.PacksWritten, estimate.RecordsCopied, estimate.BytesWritten,
						full.pack, full.records, full.bytes, checked.pack, checked.records, checked.bytes, peak, allocated, len(keep), cheapNS, metaNS, proofNS)
				})
			}
		}
	}
}
