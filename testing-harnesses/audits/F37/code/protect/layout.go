package protect

import (
	"fmt"
	"sort"
)

// Unit is one independently losable stored object: a pack body, a loose
// chunk file, or (live-record layouts) a run of live records. Domain is the
// fault domain that holds the unit's primary copy.
type Unit struct {
	ID     string
	Size   int64
	Domain int
}

// Piece places Len bytes of a unit at ShardOff within one data shard.
type Piece struct {
	Unit              int
	UnitOff, ShardOff int64
	Len               int64
}

// Shard is one column of a stripe. Data shards carry pieces (bytes past the
// last piece are implicit zero padding, never stored and never lost); parity
// shards carry none and live in Domain.
type Shard struct {
	Pieces []Piece
	Domain int
}

// Stripe is one codeword: Code.N() shards of Len bytes each.
type Stripe struct {
	Code   *Code
	Len    int64
	Shards []Shard
}

// Layout is a complete protection plan over a list of units.
type Layout struct {
	Name    string
	Units   []Unit
	Stripes []Stripe
}

// ParityBytes is the stored redundancy of the layout (parity shards in full;
// replicas count as parity).
func (l *Layout) ParityBytes() int64 {
	var n int64
	for _, s := range l.Stripes {
		n += int64(s.Code.M) * s.Len
	}
	return n
}

// PadBytes is the implicit zero padding the parity covers beyond real data.
func (l *Layout) PadBytes() int64 {
	var pad int64
	for _, s := range l.Stripes {
		for i := 0; i < s.Code.K; i++ {
			var used int64
			for _, p := range s.Shards[i].Pieces {
				used += p.Len
			}
			pad += s.Len - used
		}
	}
	return pad
}

// ProtectedBytes counts unit bytes covered by some stripe.
func (l *Layout) ProtectedBytes() int64 {
	var n int64
	for _, s := range l.Stripes {
		for i := 0; i < s.Code.K; i++ {
			for _, p := range s.Shards[i].Pieces {
				n += p.Len
			}
		}
	}
	return n
}

// ParityDomain chooses where parity shard j of stripe s lives.
type ParityDomain func(stripe, j int, dataDomains []int) int

// FixedDomain places every parity shard in domain d.
func FixedDomain(d int) ParityDomain { return func(int, int, []int) int { return d } }

// Padded groups the units in order k at a time; each stripe is as long as
// its largest member (F33 inter-pack style, padding the rest with zeros).
func Padded(name string, units []Unit, order []int, c *Code, pd ParityDomain) *Layout {
	l := &Layout{Name: name, Units: units}
	for at := 0; at < len(order); at += c.K {
		grp := order[at:min(at+c.K, len(order))]
		var st Stripe
		st.Code = c
		st.Shards = make([]Shard, c.N())
		var doms []int
		for i, u := range grp {
			st.Shards[i] = Shard{Pieces: []Piece{{Unit: u, Len: units[u].Size}}, Domain: units[u].Domain}
			st.Len = max(st.Len, units[u].Size)
			doms = append(doms, units[u].Domain)
		}
		for j := 0; j < c.M; j++ {
			st.Shards[c.K+j].Domain = pd(len(l.Stripes), j, doms)
		}
		l.Stripes = append(l.Stripes, st)
	}
	return l
}

// BySize returns the unit order sorted by size (descending), so stripes of a
// padded layout hold units of similar size.
func BySize(units []Unit, sel []int) []int {
	o := append([]int(nil), sel...)
	sort.SliceStable(o, func(a, b int) bool { return units[o[a]].Size > units[o[b]].Size })
	return o
}

// Stream concatenates the units in order into a stream cut into groups of at
// most groupCap bytes (0: one group); each group is split into K contiguous
// columns of equal length and one stripe protects the columns. Padding is
// below K bytes per group. A unit no longer than a column spans at most two
// columns at disjoint offsets, so a code that tolerates t erasures recovers
// any t such units lost whole.
func Stream(name string, units []Unit, order []int, c *Code, groupCap int64, pd ParityDomain) *Layout {
	ex := make([]Extent, len(order))
	for i, u := range order {
		ex[i] = Extent{U: u, Len: units[u].Size}
	}
	return StreamExtents(name, units, ex, c, groupCap, pd)
}

