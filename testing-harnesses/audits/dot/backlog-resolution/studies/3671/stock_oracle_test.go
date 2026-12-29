package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
)

func (s *Store) planChangesStock3671(c *CaptureResult, now, base *captureSide, needs []changesNeed) (*changesPlan, error) {
	p := &changesPlan{raw: map[[32]byte][]byte{}, seen: map[[32]byte]bool{}, place: map[[32]byte]string{}, doc: changesDoc{Format: changesFormat, Version: changesVersion, Record: c.CaptureRecord,
		Commit: c.Commitment, Needs: []changesNeed{}, Snapshots: []changesSnapshot{}}}
	if base != nil {
		p.doc.Base = base.name
	}
	add := func(l []bundleChunkDesc, nodes map[[32]byte]bool) {
		for _, x := range l {
			if nodes[x.sha] {
				if !p.seen[x.sha] {
					p.seen[x.sha] = true
					p.meta = append(p.meta, archiveRec{sum: x.sha, n: x.length, kind: archNode})
				}
			} else {
				p.chunk(x.sha, x.length)
			}
		}
	}
	for i := range now.members {
		m := &now.members[i]
		p.member = i
		b := -1
		if base != nil {
			if b = base.at(m.Name); b >= 0 && base.members[b].Kind != m.Kind {
				b = -1
			}
		}
		if b >= 0 {
			k := slices.IndexFunc(needs, func(n changesNeed) bool { return n.Member == m.Name })
			p.doc.Needs = append(p.doc.Needs, needs[k])
		}
		var err error
		switch m.Kind {
		case "volume":
			var old *VolumeRoot
			if b >= 0 {
				old = base.hold.vols[volKey(base.members[b].ID, base.members[b].Generation)].root
			}
			var l []bundleChunkDesc
			nodes := map[[32]byte]bool{}
			if l, err = s.volNeedsOf(now.hold.vols[volKey(m.ID, m.Generation)].root, old, nodes); err == nil {
				add(l, nodes)
			}
			if err == nil && old != nil {
				err = p.volume(s, base.hold.vols[volKey(base.members[b].ID, base.members[b].Generation)], now.hold.vols[volKey(m.ID, m.Generation)])
			}
		case "tree":
			var old *FileTreeRoot
			if b >= 0 {
				old = base.hold.trees[volKey(base.members[b].ID, base.members[b].Generation)].root
			}
			var l []bundleChunkDesc
			nodes := map[[32]byte]bool{}
			if l, err = s.ftNeedsOf(now.hold.trees[volKey(m.ID, m.Generation)].root, old, nodes); err == nil {
				add(l, nodes)
			}
			if err == nil && old != nil {
				err = p.tree(s, base.hold.trees[volKey(base.members[b].ID, base.members[b].Generation)], now.hold.trees[volKey(m.ID, m.Generation)])
			}
		default:
			var old []snapshotEntryV1
			if b >= 0 {
				old = base.rows(b)
			}
			err = p.snapshot(s, m, old, now.rows(i), b >= 0)
		}
		if err != nil {
			return nil, fmt.Errorf("member %s: %w", m.Name, err)
		}
	}
	p.order()
	// The record, whole, and the roots with their history.
	rec, err := s.FileTreeRootAt(c.Series, c.Generation)
	if err != nil {
		return nil, err
	}
	nodes := map[[32]byte]bool{}
	l, err := s.ftNeedsOf(rec, nil, nodes)
	if err != nil {
		return nil, err
	}
	add(l, nodes)
	left := changesRootsMax
	roots := append(slices.Clone(now.members), CaptureMember{Kind: "tree", ID: c.Series, Generation: c.Generation})
	for i := range roots {
		k := roots[i].rootKind()
		if k == nil {
			continue
		}
		gens, err := s.rootGenerations(k, roots[i].ID)
		if err != nil {
			return nil, err
		}
		for _, g := range slices.Backward(gens) {
			if g > roots[i].Generation || g < roots[i].Generation && left <= 0 {
				continue
			}
			r, err := s.typedRoot(k, roots[i].ID, g)
			if errors.Is(err, k.none) && g < roots[i].Generation {
				continue
			} else if err != nil {
				return nil, err
			}
			p.record(map[*rootKind]uint8{volumeKind: archVolumeRoot, fileTreeKind: archTreeRoot}[k], sha256.Sum256(r.raw()), r.raw())
			left -= len(r.raw())
		}
	}
	return p, nil
}
