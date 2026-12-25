package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"sort"
)

func (b *repBuilder) encodeMerkleStock1018(src io.ReaderAt, size int64, cat *repCatalog) (*repObject, error) {
	if err := b.budget.inspect(size); err != nil {
		return nil, err
	}
	m, err := scanMerkle(src, size)
	if err != nil {
		return nil, err
	}
	direct := m.h.name == "sha256" && len(m.root) == 32
	dom := repMerkleDomain(m.tag, len(m.root))
	known := func(id string) bool {
		i, ok := m.byID[id]
		if direct || cat == nil || !ok {
			return false
		}
		t, found, err := cat.resolve(dom, []byte(id))
		return err == nil && found && t == m.nodes[i].sha
	}
	// Discover the nodes this revision must write; a known node prunes its subtree.
	var fresh []int32
	var reused []string
	{
		stack := []string{m.root}
		seen := map[string]bool{}
		for len(stack) > 0 {
			id := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if id == "" {
				continue
			}
			if known(id) || seen[id] {
				if !seen[id] {
					reused = append(reused, id)
				}
				continue
			}
			_, kids, err := m.get(id)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", errRepUnsupported, err)
			}
			seen[id] = true
			fresh = append(fresh, m.byID[id])
			for i := len(kids) - 1; i >= 0; i-- {
				stack = append(stack, kids[i])
			}
		}
	}
	root := m.nodes[0]
	out := &repObject{Kind: repKindMerkle, Size: size,
		Members: []repMember{{Role: repStored, SHA: root.sha, Size: int64(root.ln)}}}
	out.Recipe = binary.AppendUvarint([]byte{m.tag}, uint64(len(m.root)))
	out.Recipe = append(out.Recipe, m.root...)
	for _, i := range fresh {
		pl, err := m.payload(i)
		if err != nil {
			return nil, err
		}
		if _, err := b.putBlob(pl); err != nil {
			return nil, err
		}
	}
	if direct {
		return out, nil
	}
	if len(m.root) > 64 {
		return nil, fmt.Errorf("%w: native identity of %d bytes", errRepUnsupported, len(m.root))
	}
	section := func(ids func(yield func(string))) (repIndex, []byte, error) {
		pairs := map[string][32]byte{}
		ids(func(id string) { pairs[id] = m.nodes[m.byID[id]].sha })
		recs, n, err := repBuildIndex(len(m.root), pairs)
		if err != nil {
			return repIndex{}, nil, err
		}
		return repIndex{KeyWidth: len(m.root), Count: n, Ref: sha256.Sum256(recs), Owns: true}, recs, nil
	}
	chain := map[[32]byte]repIndex{}
	var newSecs [][]byte
	if len(fresh) > 0 {
		x, recs, err := section(func(y func(string)) {
			for _, i := range fresh {
				y(m.nodes[i].id)
			}
		})
		if err != nil {
			return nil, err
		}
		chain[x.Ref] = x
		newSecs = append(newSecs, recs)
	}
	for _, id := range reused {
		var best []repIndex
		var bestRep [32]byte
		for _, o := range cat.owners(dom, []byte(id)) {
			if o.Target != m.nodes[m.byID[id]].sha {
				continue
			}
			for _, r := range o.Reps {
				s := cat.sections(r)
				if best == nil || len(s) < len(best) || (len(s) == len(best) && bytes.Compare(r[:], bestRep[:]) < 0) {
					best, bestRep = s, r
				}
			}
		}
		if best == nil {
			return nil, fmt.Errorf("%w: reused node %x has no owning representation", errRepUnsupported, id[:min(len(id), 6)])
		}
		for _, x := range best {
			chain[x.Ref] = x
		}
	}
	if len(chain) > merkleMaxSections {
		// Leveled compaction. The largest inherited section is the base and stays;
		// every node it does not cover is rewritten into one delta section. When the
		// base covers less than half of its records of the current tree, everything
		// is rewritten into one full section (major compaction).
		var base repIndex
		for _, x := range chain {
			if x.Count > base.Count || (x.Count == base.Count && bytes.Compare(x.Ref[:], base.Ref[:]) < 0) {
				base = x
			}
		}
		covered := map[string]bool{}
		if cat != nil {
			for _, n := range m.nodes {
				if cat.inSection(dom, []byte(n.id), base.Ref) {
					covered[n.id] = true
				}
			}
		}
		if int64(len(covered))*2 < base.Count {
			x, recs, err := section(func(y func(string)) {
				for _, n := range m.nodes {
					y(n.id)
				}
			})
			if err != nil {
				return nil, err
			}
			chain = map[[32]byte]repIndex{x.Ref: x}
			newSecs = [][]byte{recs}
		} else {
			x, recs, err := section(func(y func(string)) {
				for _, n := range m.nodes {
					if !covered[n.id] {
						y(n.id)
					}
				}
			})
			if err != nil {
				return nil, err
			}
			chain = map[[32]byte]repIndex{base.Ref: base}
			newSecs = nil
			if x.Count > 0 {
				chain[x.Ref] = x
				newSecs = [][]byte{recs}
			}
		}
	}
	for _, x := range chain {
		out.Indexes = append(out.Indexes, x)
	}
	sort.Slice(out.Indexes, func(i, j int) bool { return bytes.Compare(out.Indexes[i].Ref[:], out.Indexes[j].Ref[:]) < 0 })
	for _, recs := range newSecs {
		if _, err := b.putBlob(recs); err != nil {
			return nil, err
		}
	}
	return out, nil
}
