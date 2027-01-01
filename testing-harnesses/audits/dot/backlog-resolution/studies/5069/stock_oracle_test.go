package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

func (s *Store) recordsExportStock5069(w io.Writer, id string, base, gen uint64) (*RecordsExportStats, error) {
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
