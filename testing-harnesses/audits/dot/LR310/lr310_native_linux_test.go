package main

import (
	"bytes"
	"crypto/sha256"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type lr306Foot struct {
	whole                 int64
	pack                  [numTiers]int64
	codecs                [16]int64
	hotRaw, hotCompressed int64
}

func lr306MeasureFiles(t *testing.T, dir string, s *Store) lr306Foot {
	t.Helper()
	var f lr306Foot
	e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Mode().IsRegular() {
			f.whole += info.Size()
		}
		return nil
	})
	mustOK(t, e)
	packs, e := listPackInventory(dir, s.formatSnapshot().StoreFormatVersion)
	mustOK(t, e)
	for _, p := range packs {
		n, rows, e := loadPackFile(p.path)
		mustOK(t, e)
		f.pack[p.t] += n.size
		for _, r := range rows {
			if r.codec >= uint8(len(f.codecs)) {
				t.Fatalf("unknown codec %d", r.codec)
			}
			f.codecs[r.codec]++
			if p.t == tierHot {
				if r.codec == packCodecRaw {
					f.hotRaw++
				} else {
					f.hotCompressed++
				}
			}
		}
	}
	return f
}

func lr306VerifyContent(t *testing.T, s *Store, old, newest map[string][32]byte) {
	t.Helper()
	v, e := s.Verify(true)
	mustOK(t, e)
	if !v.OK() {
		t.Fatalf("invalid native store: %v", v.Issues)
	}
	for key, sum := range newest {
		_, b, e := s.GetObject("source", key)
		mustOK(t, e)
		if sha256.Sum256(b) != sum {
			t.Fatalf("current content changed %q", key)
		}
	}
	snaps, issues := s.scanSnapshots()
	if len(snaps) != 1 || len(issues) != 0 || len(snaps[0].Entries) != len(old) {
		t.Fatalf("old snapshot set changed packs=%d issues=%v", len(snaps), issues)
	}
	for _, row := range snaps[0].Entries {
		sum, ok := old[row.Key]
		if !ok || sha256.Sum256(tierManifestBytes(t, s, row.ManifestUUID)) != sum {
			t.Fatalf("snapshot bytes changed %q", row.Key)
		}
	}
	for _, row := range mustSnapshotHistory(t, s) {
		sum, ok := old[row.key]
		if !ok || sha256.Sum256(tierManifestBytes(t, s, row.entry.manifestUUID)) != sum {
			t.Fatalf("retained history bytes changed %q", row.key)
		}
	}
}

type lr306Query struct {
	name  string
	r     byteRange
	want  []byte
	whole [32]byte
}

func lr306Requests(t *testing.T, s *Store, current map[string][32]byte) []lr306Query {
	t.Helper()
	keys := slices.Sorted(maps.Keys(current))
	var rows []lr306Query
	for i := 0; i < len(keys) && len(rows) < 256; i += max(1, len(keys)/300) {
		k := keys[i]
		_, b, e := s.GetObject("source", k)
		mustOK(t, e)
		if len(b) < 256 {
			continue
		}
		a := min(i%173+17, len(b)-192)
		rows = append(rows, lr306Query{k, byteRange{int64(a), int64(a + 191)}, bytes.Clone(b[a : a+192]), current[k]})
	}
	if len(rows) < 32 {
		t.Fatalf("only %d qualifying native range targets", len(rows))
	}
	return rows
}

func lr306Latency(t *testing.T, s *Store, requests []lr306Query, partial bool) (int64, int64) {
	t.Helper()
	d := make([]int64, 0, 3*len(requests))
	start := ma483CPU(t)
	for range 3 {
		for _, x := range requests {
			at := time.Now()
			if partial {
				_, _, b, e := s.GetObjectRange("source", x.name, x.r)
				d = append(d, time.Since(at).Nanoseconds())
				mustOK(t, e)
				if !bytes.Equal(b, x.want) {
					t.Fatalf("range mismatch %q", x.name)
				}
			} else {
				_, b, e := s.GetObject("source", x.name)
				d = append(d, time.Since(at).Nanoseconds())
				mustOK(t, e)
				if sha256.Sum256(b) != x.whole {
					t.Fatalf("whole mismatch %q", x.name)
				}
			}
		}
	}
	cpu := ma483CPU(t) - start
	slices.Sort(d)
	return d[95*(len(d)-1)/100], cpu.Nanoseconds()
}

