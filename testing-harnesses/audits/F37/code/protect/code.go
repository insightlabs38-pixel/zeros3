package protect

import (
	"fmt"
	"sync"
)

// Code is a systematic linear erasure code over GF(2^8): K data shards and
// M parity shards, all of one length. Row r of Gen (K+M rows of K bytes) is
// the combination of data shards that shard r holds; rows 0..K-1 are the
// identity. Replication of a unit to R copies is the code K=1, M=R-1.
//
// Groups, when set, lists local repair groups (LRC): each group is the shard
// indices whose XOR is zero (members plus their local parity). A lost shard
// whose group is otherwise intact is repaired from the group alone.
type Code struct {
	Name   string
	K, M   int
	Gen    matrix
	Groups [][]int

	mu    sync.Mutex
	cache map[uint64]*erasurePlan
}

func (c *Code) N() int { return c.K + c.M }

func identityGen(k, m int) matrix {
	g := newMatrix(k+m, k)
	for i := 0; i < k; i++ {
		g[i][i] = 1
	}
	return g
}

// Replication returns R copies of one shard.
func Replication(r int) *Code {
	g := identityGen(1, r-1)
	for i := 1; i < r; i++ {
		g[i][0] = 1
	}
	return &Code{Name: fmt.Sprintf("REP%d", r), K: 1, M: r - 1, Gen: g}
}

// XOR returns K data shards and one parity shard (RAID-5 style).
func XOR(k int) *Code {
	g := identityGen(k, 1)
	for j := 0; j < k; j++ {
		g[k][j] = 1
	}
	grp := make([]int, k+1)
	for i := range grp {
		grp[i] = i
	}
	return &Code{Name: fmt.Sprintf("XOR(%d)", k), K: k, M: 1, Gen: g, Groups: [][]int{grp}}
}

// cauchyRows returns m rows of a Cauchy matrix 1/(x_i + y_j) with
// x_i = k+i and y_j = j: every square submatrix of [I; C] is invertible, so
// the code is MDS (any K of the K+M shards recover the data).
func cauchyRows(k, m int) matrix {
	c := newMatrix(m, k)
	for i := 0; i < m; i++ {
		for j := 0; j < k; j++ {
			c[i][j] = gfInv(byte(k+i) ^ byte(j))
		}
	}
	return c
}

// RS returns a systematic Cauchy Reed-Solomon code (MDS).
func RS(k, m int) *Code {
	if k+m > 256 {
		panic("rs: too many shards")
	}
	g := identityGen(k, m)
	for i, row := range cauchyRows(k, m) {
		copy(g[k+i], row)
	}
	return &Code{Name: fmt.Sprintf("RS(%d,%d)", k, m), K: k, M: m, Gen: g}
}

// LRC returns an Azure-style locally repairable code: K data shards split
// into L equal local groups, each with one XOR local parity, plus G global
// Cauchy parities. Shard order: data, local parities, global parities.
func LRC(k, l, gl int) *Code {
	if k%l != 0 {
		panic("lrc: k must divide into l groups")
	}
	g := identityGen(k, l+gl)
	per := k / l
	var groups [][]int
	for li := 0; li < l; li++ {
		grp := []int{}
		for j := li * per; j < (li+1)*per; j++ {
			g[k+li][j] = 1
			grp = append(grp, j)
		}
		groups = append(groups, append(grp, k+li))
	}
	// global rows: Cauchy rows over distinct points from the local XOR rows
	for i, row := range cauchyRows(k, gl) {
		copy(g[k+l+i], row)
	}
	return &Code{Name: fmt.Sprintf("LRC(%d,%d,%d)", k, l, gl), K: k, M: l + gl, Gen: g, Groups: groups}
}

// erasurePlan says, for one set of erased shards, how each erased shard is
// rebuilt: the surviving shards read and their coefficients. A shard with
// nil Src cannot be rebuilt.
type erasurePlan struct {
	Src   [][]int
	Coef  [][]byte
	Reads []int // shards read for each erased shard
}

