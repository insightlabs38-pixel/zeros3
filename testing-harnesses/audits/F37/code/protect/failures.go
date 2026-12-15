package protect

import (
	"math"
	"math/rand/v2"
	"sort"
)

// Failure classes. Every generator returns a Loss over the model's units;
// parity damage is added by AddParityLoss with the layout in hand.

func emptyLoss() *Loss {
	return &Loss{Domains: map[int]bool{}, Units: map[int][]Interval{}, Parity: map[[2]int][]Interval{}}
}

// PackLoss loses the listed packs whole.
func PackLoss(m *Model, packs ...int) *Loss {
	l := emptyLoss()
	for _, u := range packs {
		l.Units[u] = []Interval{{0, m.Units[u].Size}}
	}
	return l
}

// RandomPacks loses n distinct packs chosen uniformly.
func RandomPacks(m *Model, n int, r *rand.Rand) *Loss {
	p := r.Perm(len(m.Units))
	return PackLoss(m, p[:min(n, len(p))]...)
}

// pickByte returns a unit and offset chosen proportional to bytes.
func pickByte(m *Model, r *rand.Rand) (int, int64) {
	x := r.Int64N(m.TotalBytes())
	for i, u := range m.Units {
		if x < u.Size {
			return i, x
		}
		x -= u.Size
	}
	return len(m.Units) - 1, 0
}

// Sectors corrupts n random extents of ext bytes, placed proportional to bytes.
func Sectors(m *Model, n int, ext int64, r *rand.Rand) *Loss {
	l := emptyLoss()
	for i := 0; i < n; i++ {
		u, off := pickByte(m, r)
		off -= off % ext
		l.Units[u] = append(l.Units[u], Interval{off, min(off+ext, m.Units[u].Size)})
	}
	return l
}

// MetaLoss destroys the index/footer tail of pack u (the pack cannot be
// opened; every record is lost unless the tail is rebuilt).
func MetaLoss(m *Model, u int) *Loss {
	l := emptyLoss()
	p := m.Inv.Packs[u]
	end := int64(PackHeader)
	for _, r := range p.Recs {
		end = max(end, r[1]+r[2])
	}
	l.Units[u] = []Interval{{end, p.Size}}
	return l
}

// Cohort loses every pack written in the same second as a random pack: a
// correlated loss of one write batch (e.g. a lost directory update).
func Cohort(m *Model, r *rand.Rand) *Loss {
	seed := r.IntN(len(m.Units))
	t := m.Inv.Packs[seed].MTime
	var ps []int
	for i, p := range m.Inv.Packs {
		if p.MTime == t {
			ps = append(ps, i)
		}
	}
	return PackLoss(m, ps...)
}

// DomainLoss loses a whole fault domain.
func DomainLoss(d int) *Loss {
	l := emptyLoss()
	l.Domains[d] = true
	return l
}

// AddParityLoss also loses n random parity shards of the layout.
func AddParityLoss(l *Loss, lay *Layout, n int, r *rand.Rand) {
	if len(lay.Stripes) == 0 {
		return
	}
	for i := 0; i < n; i++ {
		si := r.IntN(len(lay.Stripes))
		st := lay.Stripes[si]
		j := st.Code.K + r.IntN(st.Code.M)
		l.Parity[[2]int{si, j}] = []Interval{{0, st.Len}}
	}
}

// Union merges losses.
func Union(ls ...*Loss) *Loss {
	out := emptyLoss()
	for _, l := range ls {
		for d := range l.Domains {
			out.Domains[d] = true
		}
		for u, iv := range l.Units {
			out.Units[u] = append(out.Units[u], iv...)
		}
		for k, iv := range l.Parity {
			out.Parity[k] = append(out.Parity[k], iv...)
		}
	}
	return out
}

