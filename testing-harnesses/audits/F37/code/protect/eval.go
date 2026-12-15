package protect

import "sort"

// Interval is a half-open byte range [A, B).
type Interval struct{ A, B int64 }

// Loss is one failure event: whole domains lost, unit byte ranges lost
// (whole loss is [0, Size)), and parity shards lost by (stripe, shard).
type Loss struct {
	Domains map[int]bool
	Units   map[int][]Interval
	Parity  map[[2]int][]Interval
}

func (ls *Loss) unitLost(u Unit, idx int) []Interval {
	if ls.Domains[u.Domain] {
		return []Interval{{0, u.Size}}
	}
	return ls.Units[idx]
}

// Outcome is what a layout recovers from one loss.
type Outcome struct {
	// Unrecovered lists, per unit, the byte ranges still lost after decode.
	Unrecovered map[int][]Interval
	LostBytes   int64 // unit bytes lost before decode
	Recovered   int64 // unit bytes rebuilt
	ReadBytes   int64 // surviving shard bytes read to rebuild them
	ParityLost  int64 // parity bytes lost (to rebuild for full protection)
}

// Evaluate decodes a loss against a layout. Units that no stripe covers keep
// their losses.
func Evaluate(l *Layout, ls *Loss) *Outcome {
	o := &Outcome{Unrecovered: map[int][]Interval{}}
	covered := map[int][]Interval{} // unit ranges a stripe covers
	type seg struct {
		a, b int64
		lost uint64
	}
	for si, st := range l.Stripes {
		n := st.Code.N()
		shardLost := make([][]Interval, n)
		for i := 0; i < n; i++ {
			sh := st.Shards[i]
			if i >= st.Code.K {
				if ls.Domains[sh.Domain] {
					shardLost[i] = []Interval{{0, st.Len}}
				} else {
					shardLost[i] = ls.Parity[[2]int{si, i}]
				}
				for _, iv := range shardLost[i] {
					o.ParityLost += iv.B - iv.A
				}
				continue
			}
			for _, p := range sh.Pieces {
				covered[p.Unit] = append(covered[p.Unit], Interval{p.UnitOff, p.UnitOff + p.Len})
				for _, iv := range ls.unitLost(l.Units[p.Unit], p.Unit) {
					a, b := max(iv.A, p.UnitOff), min(iv.B, p.UnitOff+p.Len)
					if a < b {
						shardLost[i] = append(shardLost[i], Interval{a - p.UnitOff + p.ShardOff, b - p.UnitOff + p.ShardOff})
					}
				}
			}
		}
		// sweep shard offsets
		var pts []int64
		any := false
		for i := range shardLost {
			for _, iv := range shardLost[i] {
				pts = append(pts, iv.A, iv.B)
				any = true
			}
		}
		if !any {
			continue
		}
		sort.Slice(pts, func(a, b int) bool { return pts[a] < pts[b] })
		pts = uniq(pts)
		for pi := 0; pi+1 < len(pts); pi++ {
			a, b := pts[pi], pts[pi+1]
			var mask uint64
			for i := range shardLost {
				for _, iv := range shardLost[i] {
					if iv.A <= a && b <= iv.B {
						mask |= 1 << i
						break
					}
				}
			}
			if mask == 0 {
				continue
			}
			plan := st.Code.Plan(mask)
			srcs := map[int]bool{}
			for i := 0; i < st.Code.K; i++ {
				if mask&(1<<i) == 0 {
					continue
				}
				// map the segment back to unit ranges
				for _, p := range st.Shards[i].Pieces {
					x, y := max(a, p.ShardOff), min(b, p.ShardOff+p.Len)
					if x >= y {
						continue
					}
					ua, ub := x-p.ShardOff+p.UnitOff, y-p.ShardOff+p.UnitOff
					if plan.Src[i] == nil {
						o.Unrecovered[p.Unit] = append(o.Unrecovered[p.Unit], Interval{ua, ub})
					} else {
						o.Recovered += ub - ua
					}
				}
				if plan.Src[i] != nil {
					for _, s := range plan.Src[i] {
						srcs[s] = true
					}
					if len(plan.Src[i]) < plan.Reads[i] {
						// MDS decode reads K shards: count the extra reads as the first surviving ones
						for s := 0; s < st.Code.N() && len(srcs) < plan.Reads[i]; s++ {
							if mask&(1<<s) == 0 {
								srcs[s] = true
							}
						}
					}
				}
			}
			o.ReadBytes += int64(len(srcs)) * (b - a)
		}
	}
	// losses outside every stripe stay lost; count lost bytes
	for ui, u := range l.Units {
		lost := normalize(ls.unitLost(u, ui))
		for _, iv := range lost {
			o.LostBytes += iv.B - iv.A
		}
		rest := subtract(lost, normalize(covered[ui]))
		o.Unrecovered[ui] = normalize(append(o.Unrecovered[ui], rest...))
		if len(o.Unrecovered[ui]) == 0 {
			delete(o.Unrecovered, ui)
		}
	}
	return o
}

func uniq(p []int64) []int64 {
	out := p[:0]
	for i, v := range p {
		if i == 0 || v != p[i-1] {
			out = append(out, v)
		}
	}
	return out
}

func normalize(iv []Interval) []Interval {
	if len(iv) == 0 {
		return nil
	}
	s := append([]Interval(nil), iv...)
	sort.Slice(s, func(a, b int) bool { return s[a].A < s[b].A })
	out := []Interval{s[0]}
	for _, x := range s[1:] {
		last := &out[len(out)-1]
		if x.A <= last.B {
			last.B = max(last.B, x.B)
		} else {
			out = append(out, x)
		}
	}
	return out
}

// subtract returns a minus b (both normalized).
func subtract(a, b []Interval) []Interval {
	var out []Interval
	for _, x := range a {
		cur := x.A
		for _, y := range b {
			if y.B <= cur || y.A >= x.B {
				continue
			}
			if y.A > cur {
				out = append(out, Interval{cur, y.A})
			}
			cur = max(cur, y.B)
		}
		if cur < x.B {
			out = append(out, Interval{cur, x.B})
		}
	}
	return out
}

func overlaps(iv []Interval, a, b int64) bool {
	for _, x := range iv {
		if x.A < b && a < x.B {
			return true
		}
	}
	return false
}
