package protect

// Lifecycle cost of keeping redundancy current while the store changes,
// computed from consecutive inventories (each a consistent snapshot after
// one history step). Units are either pack files (pack-keyed: protection
// follows pack identity, so repack re-protects moved data) or live chunks
// (chunk-keyed: protection follows chunk digests, which repack preserves).
//
// IO model per policy, bytes:
//   rep:        birth writes a copy (size); death deletes it (free).
//   code eager: birth updates m parities in place (read m*size, write m*size);
//               death subtracts the unit (read size, read m*size, write m*size).
//   code lazy:  birth as eager; death leaves the dead bytes in their group,
//               where they stay pinned (space, not IO) until the group is rebuilt.
//   tiered:     a unit is replicated while younger than Age steps; at Age it
//               is encoded (read size, read+write m*size) and its copy deleted;
//               death before Age is free, after Age is an eager subtraction.

type LifePolicy struct {
	Name  string
	Keyed string  // "pack" or "chunk"
	Kind  string  // "rep", "eager", "lazy", "tiered"
	M     int     // parities (code kinds)
	K     int     // data columns (steady-state overhead m/k)
	Age   int     // tiered: steps before encoding
	Frac  float64 // steady-state redundancy fraction for rep (1) or code (m/k)
}

type LifeResult struct {
	Policy        string  `json:"policy"`
	Keyed         string  `json:"keyed"`
	ReadBytes     int64   `json:"read_bytes"`
	WriteBytes    int64   `json:"write_bytes"`
	BornBytes     int64   `json:"born_bytes"` // unit bytes created over the history
	FinalBytes    int64   `json:"final_bytes"`
	FinalRedund   int64   `json:"final_redundancy_bytes"`
	PinnedDead    int64   `json:"pinned_dead_bytes"` // lazy: retired bytes still held by parity at the end
	UnprotectedAt []int64 `json:"-"`
}

type lifeUnit struct {
	size    int64
	born    int
	encoded bool
}

// unitsOf returns the protected units of one inventory: packs by id, or live
// chunks by digest (stored payload + record header).
func unitsOf(inv *Inventory, keyed string) map[string]int64 {
	out := map[string]int64{}
	if keyed == "pack" {
		for _, p := range inv.Packs {
			out[p.ID] = p.Size
		}
		return out
	}
	live := make([]bool, len(inv.Chunks))
	for _, r := range inv.Roots {
		for _, c := range r.C {
			live[c] = true
		}
	}
	for _, p := range inv.Packs {
		for _, r := range p.Recs {
			if live[r[0]] {
				d := inv.Chunks[r[0]]
				if _, ok := out[d]; !ok {
					out[d] = r[2] + RecordHeader
				}
			}
		}
	}
	return out
}

// Lifecycle runs one policy over a sequence of inventories.
func Lifecycle(invs []*Inventory, p LifePolicy) LifeResult {
	res := LifeResult{Policy: p.Name, Keyed: p.Keyed}
	cur := map[string]*lifeUnit{}
	m := int64(p.M)
	for step, inv := range invs {
		next := unitsOf(inv, p.Keyed)
		// deaths
		for id, u := range cur {
			if _, ok := next[id]; ok {
				continue
			}
			switch p.Kind {
			case "eager":
				res.ReadBytes += u.size + m*u.size
				res.WriteBytes += m * u.size
			case "lazy":
				res.PinnedDead += u.size
			case "tiered":
				if u.encoded {
					res.ReadBytes += u.size + m*u.size
					res.WriteBytes += m * u.size
				}
			}
			delete(cur, id)
		}
		// births
		for id, sz := range next {
			if _, ok := cur[id]; ok {
				continue
			}
			cur[id] = &lifeUnit{size: sz, born: step}
			res.BornBytes += sz
			switch p.Kind {
			case "rep", "tiered":
				res.WriteBytes += sz
			case "eager", "lazy":
				res.ReadBytes += m * sz
				res.WriteBytes += m * sz
			}
		}
		// tiered encoding
		if p.Kind == "tiered" {
			for _, u := range cur {
				if !u.encoded && step-u.born >= p.Age {
					u.encoded = true
					res.ReadBytes += u.size + m*u.size
					res.WriteBytes += m * u.size
				}
			}
		}
	}
	for _, u := range cur {
		res.FinalBytes += u.size
		switch p.Kind {
		case "rep":
			res.FinalRedund += u.size
		case "eager", "lazy":
			res.FinalRedund += u.size * m / int64(p.K)
		case "tiered":
			if u.encoded {
				res.FinalRedund += u.size * m / int64(p.K)
			} else {
				res.FinalRedund += u.size
			}
		}
	}
	return res
}
