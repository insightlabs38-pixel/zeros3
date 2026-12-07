package main

import (
	"bytes"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type ma422Read struct {
	in []byte
	b  int64
}

func (r *ma422Read) ReadAt(p []byte, off int64) (int, error) {
	r.b += int64(len(p))
	return bytes.NewReader(r.in).ReadAt(p, off)
}
func TestMA422ExeClippedWindow(t *testing.T) {
	path := os.Getenv("MA422_TOOL_BINARY")
	if path == "" {
		var e error
		path, e = os.Executable()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	im, e := exeParse(raw)
	if e != nil {
		t.Fatal(e)
	}
	canon := slices.Clone(raw)
	table, e := exeNormalize(canon, im)
	if e != nil {
		t.Fatal(e)
	}
	sizes := []int64{1, 4, 4096, 65536}
	random := rand.New(rand.NewPCG(422, 1))
	for _, n := range sizes {
		var sumA, sumB, queries int64
		for i, r := range table.regions {
			if !r.code {
				continue
			}
			var starts []int64
			for _, at := range []int64{0, 1, 8, exeBlock - 9, exeBlock - 1, exeBlock, exeBlock + 1, r.size - 1} {
				if at >= 0 && at < r.size {
					starts = append(starts, at)
				}
			}
			for j := 0; j < 256; j++ {
				starts = append(starts, int64(random.Uint64()%uint64(r.size)))
			}
			for _, a := range starts {
				b := min(a+n, r.size)
				before, after := &ma422Read{in: canon}, &ma422Read{in: canon}
				var old, cur bytes.Buffer
				if e := table.ma420OrigRegion(i, before, a, b, &old); e != nil {
					t.Fatal(e)
				}
				if e := table.readRegion(i, after, a, b, &cur); e != nil {
					t.Fatal(e)
				}
				if !bytes.Equal(old.Bytes(), cur.Bytes()) || !bytes.Equal(cur.Bytes(), raw[r.off+a:r.off+b]) {
					t.Fatal("range differs", i, a, b)
				}
				if after.b > before.b {
					t.Fatal("higher body read", i, a, b)
				}
				sumA += before.b
				sumB += after.b
				queries++
			}
		}
		if queries == 0 {
			t.Fatal("no code-region reads")
		}
		t.Logf("MA422 bytes %d requested_width %d queries %d original_body_B %d clipped_body_B %d", len(raw), n, queries, sumA, sumB)
	}
}
