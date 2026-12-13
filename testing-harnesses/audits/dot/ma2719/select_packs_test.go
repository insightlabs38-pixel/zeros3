package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"testing"
	"unsafe"
)

func ma2719Stock(in []packUsage, limit int) []packUsage {
	slices.SortStableFunc(in, func(a, b packUsage) int { return cmp.Compare(b.benefit(), a.benefit()) })
	return in[:limit]
}

func ma2719Inputs(n int, shape string) []packUsage {
	r := rand.New(rand.NewSource(int64(n)))
	out := make([]packUsage, n)
	for i := range out {
		// idx intentionally does not equal sequence order: previous selectors
		// can append forgotten tiers and compressible packs in separate passes.
		u := packUsage{idx: int32(n - i*3), Tier: "hot", ID: strconv.Itoa(i), Size: 4 << 20, Records: 73, LiveRecords: 55}
		switch shape {
		case "ties":
			u.Reclaimable = int64(i%19) * 1024
		case "ordered":
			u.Reclaimable = int64(n - i)
		case "reverse":
			u.Reclaimable = int64(i)
		case "extreme":
			u.Reclaimable = math.MinInt64 + int64(r.Intn(3))
			u.gain = math.MinInt64
			if i%11 == 0 {
				u.gain = math.MaxInt64 - int64(i%5)
			}
		default:
			u.Reclaimable = r.Int63n(1 << 21)
			if i%11 == 0 {
				u.gain = 1<<20 + r.Int63n(1<<20)
			}
		}
		out[i] = u
	}
	return out
}
func TestMA2719StableRepackSelection(t *testing.T) {
	for _, n := range []int{2, 7, 255, 256, 257, 1024, 8192} {
		for _, k := range []int{1, min(9, n-1), max(1, n/8), min(n-1, n/8+1), n - 1} {
			for _, shape := range []string{"varied", "ties", "ordered", "reverse", "extreme"} {
				in := ma2719Inputs(n, shape)
				a := ma2719Stock(slices.Clone(in), k)
				b := selectRepackTop(slices.Clone(in), k)
				if !slices.Equal(a, b) {
					t.Fatalf("selection or stable tie changed n=%d k=%d %s", n, k, shape)
				}
				if n >= 256 && k <= n/8 && cap(b) != k {
					t.Fatalf("wide inventory remains retained n=%d k=%d", n, k)
				}
			}
		}
	}
	t.Logf("descriptor footprint=%d", unsafe.Sizeof(packUsage{}))
}

func TestMA2719WideRepackAppliesExactly(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	ref := map[string]bool{}
	data := map[[32]byte][]byte{}
	for i := range 270 {
		p, e := s.newPackBuilder(tierHot, nil, 4)
		mustOK(t, e)
		for j := range 4 {
			body := genRandomBytes(int64(271900+i*4+j), 1024+(i%19)*16+j)
			sum := sha256.Sum256(body)
			p.Add(sum, body)
			if j == 0 && i%3 != 0 {
				ref[hex.EncodeToString(sum[:])] = true
				data[sum] = body
			}
		}
		pth, entries, e := p.Finish()
		if e != nil {
			p.Abort()
			t.Fatal(e)
		}
		_, e = s.publishPackExact(tierHot, pth, entries, &p.sum)
		mustOK(t, e)
	}
	root := s.root
	eligible := selectRepackPacks(s.packUsages(ref), 50, false)
	if len(eligible) < 256 {
		t.Fatal("wide selector not exercised", len(eligible))
	}
	const n = 12
	want := ma2719Stock(slices.Clone(eligible), n)
	rr := reachabilityResult{ReferencedChunks: ref, JournalOK: true}
	opt := repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50, MaxSourcePacks: n, DryRun: true}
	signature := hashDirs(t, root, "packs")
	dry, e := s.repack(&rr, opt)
	mustOK(t, e)
	if !slices.Equal(want, dry.Selected) || dry.PacksDeferred != len(eligible)-n || signature != hashDirs(t, root, "packs") {
		t.Fatal("dry selection or pack bytes changed")
	}
	opt.DryRun = false
	result, e := s.repack(&rr, opt)
	mustOK(t, e)
	if !slices.Equal(result.Selected, want) || result.PacksDeleted != n {
		t.Fatal("applied different selection", result.PacksDeleted)
	}
	mustOK(t, s.Close())
	reopened, e := OpenStore(root)
	mustOK(t, e)
	defer reopened.Close()
	for id := range ref {
		sum, e := decodeHexSHA256(id)
		mustOK(t, e)
		got, e := reopened.casRead(sum)
		if e != nil || !bytes.Equal(got, data[sum]) {
			t.Fatal("live chunk changed on reopen", id, e)
		}
	}
	t.Logf("MA2719 eligible=%d selected=%d deferred=%d survivors=%d", len(eligible), n, result.PacksDeferred, len(ref))
}

var ma2719Result []packUsage

func BenchmarkMA2719SourceLimit(b *testing.B) {
	for _, c := range []struct {
		n, k  int
		shape string
	}{{256, 32, "varied"}, {2048, 32, "varied"}, {32768, 64, "varied"}, {32768, 512, "ties"}, {32768, 64, "ordered"}, {32768, 64, "reverse"}, {32768, 8192, "ties"}} {
		in := ma2719Inputs(c.n, c.shape)
		for _, r := range []struct {
			name string
			fn   func([]packUsage, int) []packUsage
		}{{"stock", ma2719Stock}, {"top", selectRepackTop}} {
			b.Run(fmt.Sprintf("%d/%d/%s/%s", c.n, c.k, c.shape, r.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					ma2719Result = r.fn(slices.Clone(in), c.k)
				}
			})
		}
	}
}
