package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"slices"
	"testing"
	"time"
)

const mrPage2136 = 4096

type mrPair2136 struct {
	h      [4][36]byte
	coef   [2][32]byte
	tables [2][32][256]byte
	groups [2][]int
}

func inverse2136(a [][]byte) ([][]byte, bool) {
	n := len(a)
	b := make([][]byte, n)
	for i := range n {
		b[i] = make([]byte, 2*n)
		copy(b[i], a[i])
		b[i][n+i] = 1
	}
	for j := range n {
		pivot := j
		for pivot < n && b[pivot][j] == 0 {
			pivot++
		}
		if pivot == n {
			return nil, false
		}
		b[pivot], b[j] = b[j], b[pivot]
		f := protInv(b[j][j])
		for k := range b[j] {
			b[j][k] = protMul(f, b[j][k])
		}
		for i := range n {
			if i != j && b[i][j] != 0 {
				f := b[i][j]
				for k := range b[i] {
					b[i][k] ^= protMul(f, b[j][k])
				}
			}
		}
	}
	r := make([][]byte, n)
	for i := range n {
		r[i] = b[i][n:]
	}
	return r, true
}
func makePair2136(t *testing.T) mrPair2136 {
	t.Helper()
	var m mrPair2136
	g := protGF()
	slopes := [2]map[byte]bool{{}, {}}
	for j := range 2 {
		for i := range 16 {
			m.groups[j] = append(m.groups[j], 16*j+i)
		}
		m.groups[j] = append(m.groups[j], 32+j, 34+j)
		for i, col := range m.groups[j] {
			a := g.exp[i*5]
			m.h[j][col] = 1
			m.h[2][col] = protMul(g.exp[j], protInv(a))
			m.h[3][col] = a
		}
		for ai, a := range m.groups[j] {
			for bi := ai + 1; bi < len(m.groups[j]); bi++ {
				b := m.groups[j][bi]
				x, y := m.h[2][a]^m.h[2][b], m.h[3][a]^m.h[3][b]
				if x == 0 || y == 0 {
					t.Fatal("distinct pair")
				}
				s := protMul(y, protInv(x))
				if g.log[s]%5 != (5-j)%5 {
					t.Fatal("distinct group coset")
				}
				slopes[j][s] = true
				for _, c := range m.groups[j][bi+1:] {
					xx, yy := m.h[2][a]^m.h[2][c], m.h[3][a]^m.h[3][c]
					if protMul(x, yy) == protMul(xx, y) {
						t.Fatal("singular local triple")
					}
				}
			}
		}
	}
	for s := range slopes[0] {
		if slopes[1][s] {
			t.Fatal("intersecting slope cosets")
		}
	}
	a := [][]byte{{m.h[2][32] ^ m.h[2][34], m.h[2][33] ^ m.h[2][35]}, {m.h[3][32] ^ m.h[3][34], m.h[3][33] ^ m.h[3][35]}}
	z, ok := inverse2136(a)
	if !ok {
		t.Fatal("global parity solve")
	}
	for i := range 32 {
		j := i / 16
		x, y := m.h[2][i]^m.h[2][34+j], m.h[3][i]^m.h[3][34+j]
		for r := range 2 {
			m.coef[r][i] = protMul(z[r][0], x) ^ protMul(z[r][1], y)
			for b := range 256 {
				m.tables[r][i][b] = protMul(m.coef[r][i], byte(b))
			}
		}
	}
	return m
}
func encodePair2136(m *mrPair2136, d [][]byte, fused bool) [][]byte {
	p := make([][]byte, 4)
	for i := range p {
		p[i] = make([]byte, len(d[0]))
	}
	for j, b := range d {
		if fused {
			t0, t1 := &m.tables[0][j], &m.tables[1][j]
			p0, p1, local := p[0], p[1], p[2+j/16]
			for i, v := range b {
				p0[i] ^= t0[v]
				p1[i] ^= t1[v]
				local[i] ^= v
			}
		} else {
			protMulAdd(p[0], b, m.coef[0][j])
			protMulAdd(p[1], b, m.coef[1][j])
			protMulAdd(p[2+j/16], b, 1)
		}
	}
	for j := range 2 {
		protMulAdd(p[j+2], p[j], 1)
	}
	return p
}
func verifyPair2136(m *mrPair2136, code [][]byte) bool {
	for _, row := range m.h {
		b := make([]byte, len(code[0]))
		for i, c := range row {
			protMulAdd(b, code[i], c)
		}
		if !bytes.Equal(b, make([]byte, len(b))) {
			return false
		}
	}
	return true
}
func chosen2136(m *mrPair2136, cols []int) []int {
	var selected []int
	var basis [36][]byte
	for i, row := range m.h {
		v := make([]byte, len(cols))
		for j, c := range cols {
			v[j] = row[c]
		}
		for j, b := range basis[:len(cols)] {
			if b != nil && v[j] != 0 {
				f := v[j]
				for k := range v {
					v[k] ^= protMul(f, b[k])
				}
			}
		}
		for j, x := range v {
			if x != 0 {
				f := protInv(x)
				for k := range v {
					v[k] = protMul(v[k], f)
				}
				basis[j] = v
				selected = append(selected, i)
				break
			}
		}
		if len(selected) == len(cols) {
			break
		}
	}
	return selected
}
func repairPair2136(m *mrPair2136, code [][]byte, loss []int) ([][]byte, int, bool) {
	x := make([][]byte, len(code))
	copy(x, code)
	missing := map[int]bool{}
	original := map[int]bool{}
	reads := map[int]bool{}
	for _, i := range loss {
		missing[i] = true
		original[i] = true
		x[i] = make([]byte, len(code[i]))
	}
	for _, g := range m.groups {
		l := -1
		count := 0
		for _, i := range g {
			if missing[i] {
				l = i
				count++
			}
		}
		if count == 1 {
			for _, i := range g {
				if i != l {
					protMulAdd(x[l], x[i], 1)
					reads[i] = true
				}
			}
			delete(missing, l)
		}
	}
	if len(missing) > 0 {
		cols := make([]int, 0, len(missing))
		for i := range missing {
			cols = append(cols, i)
		}
		slices.Sort(cols)
		rows := chosen2136(m, cols)
		if len(rows) != len(cols) {
			return nil, 0, false
		}
		a := make([][]byte, len(rows))
		rhs := make([][]byte, len(rows))
		for j, r := range rows {
			a[j] = make([]byte, len(cols))
			rhs[j] = make([]byte, len(code[0]))
			for k, c := range cols {
				a[j][k] = m.h[r][c]
			}
			for c, coef := range m.h[r] {
				if coef != 0 && !missing[c] {
					protMulAdd(rhs[j], x[c], coef)
					if !original[c] {
						reads[c] = true
					}
				}
			}
		}
		z, ok := inverse2136(a)
		if !ok {
			return nil, 0, false
		}
		for j, c := range cols {
			for k, coef := range z[j] {
				protMulAdd(x[c], rhs[k], coef)
			}
		}
	}
	return x, len(reads), true
}
func mapping2136(pair int) []int {
	m := make([]int, 36)
	for i := range 32 {
		m[i] = i%16*16 + pair*2 + i/16
	}
	for i := range 4 {
		m[32+i] = 256 + i/2*16 + pair*2 + i%2
	}
	return m
}
func nativeStripe2136(d [][]byte) [][]byte {
	p := make([][]byte, 32)
	for i := range p {
		p[i] = make([]byte, mrPage2136)
	}
	for row := range 16 {
		for j := range 16 {
			src := d[j*16+row]
			protMulAdd(p[row], src, 1)
			protDouble(p[16+row])
			protMulAdd(p[16+row], src, 1)
		}
	}
	return p
}
func pairedImage2136(m *mrPair2136, d [][]byte, fused bool) [][]byte {
	p := make([][]byte, 32)
	for j := range 8 {
		idx := mapping2136(j)
		part := make([][]byte, 32)
		for k, c := range idx[:32] {
			part[k] = d[c]
		}
		q := encodePair2136(m, part, fused)
		for k, c := range idx[32:] {
			p[c-256] = q[k]
		}
	}
	return p
}
func eqRows2136(a, b [][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}
func flattenHash2136(a [][]byte) string {
	h := sha256.New()
	for _, b := range a {
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func TestBacklogMRNativeGF256Pair2136(t *testing.T) {
	m := makePair2136(t)
	// Independently establish the topology for all <=4 erasures via actual GF256 rank.
	var counts [5]int
	var visit func([]int, int, int)
	visit = func(l []int, next, want int) {
		if len(l) == want {
			n := [2]int{}
			for _, c := range l {
				for j, g := range m.groups {
					if slices.Contains(g, c) {
						n[j]++
					}
				}
			}
			feasible := max(0, n[0]-1)+max(0, n[1]-1) <= 2
			got := len(chosen2136(&m, l)) == len(l)
			if feasible != got {
				t.Fatalf("rank topology %v", l)
			}
			if got {
				counts[want]++
			}
			return
		}
		for c := next; c <= 36-(want-len(l)); c++ {
			visit(append(l, c), c+1, want)
		}
	}
	for k := 1; k <= 4; k++ {
		visit(nil, 0, k)
	}
	if counts != [5]int{0, 36, 630, 7140, 52785} {
		t.Fatal("exact exhaustive native-field rank", counts)
	}
	t.Logf("actual GF256 subgroup51/5 cosets local triple and pair-slope proof, exhaustive rank %v", counts)
	for _, source := range []struct{ path, sha string }{{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890"}, {"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"}} {
		b, e := os.ReadFile(source.path)
		if e != nil {
			t.Fatal(e)
		}
		sh := sha256.Sum256(b)
		if hex.EncodeToString(sh[:]) != source.sha {
			t.Fatal("source exact")
		}
		d := make([][]byte, 256)
		for i := range d {
			d[i] = b[i*mrPage2136 : (i+1)*mrPage2136]
		}
		stock := nativeStripe2136(d)
		for r := range 16 {
			for a := range 2 {
				p := make([]byte, mrPage2136)
				for i := range 16 {
					protMulAdd(p, d[i*16+r], protCoef(16, 16+a, i))
				}
				if !bytes.Equal(p, stock[a*16+r]) {
					t.Fatal("actual native coefficient/recurrence")
				}
			}
		}
		paired := pairedImage2136(&m, d, false)
		if !eqRows2136(paired, pairedImage2136(&m, d, true)) {
			t.Fatal("fused parity differs")
		}
		for j := range 8 {
			idx := mapping2136(j)
			code := make([][]byte, 36)
			for k, c := range idx {
				if c < 256 {
					code[k] = d[c]
				} else {
					code[k] = paired[c-256]
				}
			}
			if !verifyPair2136(&m, code) {
				t.Fatal("all codeword checks")
			}
			tests := [][]int{{0}, {32}, {34}, {0, 1}, {0, 1, 2}, {0, 1, 2, 16}, {0, 1, 16, 17}, {0, 1, 2, 3}, {32, 33, 34, 35}}
			r := rand.New(rand.NewSource(int64(j) + 2136))
			for k := range 12 {
				perm := r.Perm(36)
				tests = append(tests, perm[:1+k%5])
			}
			for _, loss := range tests {
				x, reads, ok := repairPair2136(&m, code, loss)
				n := [2]int{}
				for _, c := range loss {
					for j, g := range m.groups {
						if slices.Contains(g, c) {
							n[j]++
						}
					}
				}
				want := max(0, n[0]-1)+max(0, n[1]-1) <= 2
				if ok != want || ok && !eqRows2136(x, code) {
					t.Fatal("actual reconstruction", loss)
				}
				if j == 0 {
					t.Logf("actual %s pair loss=%v exact=%t reads=%d", source.path, loss, ok, reads)
				}
			}
		}
		for pair := 0; pair < 5; pair++ {
			for step := 0; step < 3; step++ {
				arm := (pair + step) % 3
				start := time.Now()
				var p [][]byte
				switch arm {
				case 0:
					p = nativeStripe2136(d)
				case 1:
					p = pairedImage2136(&m, d, false)
				case 2:
					p = pairedImage2136(&m, d, true)
				}
				elapsed := time.Since(start)
				want := paired
				if arm == 0 {
					want = stock
				}
				if !eqRows2136(p, want) {
					t.Fatal("paired replay")
				}
				t.Logf("actual %s pair=%d arm=%d encode-ns=%d parity=%s", source.path, pair, arm, elapsed.Nanoseconds(), flattenHash2136(p))
			}
		}
	}
}
