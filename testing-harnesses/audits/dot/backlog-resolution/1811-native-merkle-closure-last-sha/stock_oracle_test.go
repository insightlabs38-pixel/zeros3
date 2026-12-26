package main

import (
	"encoding/binary"
	"fmt"
)

type stockMerkleDecoder1811 struct{}

type stockMerkleDec1811 struct {
	c       *repCall
	h       merkleHash
	root    string
	rootSHA [32]byte
	nodes   map[string][32]byte // every section record of the representation
	sha     map[string][32]byte
}

func newStockMerkleDec1811(c *repCall) (*stockMerkleDec1811, error) {
	r := c.Rep.Recipe
	if len(r) < 2 {
		return nil, repCorrupt("Merkle recipe")
	}
	h, ok := merkleHashes[r[0]]
	if !ok {
		return nil, fmt.Errorf("%w: Merkle native hash tag %d", errRepUnsupported, r[0])
	}
	l, n := binary.Uvarint(r[1:])
	if n <= 0 || l > 64 || uint64(len(r)-1-n) != l || len(c.Rep.Members) < 1 || c.Rep.Members[0].Role != repStored {
		return nil, repCorrupt("Merkle recipe")
	}
	s := &stockMerkleDec1811{c: c, h: h, root: string(r[1+n:]), rootSHA: c.Rep.Members[0].SHA, sha: map[string][32]byte{}, nodes: map[string][32]byte{}}
	// the representation's own sections are the whole native map: no global state
	for _, x := range c.Rep.Indexes {
		if x.KeyWidth != int(l) {
			return nil, repCorrupt("Merkle section key width %d, root identity %d", x.KeyWidth, l)
		}
		err := repScanIndex(c.env.Src, x, func(k []byte, t [32]byte) error {
			id := string(k)
			if prev, dup := s.nodes[id]; dup && prev != t {
				return fmt.Errorf("%w: node %x", errRepAmbiguous, k[:min(len(k), 6)])
			}
			s.nodes[id] = t
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *stockMerkleDec1811) get(id string) ([]byte, []string, error) {
	var sum [32]byte
	if t, ok := s.nodes[id]; ok {
		sum = t
	} else if id == s.root {
		sum = s.rootSHA
	} else if s.h.name == "sha256" && len(id) == 32 { // the native identity is the component identity
		copy(sum[:], id)
	} else {
		return nil, nil, fmt.Errorf("%w: native node %x", errRepMissing, id[:min(len(id), 6)])
	}
	p, err := s.c.getAny(sum)
	if err != nil {
		return nil, nil, err
	}
	if string(s.h.sum(p)) != id {
		return nil, nil, fmt.Errorf("%w: node %x does not hash to its native identity", errRepMismatch, id[:min(len(id), 6)])
	}
	kids, err := merkleKids(p)
	if err != nil {
		return nil, nil, err
	}
	s.sha[id] = sum
	return p, kids, nil
}

func (stockMerkleDecoder1811) Decode(c *repCall) error {
	s, err := newStockMerkleDec1811(c)
	if err != nil {
		return err
	}
	if len(s.nodes) > 1 { // the sections name every node: read them in physical order
		ids := make([][32]byte, 0, len(s.nodes))
		for _, sum := range s.nodes {
			ids = append(ids, sum)
		}
		c.prefetchSet(ids)
	}
	return merkleSnapshot(s, s.root, c.W)
}

func (stockMerkleDecoder1811) Expand(c *repCall, emit func([32]byte)) error {
	s, err := newStockMerkleDec1811(c)
	if err != nil {
		return err
	}
	return merkleWalk(s, s.root, func(id string, _ []byte) error { emit(s.sha[id]); return nil })
}
