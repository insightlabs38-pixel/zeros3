package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func pairedRow2160(g protGeom, row int64) bool {
	// The final odd/short parity row stays independent native stock.
	start := (row / 2) * 2 * g.slice
	return start+2*g.slice <= g.colBytes(0)
}
func encodePaired2160(f io.ReaderAt, g protGeom, proof interface {
	io.Writer
	ok() bool
}, limit int64, st *protEncodeStats, data func(j int, off int64, b []byte) error, parity func(i int, off int64, b []byte) error, m *mrPair2138) ([][][32]byte, error) {
	if g.k != 16 || g.m != 2 {
		return nil, fmt.Errorf("paired reference geometry")
	}
	sums := make([][][32]byte, g.k+g.m)
	longest := g.colBytes(0)
	window := min(longest, max(2*g.slice, protWindow/int64(g.m)/(2*g.slice)*(2*g.slice)))
	acc := [][]byte{make([]byte, window), make([]byte, window)}
	run := max(g.slice, 256<<10/g.slice*g.slice)
	buf := make([]byte, min(run, longest))
	for lo := int64(0); lo < longest; lo += window {
		hi := min(lo+window, longest)
		for i := range acc {
			acc[i] = acc[i][:hi-lo]
			clear(acc[i])
		}
		for j := range g.k {
			from, to := lo, min(hi, g.colBytes(j))
			if lo == 0 {
				to = g.colBytes(j)
			}
			for off := from; off < to; off += run {
				b := buf[:min(run, to-off)]
				pos := int64(j)*g.colLen() + off
				if _, e := f.ReadAt(b, pos); e != nil {
					return nil, e
				}
				st.ReadBytes += int64(len(b))
				for s := int64(0); s < int64(len(b)); s += g.slice {
					seg := b[s:min(s+g.slice, int64(len(b)))]
					d := sha256.Sum256(seg)
					if lo == 0 {
						sums[j] = append(sums[j], d)
					} else if sums[j][(off+s)/g.slice] != d {
						return nil, errProtDamaged
					}
					at := off + s
					if at >= hi {
						continue
					}
					row := at / g.slice
					if pairedRow2160(g, row) {
						first := (row/2)*2*g.slice - lo
						second := first + g.slice
						local := at - lo
						p0, p1, pL := acc[0][first:], acc[0][second:], acc[1][local:]
						idx := j + 16*int(row%2)
						t0, t1 := &m.tables[0][idx], &m.tables[1][idx]
						for i, v := range seg {
							p0[i] ^= t0[v]
							p1[i] ^= t1[v]
							pL[i] ^= v
						}
					} else {
						for i := range acc {
							protMulAdd(acc[i][at-lo:], seg, protCoef(g.k, g.k+i, j))
						}
					}
				}
				if lo == 0 {
					proof.Write(b[:max(0, min(int64(len(b)), limit-pos))])
					if e := data(j, off, b); e != nil {
						return nil, e
					}
				}
			}
		}
		if lo == 0 && !proof.ok() {
			return nil, errProtDamaged
		}
		for at := lo; at < hi; at += g.slice {
			if pairedRow2160(g, at/g.slice) {
				off := at - lo
				protMulAdd(acc[1][off:off+g.slice], acc[0][off:off+g.slice], 1)
			}
		}
		for i := range acc {
			for s := int64(0); s < hi-lo; s += g.slice {
				sums[g.k+i] = append(sums[g.k+i], sha256.Sum256(acc[i][s:min(s+g.slice, hi-lo)]))
			}
			if e := parity(i, lo, acc[i]); e != nil {
				return nil, e
			}
		}
	}
	return sums, nil
}
func TestBacklogPairedStreamingArchive2160(t *testing.T) {
	m := makePair2138(t)
	old := protWindow
	defer func() { protWindow = old }()
	for _, x := range []struct{ file, sha string }{{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890"}, {"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"}} {
		raw, e := os.ReadFile(x.file)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != x.sha {
			t.Fatal("pinned actual source")
		}
		for _, size := range []int{8192 + 123, 65*1024 + 7, 1 << 20, (1 << 20) + 123, (1 << 20) + 4096 + 123} {
			b := raw[:size]
			g := recoveryGeom(int64(size), 16, 2)
			for _, mode := range []int64{old, 4 * g.slice} {
				protWindow = mode
				var stocks, paired [2][]byte
				for i := range 2 {
					stocks[i] = make([]byte, g.colBytes(0))
					paired[i] = make([]byte, g.colBytes(0))
				}
				var stA, stB protEncodeStats
				proofA, proofB := recoveryProof{sha256.New()}, recoveryProof{sha256.New()}
				data := func(j int, off int64, x []byte) error {
					at := int64(j)*g.colLen() + off
					if !bytes.Equal(x, b[at:at+int64(len(x))]) {
						return fmt.Errorf("exact column input")
					}
					return nil
				}
				start := time.Now()
				sa, e := protEncodeBody(bytes.NewReader(b), g, proofA, int64(size), &stA, data, func(i int, off int64, x []byte) error { copy(stocks[i][off:], x); return nil })
				if e != nil {
					t.Fatal(e)
				}
				stockWall := time.Since(start)
				start = time.Now()
				sb, e := encodePaired2160(bytes.NewReader(b), g, proofB, int64(size), &stB, data, func(i int, off int64, x []byte) error { copy(paired[i][off:], x); return nil }, &m)
				if e != nil {
					t.Fatal(e)
				}
				pairedWall := time.Since(start)
				wantHash := sha256.Sum256(b)
				if !bytes.Equal(proofA.Sum(nil), wantHash[:]) || !bytes.Equal(proofB.Sum(nil), wantHash[:]) {
					t.Fatal("exact proving order")
				}
				for j := range g.k {
					if len(sa[j]) != len(sb[j]) {
						t.Fatal("data digest length")
					}
					for i := range sa[j] {
						if sa[j][i] != sb[j][i] {
							t.Fatal("exact data digest")
						}
					}
				}
				for i := range 2 {
					for row, sig := range sb[g.k+i] {
						lo, hi := g.span(g.k+i, row)
						if sha256.Sum256(paired[i][lo:hi]) != sig {
							t.Fatal("paired parity slice proof")
						}
					}
				}
				countPaired := 0
				for row := 0; row < g.slices(0); {
					if pairedRow2160(g, int64(row)) {
						parts := make([][]byte, 32)
						for side := range 2 {
							for j := range 16 {
								lo, hi := g.span(j, row+side)
								parts[side*16+j] = make([]byte, g.slice)
								offset := int64(j) * g.colLen()
								if lo < hi {
									copy(parts[side*16+j], b[offset+lo:offset+hi])
								}
							}
						}
						want := encodePair2138(&m, parts, false)
						for j := range 4 {
							c := j / 2
							rr := row + j%2
							lo, hi := g.span(g.k+c, rr)
							if !bytes.Equal(want[j], paired[c][lo:hi]) {
								t.Fatal("paired streaming vs direct", size, mode, row, j)
							}
						}
						countPaired++
						row += 2
					} else {
						lo, hi := g.span(g.k, row)
						for j := range 2 {
							if !bytes.Equal(stocks[j][lo:hi], paired[j][lo:hi]) {
								t.Fatal("odd/short stock fallback", size, row)
							}
						}
						row++
					}
				}
				if stA.ReadBytes != stB.ReadBytes && mode == old {
					t.Fatal("ordinary complete native read count")
				}
				t.Logf("actual %s size=%d slice=%d window=%d paired-rows=%d stock-read=%d paired-read=%d stock-wall=%v paired-wall=%v parity=%d", x.file, size, g.slice, mode, countPaired*2, stA.ReadBytes, stB.ReadBytes, stockWall, pairedWall, len(paired[0])*2)
			}
		}
	}
}