func TestLR310SignedHotRaw(t *testing.T) {
	corpus := os.Getenv("LR304_CORPUS")
	if corpus == "" {
		t.Skip("exact native source archive fixtures required")
	}
	useProductionLayout(t)
	for _, row := range []struct{ family, old, new string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	} {
		t.Run(row.family, func(t *testing.T) {
			seed := t.TempDir()
			s, e := OpenStore(seed)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("source"))
			old, _ := lr304OneArchive(t, s, filepath.Join(corpus, row.old), nil)
			tierPublishSnapshot(t, s, "source")
			newest, _ := lr304OneArchive(t, s, filepath.Join(corpus, row.new), old)
			s.sealSegments()
			lr306VerifyContent(t, s, old, newest)
			base := lr306MeasureFiles(t, seed, s)
			requests := lr306Requests(t, s, newest)
			mustOK(t, s.Close())
			modes := []string{"raw", "selective-cold", "selective-raw-hot", "raw-alias"}
			if os.Getenv("LR310_REVERSE") == "1" {
				slices.Reverse(modes)
			}
			for _, m := range modes {
				t.Run(m, func(t *testing.T) {
					dir := t.TempDir()
					mustOK(t, os.CopyFS(dir, os.DirFS(seed)))
					var applied RebalanceResult
					var elapsed time.Duration
					if m != "raw" && m != "raw-alias" {
						tierMustSet(t, dir, "history", "source", "", "cold")
						tierMustSet(t, dir, "snapshot", "source", "", "cold")
						at := time.Now()
						applied, e = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true, keepHotRaw307: m == "selective-raw-hot"})
						elapsed = time.Since(at)
						mustOK(t, e)
						if !applied.LiveSetOK || applied.RootCounts["current"] != len(newest) {
							t.Fatalf("unexpected native tier apply: %+v", applied)
						}
					}
					s, e := OpenStore(dir)
					mustOK(t, e)
					lr306VerifyContent(t, s, old, newest)
					f := lr306MeasureFiles(t, dir, s)
					if m == "selective-raw-hot" && f.hotCompressed != 0 {
						t.Fatalf("fresh raw-hot fixture recompressed %d hot rows", f.hotCompressed)
					}
					full, cFull := lr306Latency(t, s, requests, false)
					part, cPart := lr306Latency(t, s, requests, true)
					signedFull, signedRange, signedCPU := lr310SignedPair(t, s, requests)
					t.Logf("LR310 signed family=%s arm=%s requests=%d fullP95NS=%d rangeP95NS=%d verifiedCPU=%d exact=true", row.family, m, len(requests)*4, signedFull, signedRange, signedCPU)
					mustOK(t, s.Close())
					t.Logf("LR310 family=%s arm=%s rawB=%d actualB=%d hotB=%d warmB=%d coldB=%d hotRaw=%d hotCompressed=%d hotLogical=%d coldLogical=%d writtenB=%d moved=%d rewritten=%d dictionaries=%d applyNS=%d rawRows=%d deflateRows=%d nativeRows=%d queries=%d fullP95NS=%d rangeP95NS=%d fullCheckedCPU=%d rangeCheckedCPU=%d exact=true", row.family, m, base.whole, f.whole, f.pack[tierHot], f.pack[tierWarm], f.pack[tierCold], f.hotRaw, f.hotCompressed, applied.LogicalBytesByTarget["hot"], applied.LogicalBytesByTarget["cold"], applied.BytesWritten, applied.PacksMoved, applied.PacksRewritten, applied.DictsKept, elapsed.Nanoseconds(), f.codecs[packCodecRaw], f.codecs[packCodecDeflate], f.codecs[packCodecNative], len(requests)*3, full, part, cFull, cPart)
				})
			}
		})
	}
}
