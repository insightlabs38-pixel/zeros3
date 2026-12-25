package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func js787(t *testing.T, path string) []byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	for {
		h, e := r.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == "package/lib/tsc.js" {
			b, e := io.ReadAll(io.LimitReader(r, 512<<10))
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
	}
}
func progressive793(r *rawSampler, u packUsage, limit int64) (initial, refined, spread float64, firstBytes int64, err error) {
	_, es, err := loadPackFile(r.st.packs[u.idx].path)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	ends := make([]int64, len(es))
	var total int64
	for i, e := range es {
		if e.codec != packCodecRaw || e.logical == 0 || e.logical > 4096 {
			return 0, 0, 0, 0, fmt.Errorf("unsupported fixture")
		}
		total += int64(e.logical)
		ends[i] = total
	}
	got := map[int]float64{}
	var sum, ss float64
	var n int
	sample := func(at int64) (bool, error) {
		i, _ := slices.BinarySearch(ends, at+1)
		f, ok := got[i]
		if !ok {
			e := es[i]
			if r.read >= rawSamplePackBytes || int64(e.logical) > limit-r.read {
				return false, nil
			}
			loc := packLoc{pack: u.idx, tier: u.tier, codec: e.codec, logical: e.logical, stored: e.stored, off: e.off}
			data, err := r.st.readPackedH(e.sha, loc, &r.handles)
			if err != nil {
				return false, err
			}
			if sha256.Sum256(data) != e.sha {
				return false, fmt.Errorf("sample identity")
			}
			r.read += int64(len(data))
			if out, codec := r.comp.encode(data); codec != packCodecRaw {
				f = float64(len(data)-len(out)) / float64(len(data))
			}
			got[i] = f
		}
		sum += f
		ss += f * f
		n++
		return true, nil
	}
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	for _, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		ok, e := sample(lo + rng.Int64N(max(1, hi-lo)))
		if e != nil {
			return 0, 0, 0, 0, e
		}
		if !ok {
			break
		}
	}
	if n == 0 {
		return 0, 0, 0, 0, errRawSampleBudget
	}
	initial = sum / float64(n)
	spread = math.Sqrt(max(0, ss/float64(n)-initial*initial) / float64(n))
	firstBytes = r.read
	// Visit 64 further equal-byte strata in bit-reversed order so even a budget-cut prefix spans the pack.
	for j := 0; j < 64; j++ {
		k := 0
		for bit := 0; bit < 6; bit++ {
			k = k*2 + (j>>bit)&1
		}
		lo, hi := int64(k)*total/64, int64(k+1)*total/64
		ok, e := sample(lo + rng.Int64N(max(1, hi-lo)))
		if e != nil {
			return 0, 0, 0, 0, e
		}
		if !ok {
			break
		}
	}
	return initial, sum / float64(n), spread, firstBytes, nil
}
func TestBacklogRawVariance793(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_793_ROOT")
	goSrc, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	ts := js787(t, "/tmp/zs-ts528-corpus/2.0.10.tgz")
	compressed, e := os.ReadFile("/tmp/zs-ts528-corpus/3.9.10.tgz")
	if e != nil {
		t.Fatal(e)
	}
	families := []struct {
		name string
		data []byte
	}{{"real-go", goSrc}, {"real-cldr", other}, {"real-ts", ts}}
	if os.Getenv("ZEROS3_793_DEV") == "1" {
		families = nil
		logs, _ := filepath.Glob(filepath.Join(root, "f49-measure", "*data", "*.log"))
		slices.Sort(logs)
		for _, path := range logs {
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			if len(b) >= 128<<10 {
				families = append(families, struct {
					name string
					data []byte
				}{filepath.Base(path), b})
			}
		}
		if len(families) != 8 {
			t.Fatal("expected eight development log families", len(families))
		}
		compressed, e = os.ReadFile("/tmp/zs-ts528-corpus/4.3.3.tgz")
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, f := range families {
		for _, variable := range []bool{false, true} {
			for _, mix := range []int{55, 65, 75, 85, 95} {
				for _, dead := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/var-%t/mix-%d/dead-%t", f.name, variable, mix, dead), func(t *testing.T) {
						raw := f.data[:min(len(f.data), 512<<10)]
						var all, kept []rec782
						seen := map[[32]byte]bool{}
						for at, i := 0, 0; at < len(raw); i++ {
							w := 1024
							if variable {
								w = []int{512, 1024, 2048, 4096}[i%4]
							}
							if at+w > len(raw) {
								break
							}
							data := raw[at : at+w]
							at += w
							if (i*37)%100 < mix {
								off := (i*131071 + 177) % (len(compressed) - w)
								data = compressed[off : off+w]
							}
							sum := sha256.Sum256(data)
							if seen[sum] {
								continue
							}
							seen[sum] = true
							r := rec782{sum, data}
							all = append(all, r)
							if !dead || i%9 != 0 {
								kept = append(kept, r)
							}
						}
						if len(kept) < 64 {
							t.Fatal("insufficient fixture", len(kept))
						}
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						live := &liveSet{chunks: newDigestTable(len(kept)), manifests: newDigestTable(0)}
						sink := s.newPackSink(32 << 20)
						for _, p := range all {
							if e = sink.putEncoded(p.sum, p.data, p.data, packCodecRaw); e != nil {
								t.Fatal(e)
							}
						}
						if e = sink.Flush(); e != nil {
							t.Fatal(e)
						}
						for _, r := range kept {
							live.chunks.put(r.sum, int64(len(r.data)))
						}
						us := s.packUsagesLive(live)
						var u packUsage
						count := 0
						for _, p := range us {
							if p.rawCandidate() {
								u = p
								count++
							}
						}
						if count != 1 {
							t.Fatal("expected raw native pack", count)
						}
						stock := newRawSampler(s.packSnap(), live, 0)
						now := time.Now()
						f1, e := stock.saving(u, rawSamplePackBytes)
						if e != nil {
							t.Fatal(e)
						}
						stockTime := time.Since(now)
						stockBytes := stock.read
						stock.close()
						ref := newRawSampler(s.packSnap(), live, 0)
						now = time.Now()
						f0, f2, spread, firstBytes, e := progressive793(ref, u, rawSamplePackBytes)
						refTime := time.Since(now)
						refBytes := ref.read
						ref.close()
						if e != nil || math.Float64bits(f0) != math.Float64bits(f1) || stockBytes != firstBytes || refBytes > rawSamplePackBytes {
							t.Fatal("progressive stock equality", e, f0, f1, firstBytes, stockBytes, refBytes)
						}
						var cands []compactCandidate
						by := map[[32]byte][]byte{}
						for _, r := range kept {
							cands = append(cands, compactCandidate{sum: r.sum, size: int64(len(r.data))})
							by[r.sum] = r.data
						}
						ctx := chooseSmallRecordContext(cands, func(id [32]byte) ([]byte, error) { return by[id], nil }, newPackCompressor())
						rawPack, _ := build782(t, s, all, nil, false)
						compressedPack, _ := build782(t, s, kept, ctx, true)
						exact := float64(rawPack-compressedPack) / float64(rawPack)
						p1 := float64(u.gainOf(f1)) / float64(u.Size)
						p2 := float64(u.gainOf(f2)) / float64(u.Size)
						chosen := p1
						one, two := p1, p1
						if abs787(p1-.25) <= .05 {
							chosen = p2
						}
						width := spread * float64(u.LiveLogicalBytes) / float64(u.Size)
						if abs787(p1-.25) <= width {
							one = p2
						}
						if abs787(p1-.25) <= 2*width {
							two = p2
						}
						t.Logf("rawvariance793 family=%s variable=%t mix=%d dead=%t stock=%.6f refined=%.6f fixed=%.6f one=%.6f two=%.6f actual=%.6f spread=%.6f stock_bytes=%d refined_bytes=%d stock_time=%s refined_time=%s stock_pass=%t refined_pass=%t fixed_pass=%t one_pass=%t two_pass=%t actual_pass=%t", f.name, variable, mix, dead, p1, p2, chosen, one, two, exact, width, stockBytes, refBytes, stockTime, refTime, p1 >= .25, p2 >= .25, chosen >= .25, one >= .25, two >= .25, exact >= .25)

					})
				}
			}
		}
	}
}
func abs787(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