// Extent is Len bytes of unit U from Off.
type Extent struct {
	U        int
	Off, Len int64
}

// StreamExtents is Stream over arbitrary unit ranges (e.g. only the live
// records of each pack).
func StreamExtents(name string, units []Unit, order []Extent, c *Code, groupCap int64, pd ParityDomain) *Layout {
	l := &Layout{Name: name, Units: units}
	type ext struct {
		u        int
		off, len int64
	}
	var cur []ext
	var curLen int64
	flush := func() {
		if curLen == 0 {
			return
		}
		col := (curLen + int64(c.K) - 1) / int64(c.K)
		st := Stripe{Code: c, Len: col, Shards: make([]Shard, c.N())}
		// walk extents assigning to columns
		var pos int64
		domSeen := map[int]bool{}
		var doms []int
		for _, e := range cur {
			left, uoff := e.len, e.off
			for left > 0 {
				ci := int(pos / col)
				so := pos % col
				n := min(left, col-so)
				st.Shards[ci].Pieces = append(st.Shards[ci].Pieces, Piece{Unit: e.u, UnitOff: uoff, ShardOff: so, Len: n})
				st.Shards[ci].Domain = units[e.u].Domain
				if !domSeen[units[e.u].Domain] {
					domSeen[units[e.u].Domain] = true
					doms = append(doms, units[e.u].Domain)
				}
				pos += n
				uoff += n
				left -= n
			}
		}
		for j := 0; j < c.M; j++ {
			st.Shards[c.K+j].Domain = pd(len(l.Stripes), j, doms)
		}
		l.Stripes = append(l.Stripes, st)
		cur, curLen = nil, 0
	}
	for _, x := range order {
		u, size, off := x.U, x.Len, x.Off
		for size > 0 {
			room := size
			if groupCap > 0 {
				room = min(size, groupCap-curLen)
			}
			cur = append(cur, ext{u, off, room})
			curLen += room
			off += room
			size -= room
			if groupCap > 0 && curLen >= groupCap {
				flush()
			}
		}
	}
	flush()
	return l
}

// Intra protects each unit on its own: blocks of block bytes, stripes of
// c.K consecutive blocks plus parity (the engine's pack-parity sidecar is
// Intra with XOR(8) and 1 MiB blocks). Losing a whole unit is not covered.
func Intra(name string, units []Unit, sel []int, c *Code, block int64, pd ParityDomain) *Layout {
	l := &Layout{Name: name, Units: units}
	for _, u := range sel {
		size := units[u].Size
		for so := int64(0); so < size; so += block * int64(c.K) {
			st := Stripe{Code: c, Shards: make([]Shard, c.N())}
			for i := 0; i < c.K; i++ {
				off := so + int64(i)*block
				if off >= size {
					break
				}
				n := min(block, size-off)
				st.Shards[i] = Shard{Pieces: []Piece{{Unit: u, UnitOff: off, Len: n}}, Domain: units[u].Domain}
				st.Len = max(st.Len, n)
			}
			for j := 0; j < c.M; j++ {
				st.Shards[c.K+j].Domain = pd(len(l.Stripes), j, []int{units[u].Domain})
			}
			l.Stripes = append(l.Stripes, st)
		}
	}
	return l
}

// Replicate stores R-1 more copies of each selected unit, copy j in the
// domain pd chooses.
func Replicate(name string, units []Unit, sel []int, r int, pd ParityDomain) *Layout {
	return Padded(name, units, sel, Replication(r), pd)
}

// Merge combines layouts over the same units (e.g. replicate the hot set,
// code the rest).
func Merge(name string, ls ...*Layout) *Layout {
	out := &Layout{Name: name}
	for _, l := range ls {
		if out.Units == nil {
			out.Units = l.Units
		}
		out.Stripes = append(out.Stripes, l.Stripes...)
	}
	return out
}

func (l *Layout) String() string {
	var data int64
	for _, u := range l.Units {
		data += u.Size
	}
	return fmt.Sprintf("%s: stripes %d parity %d (%.2f%% of %d) pad %d protected %.1f%%", l.Name, len(l.Stripes),
		l.ParityBytes(), 100*float64(l.ParityBytes())/float64(max(data, 1)), data, l.PadBytes(),
		100*float64(l.ProtectedBytes())/float64(max(data, 1)))
}
