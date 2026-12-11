package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA1481ProbationNativePressure(t *testing.T) {
	far := t.TempDir()
	var plans []packInfo
	var expected [][]byte
	for _, n := range []int{400, 1536} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("control"))
		objs := df47SmallObjects(n)
		for i := 0; i < n; i++ {
			k := fmt.Sprintf("o%03d", i)
			_, e = s.PutObject("control", k, objs[k], "application/json", nil)
			mustOK(t, e)
		}
		s.sealSegments()
		mustOK(t, s.Close())
		_, e = repackStore(dir, repackOptions{Compress: true, Recompress: true, MaxLivePercent: 100, TargetBytes: 64 << 20})
		mustOK(t, e)
		s, e = OpenStore(dir)
		mustOK(t, e)
		nPres := 0
		for _, x := range s.packSnap().packs {
			if !x.presetDict {
				continue
			}
			nPres++
			st, e := os.Stat(x.path)
			mustOK(t, e)
			if st.Size() == 0 {
				t.Fatal("empty verified native source")
			}
			d, e := packDictCopy(x.path, [32]byte{})
			mustOK(t, e)
			for i := 0; i < 80; i++ {
				dst := filepath.Join(far, fmt.Sprintf("%d-%d", n, i))
				mustOK(t, os.Mkdir(dst, 0700))
				y := x
				y.path = filepath.Join(dst, filepath.Base(x.path))
				mustOK(t, os.Link(x.path, y.path))
				if _, _, e := loadPackFile(y.path); e != nil {
					t.Fatal("native clone index proof", e)
				}
				plans = append(plans, y)
				expected = append(expected, d.data)
			}
		}
		if nPres != 1 {
			t.Fatal("fixture needs exactly one preset per size", nPres)
		}
		mustOK(t, s.Close())
	}
	st := &packState{packs: plans}
	reset := func() {
		packDicts.Lock()
		clear(packDicts.m)
		packDicts.order = nil
		clear(ma1481Seen)
		ma1481Ghost = nil
		ma1481Hand = 0
		ma1481ResetProb()
		packDicts.Unlock()
	}
	defer func() { reset(); ma1481Capacity = packDictCacheEntries; ma1481Policy = 0; ma1481DictRead = nil }()
	ma1481Capacity = packDictCacheEntries
	for _, shape := range []string{"fit", "scan", "cycle-65", "shift", "reuse-beyond-ghost", "burst", "recurrent-scan"} {
		rng := rand.New(rand.NewPCG(31, 502))
		seq := make([]int, 768)
		for i := range seq {
			switch shape {
			case "fit":
				seq[i] = rng.IntN(32)
			case "scan":
				if i%4 == 0 {
					seq[i] = rng.IntN(24)
				} else {
					seq[i] = 24 + i%136
				}
			case "cycle-65":
				seq[i] = i % 65
			case "reuse-beyond-ghost":
				seq[i] = i % 160
			case "burst":
				if i%17 < 12 {
					seq[i] = 28 + i/17
				} else {
					seq[i] = rng.IntN(24)
				}
			case "recurrent-scan":
				if i%5 == 0 {
					seq[i] = rng.IntN(16)
				} else {
					seq[i] = 16 + i%131
				}
			case "shift":
				base := 0
				if i >= 384 {
					base = 80
				}
				if i%3 != 0 {
					seq[i] = base + rng.IntN(48)
				} else {
					seq[i] = rng.IntN(160)
				}
			}
		}
		for pair := 0; pair < 3; pair++ {
			for off := 0; off < 4; off++ {
				policy := []int{0, 4, 5, 6}[(pair+off)%4]
				reset()
				ma1481Policy = policy
				loads, layout, dict, phaseMiss := 0, 0, 0, 0
				pos := 0
				ma1481DictRead = func(kind, n int) {
					if kind == 0 {
						layout += n
					} else {
						dict += n
						loads++
						if shape == "shift" && pos >= 384 && pos < 448 {
							phaseMiss++
						}
					}
				}
				start := time.Now()
				for j, i := range seq {
					pos = j
					value, e := st.dictFor(int32(i))([32]byte{})
					mustOK(t, e)
					if policy >= 5 && (len(packDicts.m) > 64 || len(ma1481GhostOrder) > 128 || len(ma1481Protected)+len(ma1481Probation) != len(packDicts.m)) {
						t.Fatal("accounting invariant")
					}
					if !bytes.Equal(value.data, expected[i]) {
						t.Fatal("verified bytes returned for wrong pack", i)
					}
				}
				elapsed := time.Since(start)
				ma1481DictRead = nil
				t.Logf("MA1481 pressure shape=%s pair=%d policy=%d requests=%d misses=%d layout=%d dict=%d first_shift_misses=%d ns=%d",
					shape, pair, policy, len(seq), loads, layout, dict, phaseMiss, elapsed.Nanoseconds())
			}
		}
	}
}
