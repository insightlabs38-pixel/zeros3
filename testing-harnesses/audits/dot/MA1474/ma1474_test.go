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

func TestMA1474NativePresetCachePressure(t *testing.T) {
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
			b, e := os.ReadFile(x.path)
			mustOK(t, e)
			d, e := packDictCopy(x.path, [32]byte{})
			mustOK(t, e)
			for i := 0; i < 8; i++ {
				dst := filepath.Join(far, fmt.Sprintf("%d-%d", n, i))
				mustOK(t, os.Mkdir(dst, 0700))
				y := x
				y.path = filepath.Join(dst, filepath.Base(x.path))
				mustOK(t, os.WriteFile(y.path, b, 0600))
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
		clear(ma1474Seen)
		ma1474Ghost = nil
		ma1474Hand = 0
		packDicts.Unlock()
	}
	defer func() { reset(); ma1474Capacity = packDictCacheEntries; ma1474Policy = 0; ma1474DictRead = nil }()
	ma1474Capacity = 8
	for _, shape := range []string{"fit", "scan", "cycle-9", "shift"} {
		rng := rand.New(rand.NewPCG(31, 502))
		seq := make([]int, 768)
		for i := range seq {
			switch shape {
			case "fit":
				seq[i] = rng.IntN(6)
			case "scan":
				if i%4 == 0 {
					seq[i] = i/512*4 + rng.IntN(4)
				} else {
					seq[i] = 4 + i%12
				}
			case "cycle-9":
				seq[i] = i % 9
			case "shift":
				base := 0
				if i >= 384 {
					base = 8
				}
				if i%3 != 0 {
					seq[i] = base + rng.IntN(4)
				} else {
					seq[i] = rng.IntN(16)
				}
			}
		}
		for pair := 0; pair < 3; pair++ {
			for off := 0; off < 4; off++ {
				policy := (pair + off) % 4
				reset()
				ma1474Policy = policy
				loads, layout, dict := 0, 0, 0
				ma1474DictRead = func(kind, n int) {
					if kind == 0 {
						layout += n
					} else {
						dict += n
						loads++
					}
				}
				start := time.Now()
				for _, i := range seq {
					value, e := st.dictFor(int32(i))([32]byte{})
					mustOK(t, e)
					if !bytes.Equal(value.data, expected[i]) {
						t.Fatal("verified bytes returned for wrong pack", i)
					}
				}
				elapsed := time.Since(start)
				ma1474DictRead = nil
				t.Logf("MA1474 pressure shape=%s pair=%d policy=%d requests=%d misses=%d layout=%d dict=%d ns=%d",
					shape, pair, policy, len(seq), loads, layout, dict, elapsed.Nanoseconds())
			}
		}
	}
}
