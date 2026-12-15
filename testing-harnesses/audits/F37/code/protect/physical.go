package protect

import "sort"

// Physical encoding and repair of a layout over real unit bytes. Shards are
// materialized one stripe at a time, so memory is one stripe (N x Len).

// UnitReader returns length bytes of unit u at off (it may serve from disk).
type UnitReader func(u int, off int64, p []byte) error

func gatherShard(st *Stripe, i int, read UnitReader, buf []byte) error {
	clear(buf)
	for _, p := range st.Shards[i].Pieces {
		if err := read(p.Unit, p.UnitOff, buf[p.ShardOff:p.ShardOff+p.Len]); err != nil {
			return err
		}
	}
	return nil
}

// EncodeStripe computes the parity shards of stripe st.
func EncodeStripe(st *Stripe, read UnitReader) ([][]byte, error) {
	c := st.Code
	data := make([][]byte, c.K)
	for i := range data {
		data[i] = make([]byte, st.Len)
		if err := gatherShard(st, i, read, data[i]); err != nil {
			return nil, err
		}
	}
	par := make([][]byte, c.M)
	for j := range par {
		par[j] = make([]byte, st.Len)
	}
	c.Encode(data, par)
	return par, nil
}

// RepairStripe rebuilds the lost ranges of stripe st's data shards. lost[i]
// gives shard i's lost ranges (shard coordinates; parity shards included);
// read serves surviving unit bytes (lost bytes may hold anything), par holds
// the surviving parity. write receives each rebuilt unit range. It returns
// the shard ranges it could not rebuild and the bytes it read.
func RepairStripe(st *Stripe, lost [][]Interval, read UnitReader, par [][]byte,
	write func(u int, off int64, p []byte) error) (unrec [][]Interval, readBytes int64, err error) {
	c := st.Code
	n := c.N()
	unrec = make([][]Interval, n)
	var pts []int64
	for i := range lost {
		for _, iv := range lost[i] {
			pts = append(pts, iv.A, iv.B)
		}
	}
	if len(pts) == 0 {
		return unrec, 0, nil
	}
	sort.Slice(pts, func(a, b int) bool { return pts[a] < pts[b] })
	pts = uniq(pts)
	shards := make([][]byte, n)
	loaded := make([]bool, n)
	load := func(i int) error {
		if loaded[i] {
			return nil
		}
		loaded[i] = true
		if i >= c.K {
			shards[i] = par[i-c.K]
			return nil
		}
		shards[i] = make([]byte, st.Len)
		readBytes += st.Len
		return gatherShard(st, i, read, shards[i])
	}
	for pi := 0; pi+1 < len(pts); pi++ {
		a, b := pts[pi], pts[pi+1]
		var mask uint64
		for i := range lost {
			for _, iv := range lost[i] {
				if iv.A <= a && b <= iv.B {
					mask |= 1 << i
					break
				}
			}
		}
		if mask == 0 {
			continue
		}
		plan := c.Plan(mask)
		for i := 0; i < c.K; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			if plan.Src[i] == nil {
				unrec[i] = append(unrec[i], Interval{a, b})
				continue
			}
			out := make([]byte, b-a)
			for j, s := range plan.Src[i] {
				if err := load(s); err != nil {
					return nil, readBytes, err
				}
				mulAdd(out, shards[s][a:b], plan.Coef[i][j])
			}
			for _, p := range st.Shards[i].Pieces {
				x, y := max(a, p.ShardOff), min(b, p.ShardOff+p.Len)
				if x < y {
					if err := write(p.Unit, x-p.ShardOff+p.UnitOff, out[x-a:y-a]); err != nil {
						return nil, readBytes, err
					}
				}
			}
		}
	}
	return unrec, readBytes, nil
}

// ShardLoss converts a unit-level loss into per-shard lost ranges of stripe
// si (the same mapping Evaluate uses).
func ShardLoss(l *Layout, si int, ls *Loss) [][]Interval {
	st := &l.Stripes[si]
	n := st.Code.N()
	out := make([][]Interval, n)
	for i := 0; i < n; i++ {
		sh := st.Shards[i]
		if i >= st.Code.K {
			if ls.Domains[sh.Domain] {
				out[i] = []Interval{{0, st.Len}}
			} else {
				out[i] = ls.Parity[[2]int{si, i}]
			}
			continue
		}
		for _, p := range sh.Pieces {
			for _, iv := range ls.unitLost(l.Units[p.Unit], p.Unit) {
				a, b := max(iv.A, p.UnitOff), min(iv.B, p.UnitOff+p.Len)
				if a < b {
					out[i] = append(out[i], Interval{a - p.UnitOff + p.ShardOff, b - p.UnitOff + p.ShardOff})
				}
			}
		}
	}
	return out
}
