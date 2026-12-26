package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogRealQuantProfiles1860(t *testing.T) {
	dir := os.Getenv("ZS_DOT_QUANT1860")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1860/data"
	}
	read := func(n string, want string) ([]byte, *ncNumcoreLayout) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			t.Fatal("fixture SHA", n)
		}
		l, e := authZN7Layout(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			t.Fatal(e)
		}
		return b, l
	}
	base, bl := read("stories15M.gguf", "61b50d457809a5194818fd22e6724b456cd7bb9a6264c52c8110684c53f3704a")
	bm := map[string]ncNumcoreTensor{}
	for _, b := range bl.T {
		bm[b.Name] = b
	}
	for _, f := range []struct{ name, sha string }{
		{"stories15M-q4_0.gguf", "6151b1929d7f5aa3385d9ddef3393e55587c0a55de661562322bc51dfda93a04"},
		{"stories15M-q8_0.gguf", "2eda49203f2f044f3dddf29a7dd7cc861ef5a0340f518a19613d73ba6d9c06b6"},
	} {
		raw, lay := read(f.name, f.sha)
		for _, half := range []bool{false, true} {
			rebuilt := bytes.Clone(raw)
			var matched, blocks, changed, pay, covered int64
			var compute time.Duration
			for _, tt := range lay.T {
				bt, ok := bm[tt.Name]
				if !ok || !bt.DT.IsFloat() || !tt.DT.IsQuant() {
					continue
				}
				q, el, by, n, cols, rows, ok := ncNumcore_qgeom(&tt)
				if !ok || bt.Len/int64(bt.DT.Width()) != n {
					continue
				}
				matched++
				covered += tt.Len
				batch := max(int64(1), 65536/cols)
				for row := int64(0); row < rows; row += batch {
					nr := min(batch, rows-row)
					elems := int(nr * cols)
					w := int64(bt.DT.Width())
					a := bt.Off + row*cols*w
					b := a + int64(elems)*w
					targetStart := tt.Off + row*cols/int64(el)*int64(by)
					targetEnd := targetStart + int64(elems/el*by)
					want := raw[targetStart:targetEnd]
					x := ncNumcore_floatsOf(ncNumcoreBase{DT: bt.DT, Data: base[a:b]}, half)
					got := make([]byte, len(want))
					start := time.Now()
					if e := ncQcoreQuantize(got, q, x, int(cols), nil, ncQcoreStrict); e != nil {
						t.Fatal(e)
					}
					compute += time.Since(start)
					p, c, m := ncNumcore_encodePatches(want, got, by)
					if e := ncNumcore_applyPatches(got, p, c, by); e != nil || !bytes.Equal(got, want) {
						t.Fatal("exact patch replay", e)
					}
					copy(rebuilt[targetStart:targetEnd], got)
					blocks += int64(len(want) / by)
					changed += int64(m)
					pay += int64(len(p))
				}
			}
			if matched == 0 || !bytes.Equal(rebuilt, raw) {
				t.Fatal("whole target mismatch", f.name)
			}
			t.Logf("published=%s viaF16=%t matchedTensors=%d covered=%d blocks=%d changed=%d patchBytes=%d compute=%v wholeSHA=%x", f.name, half, matched, covered, blocks, changed, pay, compute, sha256.Sum256(rebuilt))
		}
	}
	// Use complete real rows across varied actual tensors to compare the two
	// supported profiles where the source producer did not publish a matching
	// expected type. This is a differential profile screen only.
	var byType = map[ncQcoreType]int{}
	for _, bt := range bl.T {
		if !bt.DT.IsFloat() || bt.Cols < 256 || bt.Cols%256 != 0 {
			continue
		}
		cols := int(bt.Cols)
		rows := bt.Len / int64(bt.DT.Width()) / bt.Cols
		if rows == 0 {
			continue
		}
		for _, q := range []ncQcoreType{ncQcoreQ6_K, ncQcoreIQ4_NL, ncQcoreIQ4_XS, ncQcoreQ4_K, ncQcoreQ5_K} {
			if byType[q] >= 6 {
				continue
			}
			byType[q]++
			take := min(int64(8), rows)
			w := int64(bt.DT.Width())
			start := bt.Off + (rows-take)*int64(cols)*w
			x := ncNumcore_floatsOf(ncNumcoreBase{DT: bt.DT, Data: base[start : start+take*int64(cols)*w]}, false)
			for _, weighted := range []bool{false, true} {
				if !ncQcore_fusedPath(q, weighted) {
					continue
				}
				var weights []float32
				if weighted {
					weights = make([]float32, cols)
					for i := range weights {
						weights[i] = 0.25 + float32(i%19)/19
					}
				}
				n, e := ncQcoreOutLen(q, len(x), cols)
				if e != nil {
					t.Fatal(e)
				}
				a, b := make([]byte, n), make([]byte, n)
				for pair := 0; pair < 3; pair++ {
					for j := 0; j < 2; j++ {
						fused := (pair+j)%2 == 1
						ar, dst := ncQcoreStrict, a
						if fused {
							ar, dst = ncQcoreGCCFMA, b
						}
						start := time.Now()
						if e = ncQcoreQuantize(dst, q, x, cols, weights, ar); e != nil {
							t.Fatal(e)
						}
						t.Logf("profile type=%s tensor=%s rows=%d cols=%d weightedControl=%t pair=%d fused=%t compute=%v digest=%x", q, bt.Name, take, cols, weighted, pair, fused, time.Since(start), sha256.Sum256(dst))
					}
				}
				_, by := ncQcoreBlock(q)
				p, c, npatch := ncNumcore_encodePatches(a, b, by)
				if e = ncNumcore_applyPatches(b, p, c, by); e != nil || !bytes.Equal(a, b) {
					t.Fatal("profile patches", e)
				}
				t.Logf("profileDifference type=%s tensor=%s weightedControl=%t blocks=%d changed=%d patchBytes=%d", q, bt.Name, weighted, len(a)/by, npatch, len(p))
			}
		}
	}
}