// RiskParams are the modelled annual failure rates (assumptions, not
// measurements; every reported risk number names the set it used).
type RiskParams struct {
	Name          string
	PackLossYear  float64 // per pack-year probability of losing a whole pack file
	SectorsPerGBY float64 // corrupted 4 KiB extents per GB-year
	LocalDomYear  float64 // per-year probability the local disk/filesystem is lost
	BucketDomYear float64 // per-year probability the bucket/account copy is lost
	SecondDomYear float64 // per-year probability the redundancy domain is lost
	WindowDays    float64 // detection + repair window: damage older than this has been repaired
	CohortYear    float64 // per-year rate of correlated write-batch loss events
}

var RiskSets = []RiskParams{
	{Name: "low", PackLossYear: 1e-5, SectorsPerGBY: 0.01, LocalDomYear: 0.01, BucketDomYear: 0.0005, SecondDomYear: 0.01, WindowDays: 7, CohortYear: 0.01},
	{Name: "mid", PackLossYear: 1e-4, SectorsPerGBY: 0.1, LocalDomYear: 0.02, BucketDomYear: 0.001, SecondDomYear: 0.02, WindowDays: 7, CohortYear: 0.05},
	{Name: "high", PackLossYear: 1e-3, SectorsPerGBY: 1, LocalDomYear: 0.05, BucketDomYear: 0.005, SecondDomYear: 0.05, WindowDays: 30, CohortYear: 0.2},
}

// YearSample draws one repair window's worth of failures for a model and
// layout under p. A year is 365/WindowDays independent windows; within a
// window all damage is outstanding together, after it everything that could
// be repaired has been (lost parity included). The caller evaluates each
// window and accumulates.
func WindowSample(m *Model, lay *Layout, p RiskParams, r *rand.Rand) *Loss {
	w := p.WindowDays / 365
	l := emptyLoss()
	for u := range m.Units {
		if r.Float64() < p.PackLossYear*w {
			l.Units[u] = append(l.Units[u], Interval{0, m.Units[u].Size})
		}
	}
	gb := float64(m.TotalBytes()+lay.ParityBytes()) / 1e9
	for n := poisson(r, p.SectorsPerGBY*w*gb); n > 0; n-- {
		x := r.Int64N(m.TotalBytes() + lay.ParityBytes())
		if x < m.TotalBytes() {
			u, off := 0, x
			for i, un := range m.Units {
				if off < un.Size {
					u = i
					break
				}
				off -= un.Size
			}
			off -= off % 4096
			l.Units[u] = append(l.Units[u], Interval{off, min(off+4096, m.Units[u].Size)})
		} else if len(lay.Stripes) > 0 {
			si := r.IntN(len(lay.Stripes))
			st := lay.Stripes[si]
			j := st.Code.K + r.IntN(st.Code.M)
			off := r.Int64N(max(st.Len, 1))
			off -= off % 4096
			l.Parity[[2]int{si, j}] = append(l.Parity[[2]int{si, j}], Interval{off, min(off+4096, st.Len)})
		}
	}
	if r.Float64() < p.LocalDomYear*w {
		l.Domains[DomLocal] = true
	}
	if r.Float64() < p.BucketDomYear*w {
		l.Domains[DomBucket] = true
	}
	if r.Float64() < p.SecondDomYear*w {
		l.Domains[DomSecond] = true
	}
	if r.Float64() < p.CohortYear*w {
		l = Union(l, Cohort(m, r))
	}
	return l
}

func poisson(r *rand.Rand, lambda float64) int {
	if lambda <= 0 {
		return 0
	}
	if lambda > 50 {
		return max(0, int(math.Round(lambda+math.Sqrt(lambda)*r.NormFloat64())))
	}
	L := math.Exp(-lambda)
	k, p := 0, 1.0
	for {
		p *= r.Float64()
		if p <= L {
			return k
		}
		k++
	}
}

// Empty reports whether a loss loses nothing.
func (l *Loss) Empty() bool {
	return len(l.Domains) == 0 && len(l.Units) == 0 && len(l.Parity) == 0
}

// Quantile returns the q-quantile of xs (sorted copy).
func Quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	return s[min(len(s)-1, int(q*float64(len(s))))]
}
