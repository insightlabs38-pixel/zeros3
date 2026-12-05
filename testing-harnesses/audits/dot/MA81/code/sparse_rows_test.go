package main

import (
	"fmt"
	"testing"
)

func TestMA81SparseCollisionRows(t *testing.T) {
	d := hcBrotliz3_theDict.Load()
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	d = hcBrotliz3_theDict.Load()
	work := &hcBrotliz3_probeWork{}
	comparisons := 0
	for _, q := range []int{5, 9, 7, 6, 8, 5, 9} {
		sparse := hcBrotliz3_newHasher(q, 20, 0, (1<<21)-1, false, d, work)
		dense := hcBrotliz3_newHasher(q, 20, 0, (1<<21)-1, false, d, nil)
		for i := 0; i < 131200; i++ {
			key := uint32(0)
			if i%5 == 0 {
				key = uint32(i/5%1024 + 1)
			}
			row := sparse.bucket(key)
			sparse.pushBucket(key, row, uint32(i))
			dense.buckets[key<<dense.blockBits+uint32(dense.num[key])&dense.blockMask] = uint32(i)
			dense.num[key]++
			if sparse.num[key] != dense.num[key] {
				t.Fatalf("counter q=%d i=%d", q, i)
			}
			if i%17 == 0 || i > 131000 {
				row = sparse.bucket(key)
				before := dense.buckets[key<<dense.blockBits : (key+1)<<dense.blockBits]
				stop := min(uint32(dense.num[key]), dense.blockSize)
				for x := uint32(0); x < stop; x++ {
					comparisons++
					if row[x] != before[x] {
						t.Fatalf("row q=%d key=%d position=%d idx=%d", q, key, i, x)
					}
				}
			}
		}
		fmt.Printf("quality=%d active_rows=%d small-cap=%d spill-cap=%d\n", q, len(work.spill)/int(sparse.blockSize), cap(work.small)*4, cap(work.spill)*4)
		sparse.release()
		dense.release()
	}
	fmt.Println("exact collision cells compared", comparisons)
}