// solve finds coefficients over the rows avail whose combination equals the
// unit vector of data shard (or the generator row of parity shard) target.
func (c *Code) solve(avail []int, target []byte) ([]byte, bool) {
	k := c.K
	n := len(avail)
	// system: sum_r coef_r * Gen[avail[r]] = target  (k equations, n unknowns)
	a := newMatrix(k, n+1)
	for r, sh := range avail {
		for j := 0; j < k; j++ {
			a[j][r] = c.Gen[sh][j]
		}
	}
	for j := 0; j < k; j++ {
		a[j][n] = target[j]
	}
	piv := make([]int, 0, n)
	row := 0
	for col := 0; col < n && row < k; col++ {
		p := -1
		for r := row; r < k; r++ {
			if a[r][col] != 0 {
				p = r
				break
			}
		}
		if p < 0 {
			continue
		}
		a[row], a[p] = a[p], a[row]
		inv := gfInv(a[row][col])
		for j := range a[row] {
			a[row][j] = gfMul(a[row][j], inv)
		}
		for r := 0; r < k; r++ {
			if r != row && a[r][col] != 0 {
				f := a[r][col]
				for j := range a[r] {
					a[r][j] ^= gfMul(f, a[row][j])
				}
			}
		}
		piv = append(piv, col)
		row++
	}
	for r := row; r < k; r++ {
		if a[r][n] != 0 {
			return nil, false
		}
	}
	coef := make([]byte, n)
	for r, col := range piv {
		coef[col] = a[r][n]
	}
	return coef, true
}

// Plan returns how the erased shards (bit i set: shard i lost) are rebuilt.
func (c *Code) Plan(erased uint64) *erasurePlan {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.cache[erased]; ok {
		return p
	}
	n := c.N()
	p := &erasurePlan{Src: make([][]int, n), Coef: make([][]byte, n), Reads: make([]int, n)}
	var avail []int
	for i := 0; i < n; i++ {
		if erased&(1<<i) == 0 {
			avail = append(avail, i)
		}
	}
	for i := 0; i < n; i++ {
		if erased&(1<<i) == 0 {
			continue
		}
		target := c.Gen[i]
		// local group first: fewer reads
		done := false
		for _, g := range c.Groups {
			in := false
			for _, s := range g {
				if s == i {
					in = true
				}
			}
			if !in {
				continue
			}
			var src []int
			ok := true
			for _, s := range g {
				if s == i {
					continue
				}
				if erased&(1<<s) != 0 {
					ok = false
					break
				}
				src = append(src, s)
			}
			if ok {
				coef := make([]byte, len(src))
				for j := range coef {
					coef[j] = 1
				}
				p.Src[i], p.Coef[i], p.Reads[i] = src, coef, len(src)
				done = true
				break
			}
		}
		if done {
			continue
		}
		coef, ok := c.solve(avail, target)
		if !ok {
			continue
		}
		var src []int
		var cf []byte
		for r, v := range coef {
			if v != 0 {
				src = append(src, avail[r])
				cf = append(cf, v)
			}
		}
		// an MDS decode reads K shards even when fewer have nonzero weight
		p.Src[i], p.Coef[i], p.Reads[i] = src, cf, max(len(src), min(c.K, len(avail)))
	}
	if c.cache == nil {
		c.cache = map[uint64]*erasurePlan{}
	}
	c.cache[erased] = p
	return p
}

// Encode fills the M parity shards from the K data shards (equal lengths).
func (c *Code) Encode(data, parity [][]byte) {
	for i := 0; i < c.M; i++ {
		clear(parity[i])
		for j := 0; j < c.K; j++ {
			mulAdd(parity[i], data[j], c.Gen[c.K+i][j])
		}
	}
}

// Reconstruct rebuilds every shard whose present flag is false and that the
// surviving shards determine. It returns the indices it could not rebuild.
func (c *Code) Reconstruct(shards [][]byte, present []bool) []int {
	var erased uint64
	for i, ok := range present {
		if !ok {
			erased |= 1 << i
		}
	}
	p := c.Plan(erased)
	var failed []int
	for i, ok := range present {
		if ok {
			continue
		}
		if p.Src[i] == nil {
			failed = append(failed, i)
			continue
		}
		clear(shards[i])
		for j, s := range p.Src[i] {
			mulAdd(shards[i], shards[s], p.Coef[i][j])
		}
	}
	return failed
}

// Tolerance returns the largest t such that every erasure of t shards is
// fully recoverable (data shards only matter), by enumeration (N <= 20).
func (c *Code) Tolerance() int {
	n := c.N()
	for t := 1; t <= n; t++ {
		bad := false
		forSubsets(n, t, func(mask uint64) bool {
			p := c.Plan(mask)
			for i := 0; i < c.K; i++ {
				if mask&(1<<i) != 0 && p.Src[i] == nil {
					bad = true
					return false
				}
			}
			return true
		})
		if bad {
			return t - 1
		}
	}
	return n
}

func forSubsets(n, t int, f func(uint64) bool) {
	var rec func(start, left int, mask uint64) bool
	rec = func(start, left int, mask uint64) bool {
		if left == 0 {
			return f(mask)
		}
		for i := start; i <= n-left; i++ {
			if !rec(i+1, left-1, mask|1<<i) {
				return false
			}
		}
		return true
	}
	rec(0, t, 0)
}
