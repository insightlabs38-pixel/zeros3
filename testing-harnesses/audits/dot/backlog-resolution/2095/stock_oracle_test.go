package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
)

func (s *Store) arrayCheck2095Stock(tree string, gen uint64, root string, digest, units bool) (*ArrayCheckResult, error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer f.close()
	res := &ArrayCheckResult{Tree: tree, Generation: f.rd.root.Gen, Arrays: []ArrayCheckItem{}}
	_, err = f.hierarchy(root, func(a *arrayNode) error {
		if a.group {
			return nil
		}
		it := ArrayCheckItem{Path: a.path, Opaque: a.opaque}
		defer func() { res.Arrays = append(res.Arrays, it) }()
		if a.opaque != "" {
			return nil
		}
		cells, err := f.cells(a)
		if err != nil {
			return err
		}
		it.Files = len(cells)
		for _, c := range cells {
			if !units {
				break
			}
			src, err := f.open(a.fileOf(c))
			if err == nil && src != nil {
				var st arrayReadStats
				out := make([]byte, 0)
				whole := arraySel{make([]int64, len(c)), make([]int64, len(c)), make([]int64, len(c))} // meets nothing
				err = a.checkUnits2095Stock(src, a.chain, a.chunk, arrayOrigin(c, a.chunk), whole, out, &st)
				it.Units += st.Chunks
			}
			if err != nil {
				res.Damaged++
				if len(it.Problems) < 20 {
					it.Problems = append(it.Problems, fmt.Sprintf("%s: %v", a.fileOf(c), err))
				}
			}
		}
		if digest && len(it.Problems) == 0 {
			h := sha256.New()
			rows := int64(1)
			if len(a.shape) > 0 {
				rows = max(a.chunk[0], 1)
			} else {
				b, _, err := f.readSel(a, arraySel{})
				if err != nil {
					return err
				}
				h.Write(b)
			}
			for lo := int64(0); len(a.shape) > 0 && lo < a.shape[0]; lo += rows {
				box := arrayBox{make([]int64, len(a.shape)), slices.Clone(a.shape)}
				box.lo[0], box.hi[0] = lo, min(lo+rows, a.shape[0])
				b, _, err := f.readSel(a, box.sel())
				if err != nil {
					return err
				}
				h.Write(b)
			}
			it.Digest = hex.EncodeToString(h.Sum(nil))
		}
		return nil
	})
	return res, err
}

// checkUnits decodes every unit of a chunk's bytes.
func (a *arrayNode) checkUnits2095Stock(src arraySrc, chain *arrayChain, cs, origin []int64, s arraySel, out []byte, st *arrayReadStats) error {
	if chain.ab.shard == nil {
		raw, err := src.readAt(0, src.size())
		if err != nil {
			return err
		}
		st.Chunks++
		_, err = chain.decode(raw, cs, a.dtype)
		return err
	}
	sh := chain.ab.shard
	per := make([]int64, len(cs))
	for i := range cs {
		per[i] = cs[i] / sh.inner[i]
	}
	ix, err := a.readShardIndex(src, sh, per, st)
	if err != nil {
		return err
	}
	type span struct{ off, n uint64 }
	var spans []span
	err = arrayEach(per, func(j int64, ic []int64) error {
		if ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
			return nil
		}
		off, n := ix[2*j], ix[2*j+1]
		if off > uint64(src.size()) || n > uint64(src.size())-off {
			return fmt.Errorf("%w: inner chunk %v lies outside its shard", errArrayDamaged, ic)
		}
		spans = append(spans, span{off, n})
		b, err := src.readAt(int64(off), int64(n))
		if err != nil {
			return err
		}
		at := make([]int64, len(ic))
		for i := range ic {
			at[i] = origin[i] + ic[i]*sh.inner[i]
		}
		return a.checkUnits2095Stock(arrayBytes(b), sh.chain, sh.inner, at, s, out, st)
	})
	if err != nil {
		return err
	}
	slices.SortFunc(spans, func(x, y span) int { return cmp.Compare(x.off, y.off) })
	isz := uint64(sh.indexSize(arrayProd(per)))
	for i := range spans {
		if i > 0 && spans[i].off < spans[i-1].off+spans[i-1].n {
			return fmt.Errorf("%w: inner chunks overlap", errArrayDamaged)
		}
		if sh.atStart && spans[i].off < isz || !sh.atStart && spans[i].off+spans[i].n > uint64(src.size())-isz {
			return fmt.Errorf("%w: an inner chunk overlaps the index", errArrayDamaged)
		}
	}
	return nil
}
