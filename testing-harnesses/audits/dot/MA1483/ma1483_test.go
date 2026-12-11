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

func TestMA1483SustainedBurstPressure(t *testing.T) {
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
		clear(ma1483Seen)
		ma1483Ghost = nil
		ma1483Hand = 0
		ma1483ResetProb()
		packDicts.Unlock()
	}
	defer func() { reset(); ma1483Capacity = packDictCacheEntries; ma1483Policy = 0; ma1483DictRead = nil }()
	ma1483Capacity = packDictCacheEntries
	for _, shape := range []string{"serial-burst", "three-burst", "burst-scan"} {
		rng := rand.New(rand.NewPCG(97, 594))
		seq := make([]int, 3072)
		for i := range seq {
			if i < 64 {
				seq[i] = i
				continue
			}
			j := i - 64
			if shape == "burst-scan" && j%17 >= 12 {
				seq[i] = j % 24
				continue
			}
			burst := j / 17
			if shape == "three-burst" {
				burst = 3*burst + j%3
			}
			if shape == "burst-scan" && j%43 == 0 {
				burst = rng.IntN(130)
			}
			seq[i] = 24 + (burst*17)%131
		}
		for pair := 0; pair < 3; pair++ {
			for off := 0; off < 4; off++ {
				policy := []int{0, 4, 5, 6}[(pair+off)%4]
				reset()
				ma1483Policy = policy
				loads, layout, dict, phaseMiss := 0, 0, 0, 0
				pos := 0
				ma1483DictRead = func(kind, n int) {
					if kind == 0 {
						layout += n
					} else {
						dict += n
						loads++
						if pos >= 64 && pos < 128 {
							phaseMiss++
						}
					}
				}
				start := time.Now()
				for j, i := range seq {
					pos = j
					value, e := st.dictFor(int32(i))([32]byte{})
					mustOK(t, e)
					if policy >= 5 && (len(packDicts.m) > 64 || len(ma1483GhostOrder) > 128 || len(ma1483Protected)+len(ma1483Probation) != len(packDicts.m)) {
						t.Fatal("accounting invariant")
					}
					if !bytes.Equal(value.data, expected[i]) {
						t.Fatal("verified bytes returned for wrong pack", i)
					}
				}
				elapsed := time.Since(start)
				ma1483DictRead = nil
				t.Logf("MA1483 pressure shape=%s pair=%d policy=%d requests=%d misses=%d layout=%d dict=%d first_shift_misses=%d ns=%d",
					shape, pair, policy, len(seq), loads, layout, dict, phaseMiss, elapsed.Nanoseconds())
			}
		}
	}
}
