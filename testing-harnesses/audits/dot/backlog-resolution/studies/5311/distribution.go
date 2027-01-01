package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
)

type DistributionOptions struct {
	Seed             uint64
	Directions, Bins int
	MaxBytes         int64
}
type DistributionScan func(func([]float64) error) error
type DistributionDirection struct {
	Lo, Hi, Residual float64
	Counts           []int64
}
type DistributionSummary struct {
	Seed                   uint64
	Dim, Directions, Bins  int
	Rows                   int64
	SignSHA, ProjectionSHA string
	Axes                   []DistributionDirection
}
type DistributionComparison struct{ Estimate, Uncertainty, Lower, Upper float64 }

func distributionErr(s string) error    { return errors.New("vector distribution: " + s) }
func distributionFinite(x float64) bool { return !math.IsInf(x, 0) && !math.IsNaN(x) }
func distributionMix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
func distributionSigns(dim, dirs int, seed uint64) []int8 {
	s := make([]int8, dim*dirs)
	for i := range s {
		if distributionMix(seed+uint64(i))>>63 != 0 {
			s[i] = 1
		} else {
			s[i] = -1
		}
	}
	return s
}
func distributionSignHash(s []int8) string {
	h := sha256.New()
	var b [4096]byte
	for off := 0; off < len(s); {
		k := min(len(b), len(s)-off)
		for i := 0; i < k; i++ {
			b[i] = byte(s[off+i])
		}
		h.Write(b[:k])
		off += k
	}
	return hex.EncodeToString(h.Sum(nil))
}
func distributionMid(a DistributionDirection, bins, i int) float64 {
	if a.Lo == a.Hi {
		return a.Lo
	}
	w := (a.Hi - a.Lo) / float64(bins)
	return a.Lo + (float64(i)+.5)*w
}
func BuildVectorDistribution(ctx context.Context, dim int, scan DistributionScan, o DistributionOptions) (DistributionSummary, error) {
	var empty DistributionSummary
	if ctx == nil || scan == nil || dim <= 0 {
		return empty, distributionErr("arguments")
	}
	if o.Directions == 0 {
		o.Directions = 32
	}
	if o.Bins == 0 {
		o.Bins = 128
	}
	if o.MaxBytes == 0 {
		o.MaxBytes = 64 << 20
	}
	if o.Directions <= 0 || o.Bins <= 0 || o.MaxBytes <= 0 || dim > math.MaxInt/o.Directions || o.Bins > math.MaxInt/o.Directions {
		return empty, distributionErr("geometry")
	}
	signBytes := int64(dim) * int64(o.Directions)
	countEntries := int64(o.Bins) * int64(o.Directions)
	if countEntries > math.MaxInt64/8 || int64(o.Directions) > math.MaxInt64/128 {
		return empty, distributionErr("memory budget")
	}
	cBytes := countEntries * 8
	overhead := int64(o.Directions) * 128
	if int64(dim) > math.MaxInt64/8 || overhead > math.MaxInt64-int64(dim)*8 {
		return empty, distributionErr("memory budget")
	}
	overhead += int64(dim) * 8
	if signBytes > o.MaxBytes || cBytes > o.MaxBytes-signBytes || overhead > o.MaxBytes-signBytes-cBytes {
		return empty, distributionErr("memory budget")
	}
	signs := distributionSigns(dim, o.Directions, o.Seed)
	scale := 1 / math.Sqrt(float64(dim))
	m := DistributionSummary{Seed: o.Seed, Dim: dim, Directions: o.Directions, Bins: o.Bins, SignSHA: distributionSignHash(signs), Axes: make([]DistributionDirection, o.Directions)}
	for i := range m.Axes {
		m.Axes[i] = DistributionDirection{Lo: math.Inf(1), Hi: math.Inf(-1), Counts: make([]int64, o.Bins)}
	}
	for pass := 0; pass < 2; pass++ {
		h := sha256.New()
		var rows int64
		var wire [8]byte
		e := scan(func(row []float64) error {
			if e := ctx.Err(); e != nil {
				return e
			}
			if len(row) != dim || rows == math.MaxInt64 {
				return distributionErr("row shape or count")
			}
			for _, v := range row {
				if !distributionFinite(v) {
					return distributionErr("nonfinite input")
				}
			}
			rows++
			for j := 0; j < o.Directions; j++ {
				z := float64(0)
				for i, v := range row {
					if signs[j*dim+i] > 0 {
						z += v
					} else {
						z -= v
					}
				}
				z *= scale
				if !distributionFinite(z) {
					return distributionErr("nonfinite projection")
				}
				binary.LittleEndian.PutUint64(wire[:], math.Float64bits(z))
				h.Write(wire[:])
				a := &m.Axes[j]
				if pass == 0 {
					a.Lo = min(a.Lo, z)
					a.Hi = max(a.Hi, z)
					continue
				}
				if z < a.Lo || z > a.Hi {
					return distributionErr("source changed")
				}
				i := 0
				if a.Hi != a.Lo {
					w := (a.Hi - a.Lo) / float64(o.Bins)
					if !distributionFinite(w) || w <= 0 {
						return distributionErr("nonfinite bin geometry")
					}
					q := (z - a.Lo) / w
					if !distributionFinite(q) {
						return distributionErr("bin coordinate")
					}
					i = int(min(float64(o.Bins-1), max(0, math.Floor(q))))
				}
				if a.Counts[i] == math.MaxInt64 {
					return distributionErr("count overflow")
				}
				a.Counts[i]++
				// Outward rounding of actual floating projection residual mass.
				d := math.Abs(z - distributionMid(*a, o.Bins, i))
				if !distributionFinite(d) {
					return distributionErr("residual overflow")
				}
				if d != 0 {
					a.Residual = math.Nextafter(a.Residual+math.Nextafter(d, math.Inf(1)), math.Inf(1))
				}
				if !distributionFinite(a.Residual) {
					return distributionErr("residual overflow")
				}
			}
			return nil
		})
		if e != nil {
			return empty, e
		}
		if e = ctx.Err(); e != nil {
			return empty, e
		}
		digest := hex.EncodeToString(h.Sum(nil))
		if rows == 0 {
			return empty, distributionErr("empty collection")
		}
		if pass == 0 {
			m.Rows = rows
			m.ProjectionSHA = digest
		} else if m.Rows != rows || m.ProjectionSHA != digest {
			return empty, distributionErr("source changed")
		}
	}
	for i := range m.Axes {
		if m.Axes[i].Residual > 0 {
			q := new(big.Rat).Quo(new(big.Rat).SetFloat64(m.Axes[i].Residual), new(big.Rat).SetInt64(m.Rows))
			v, _ := q.Float64()
			m.Axes[i].Residual = math.Nextafter(v, math.Inf(1))
		}
	}
	return m, nil
}
func distributionValidate(m DistributionSummary) error {
	if m.Dim <= 0 || m.Directions <= 0 || m.Bins <= 0 || m.Rows <= 0 || len(m.Axes) != m.Directions || len(m.SignSHA) != 64 || len(m.ProjectionSHA) != 64 {
		return distributionErr("summary geometry")
	}
	for _, a := range m.Axes {
		if len(a.Counts) != m.Bins || !distributionFinite(a.Lo) || !distributionFinite(a.Hi) || a.Lo > a.Hi || !distributionFinite(a.Residual) || a.Residual < 0 {
			return distributionErr("summary axis")
		}
		if a.Hi != a.Lo {
			w := (a.Hi - a.Lo) / float64(m.Bins)
			if !distributionFinite(w) || w <= 0 {
				return distributionErr("summary bins")
			}
		}
		var n int64
		for i, v := range a.Counts {
			if !distributionFinite(distributionMid(a, m.Bins, i)) {
				return distributionErr("summary centre")
			}
			if v < 0 || v > m.Rows-n {
				return distributionErr("summary counts")
			}
			n += v
		}
		if n != m.Rows {
			return distributionErr("summary rows")
		}
	}
	return nil
}
func distributionW1(a, b DistributionDirection, na, nb int64) *big.Rat {
	// Exact probability mass arithmetic and exact rational representations of
	// the stored float64 bin centres. No overflow for differing row counts.
	var out, x, y *big.Rat = new(big.Rat), new(big.Rat), new(big.Rat)
	i, j := 0, 0
	for i < len(a.Counts) && j < len(b.Counts) {
		if x.Sign() == 0 {
			if a.Counts[i] == 0 {
				i++
				continue
			}
			x.SetFrac64(a.Counts[i], na)
		}
		if y.Sign() == 0 {
			if b.Counts[j] == 0 {
				j++
				continue
			}
			y.SetFrac64(b.Counts[j], nb)
		}
		mass := new(big.Rat).Set(x)
		if y.Cmp(x) < 0 {
			mass.Set(y)
		}
		va := new(big.Rat).SetFloat64(distributionMid(a, len(a.Counts), i))
		vb := new(big.Rat).SetFloat64(distributionMid(b, len(b.Counts), j))
		d := new(big.Rat).Sub(va, vb)
		d.Abs(d)
		out.Add(out, d.Mul(d, mass))
		x.Sub(x, mass)
		y.Sub(y, mass)
		if x.Sign() == 0 {
			i++
		}
		if y.Sign() == 0 {
			j++
		}
	}
	return out
}
func CompareVectorDistribution(a, b DistributionSummary) (DistributionComparison, error) {
	var zero DistributionComparison
	if e := distributionValidate(a); e != nil {
		return zero, e
	}
	if e := distributionValidate(b); e != nil {
		return zero, e
	}
	if a.Dim != b.Dim || a.Directions != b.Directions || a.Seed != b.Seed || a.SignSHA != b.SignSHA {
		return zero, distributionErr("different projections")
	}
	sum, err := new(big.Rat), new(big.Rat)
	for j := range a.Axes {
		sum.Add(sum, distributionW1(a.Axes[j], b.Axes[j], a.Rows, b.Rows))
		err.Add(err, new(big.Rat).SetFloat64(a.Axes[j].Residual))
		err.Add(err, new(big.Rat).SetFloat64(b.Axes[j].Residual))
	}
	den := new(big.Rat).SetInt64(int64(a.Directions))
	sum.Quo(sum, den)
	err.Quo(err, den)
	est, _ := sum.Float64()
	unc, _ := err.Float64()
	loRat := new(big.Rat).Sub(sum, err)
	hiRat := new(big.Rat).Add(sum, err)
	lower, _ := loRat.Float64()
	upper, _ := hiRat.Float64()
	if !distributionFinite(est) || !distributionFinite(unc) || !distributionFinite(upper) {
		return zero, distributionErr("comparison overflow")
	}
	return DistributionComparison{est, math.Nextafter(unc, math.Inf(1)), max(0, math.Nextafter(lower, math.Inf(-1))), math.Nextafter(upper, math.Inf(1))}, nil
}
