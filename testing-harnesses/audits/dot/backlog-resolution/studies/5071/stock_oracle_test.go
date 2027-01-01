package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

func (s *Store) recordsExportBase5071(w io.Writer, id string, base, gen uint64, mode int, obs *obs5071) (*RecordsExportStats, error) {
	gens, err := s.RecordsGenerations(id)
	if err != nil {
		return nil, err
	}
	if gen == 0 {
		gen = gens[len(gens)-1]
	}
	if base >= gen || !slices.Contains(gens, gen) || base != 0 && !slices.Contains(gens, base) {
		return nil, fmt.Errorf("%w: the generations are not retained, or the base is not before the last", errRecords)
	}
	var readers []*RecordsReader
	defer func() {
		for _, rd := range readers {
			rd.Close()
		}
	}()
	open := func(g uint64) (*RecordsReader, error) {
		rd, err := s.RecordsOpen(id, g)
		if err == nil {
			readers = append(readers, rd)
		}
		return rd, err
	}
	st := &RecordsExportStats{Head: RecordsExportHead{Version: recAPIVersion, ID: id, Base: base}}
	seen := map[[32]byte]bool{} // nodes and chunks the file holds, or the base names
	if base != 0 {
		rd, err := open(base)
		if err != nil {
			return nil, err
		}
		st.Head.BaseCommit = hex.EncodeToString(rd.root.commit[:])
		if err := s.recNames(rd.root.tree, seen, false, false, nil); err != nil {
			return nil, err
		}
	}
	var roots []*RecordsRoot
	for _, g := range gens {
		if g > base && g <= gen {
			rd, err := open(g)
			if err != nil {
				return nil, err
			}
			roots = append(roots, rd.root)
			st.Head.Generations = append(st.Head.Generations, g)
		}
	}
	defer s.beginRead()()
	if base != 0 && mode != 0 {
		var needed map[[32]byte]int64
		if mode == 2 {
			needed = map[[32]byte]int64{}
			prev := readers[0].root.tree
			for _, r := range roots {
				err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, _, y []byte) error {
					if len(y) == 0 || y[0] != recFormChunked {
						return nil
					}
					v, e := recDecode(y)
					if e != nil {
						return e
					}
					for _, c := range v.chunks {
						if n := needed[c.sum]; n != 0 && n != c.n {
							return errRecordsNode
						}
						needed[c.sum] = c.n
					}
					return nil
				})
				if err != nil {
					return nil, err
				}
				prev = r.tree
			}
			obs.candidates = len(needed)
		}
		if err := s.baseChunkDescriptors5071(readers[0].root.tree, seen, needed, obs); err != nil {
			return nil, err
		}
	}
	x := &recExportWriter{w: w, h: sha256.New()}
	head, _ := json.Marshal(st.Head)
	x.write([]byte(recExportMagic))
	x.write(append(head, '\n'))
	emit := func(kind byte, sum [32]byte, b []byte) {
		x.entry(kind, sum, b)
		if kind == recExNode {
			st.Nodes++
			st.NodeBytes += int64(len(b))
		} else {
			st.Chunks++
			st.ChunkBytes += int64(len(b))
		}
	}
	prev := volRef{}
	if base != 0 {
		prev = readers[0].root.tree
	}
	for _, r := range roots {
		// A chunk the generation before names is in the file or the base already; the others are in records it changed.
		// With nothing before it, the walk itself gives the chunks of every leaf.
		if prev.n > 0 {
			err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, _, y []byte) error {
				return s.recChunks(y, seen, func(c chunkSum, b []byte) { emit(recExChunk, c.sum, b) })
			})
			if err != nil {
				return nil, err
			}
		}
		if err := s.recNames(r.tree, seen, true, prev.n == 0, emit); err != nil {
			return nil, err
		}
		x.entry(recExRoot, r.commit, r.raw)
		prev = r.tree
	}
	if x.err != nil {
		return nil, x.err
	}
	x.write([]byte(recExportEnd))
	x.write(x.h.Sum(nil))
	st.Bytes = x.n
	return st, x.err
}

type obs5071 struct {
	nodes, leaves, descriptors, matched, candidates int
	raw                                             int64
}

func (s *Store) baseChunkDescriptors5071(ref volRef, seen map[[32]byte]bool, needed map[[32]byte]int64, obs *obs5071) error {
	if ref.n == 0 || needed != nil && len(needed) == 0 {
		return nil
	}
	n, e := s.mapNode(recMap, ref)
	if e != nil {
		return e
	}
	obs.nodes++
	obs.raw += int64(ref.n)
	if ref.level > 0 {
		for _, k := range n.kids {
			if e := s.baseChunkDescriptors5071(k, seen, needed, obs); e != nil {
				return e
			}
			if needed != nil && len(needed) == 0 {
				break
			}
		}
		return nil
	}
	obs.leaves++
	for _, raw := range n.vals {
		if len(raw) == 0 || raw[0] != recFormChunked {
			continue
		}
		v, e := recDecode(raw)
		if e != nil {
			return e
		}
		for _, c := range v.chunks {
			obs.descriptors++
			if needed == nil {
				if !seen[c.sum] {
					obs.matched++
				}
				seen[c.sum] = true
			} else if needed[c.sum] == c.n {
				seen[c.sum] = true
				delete(needed, c.sum)
				obs.matched++
			}
		}
		if needed != nil && len(needed) == 0 {
			break
		}
	}
	return nil
}
