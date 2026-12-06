package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestMA100Class(t *testing.T) {
	count := 0
	for _, n := range []int{0, 1, 2, 16, 64, 512, 2048} {
		for _, shape := range []int{0, 1, 2, 3, 4} {
			ids := ma100IDs(n, shape)
			hs := make([]int, n)
			rng := rand.New(rand.NewSource(int64(n + 7*shape)))
			for i, h := range rng.Perm(n) {
				hs[i] = 7*h - 11
				if i > 0 && (shape == 1 || shape == 3) && i%3 == 1 {
					ids[i] = ids[i-1]
				}
				if i > 0 && (shape == 2 || shape == 3 || shape == 4) && i%4 == 1 {
					hs[i] = hs[i-1]
				}
			}
			for k := 1; k <= 4; k++ {
				a, w := repIXNewClassIndex(hs, ids, k), ma100NewOldClass(hs, ids, k)
				if a.Collisions() != w.Collisions() || a.Duplicates() != w.Duplicates() {
					t.Fatal(n, shape, k, "class sizes")
				}
				for i := 0; i <= n; i++ {
					h := 7*i - 11
					ab, ae := a.Put(nil, h)
					wb, we := w.Put(nil, h)
					if !bytes.Equal(ab, wb) || !ma100Err(ae, we) {
						t.Fatal(n, shape, k, h, "class put", ae, we)
					}
					for _, q := range [][]byte{ab, append(bytes.Clone(ab), 1, 2, 3)} {
						av, ar, ae := a.Get(q)
						wv, wr, we := w.Get(q)
						if av != wv || !bytes.Equal(ar, wr) || !ma100Err(ae, we) {
							t.Fatal(n, shape, k, h, "class get", ae, we)
						}
						count++
					}
				}
			}
		}
	}
	t.Logf("exact class lookups: %d", count)
}

func FuzzMA100ReferenceAndComponents(f *testing.F) {
	f.Add([]byte("bounded stream"), uint8(6), uint8(2))
	f.Add([]byte{}, uint8(8), uint8(4))
	f.Fuzz(func(t *testing.T, input []byte, slots, k uint8) {
		if len(input) > 4096 {
			return
		}
		n := int(slots % 16)
		ap, as, ae := repIXSplitComp(input, n)
		wp, ws, we := ma100repIXSplitComp(input, n)
		if !ma100Err(ae, we) || !bytes.Equal(ap, wp) || len(as) != len(ws) {
			t.Fatal("different component result")
		}
		for i := range as {
			if !bytes.Equal(as[i], ws[i]) {
				t.Fatal("different component bytes")
			}
		}
		count := min(128, (len(input)+31)/32)
		ids := make([]repIXIdentity, count)
		for i := range ids {
			copy(ids[i][:], input[i*32:])
		}
		a, w := repIXNewPrefixIndex(ids, int(k%4)+1), ma100NewPrefix(ids, int(k%4)+1)
		ai, ar, ae := a.Get(input)
		wi, wr, we := w.Get(input)
		if ai != wi || !bytes.Equal(ar, wr) || !ma100Err(ae, we) {
			t.Fatal("different lookup")
		}
	})
}
