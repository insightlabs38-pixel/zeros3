package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
)

func (s *Store) stockDiscover1498(ctx context.Context, bucket string, damage map[string]bool, limit int) (authorityRepairDiscovery, error) {
	var out authorityRepairDiscovery
	if !s.authMay() {
		return out, nil
	}
	if limit <= 0 {
		return out, errAuthorityRepairDiscoveryLimit
	}
	nodes := make(map[[32]byte]authorityRepairNode)
	active := make(map[[32]byte]bool)
	var scan func([32]byte, int) authorityRepairNode
	scan = func(id [32]byte, depth int) (node authorityRepairNode) {
		if err := ctx.Err(); err != nil {
			return authorityRepairNode{err: err}
		}
		if depth > authHardDepth+1 || active[id] {
			return authorityRepairNode{err: fmt.Errorf("%w: authority repair graph at %x", errAuthCorrupt, id[:6])}
		}
		if node, ok := nodes[id]; ok {
			return node
		}
		if out.roots+out.records >= limit {
			return authorityRepairNode{err: errAuthorityRepairDiscoveryLimit}
		}
		out.records++
		active[id] = true
		defer func() {
			delete(active, id)
			nodes[id] = node
		}()
		record, err := s.authLoad(id)
		node.err = err
		if err != nil || record == nil {
			return node
		}
		node.generation, node.size, node.depth, node.present = record.Gen, record.Size, record.Depth, true
		var chunks []chunkRef
		if record.Form == authFormRep {
			var cl *repClosure
			cl, node.err = s.repClosureOf(record.Root)
			if node.err == nil {
				node.err = authRepBasesMatch(record, cl)
				chunks = cl.chunks
			}
			// If a required representation record is unreadable, the DAG can
			// no longer identify all exact physical digests. The already
			// verified outer record can still name a safe logical repair.
			if node.err != nil {
				node.metadata, node.err = true, nil
			}
		} else {
			chunks, node.err = s.authRecordChunks(record)
		}
		if node.err != nil {
			return node
		}
		out.components += len(chunks)
		for _, chunk := range chunks {
			node.direct = node.direct || damage[chunk.SHA256]
		}
		node.affected = node.direct || node.metadata
		maxDepth := byte(0)
		for _, base := range record.Bases {
			out.edges++
			ancestor := scan(base.SHA, depth+1)
			if ancestor.err != nil {
				node.err = ancestor.err
				return node
			}
			if !ancestor.present {
				node.metadata, node.affected = true, true
				continue
			}
			if ancestor.size != base.Size {
				node.err = fmt.Errorf("%w: repair ancestor %x does not match the dependency", errAuthMismatch, base.SHA[:6])
				return node
			}
			maxDepth = max(maxDepth, ancestor.depth)
			node.affected = node.affected || ancestor.affected
			node.metadata = node.metadata || ancestor.metadata
		}
		if len(record.Bases) > 0 && record.Depth <= maxDepth ||
			len(record.Bases) == 0 && (record.Form == authFormDelta || record.Depth != 0) {
			node.err = fmt.Errorf("%w: inconsistent authority depth at %x", errAuthCorrupt, id[:6])
		}
		return node
	}
	err := s.eachLiveManifest(func(b, _ string) bool { return bucket == "" || b == bucket }, func(lm liveMan) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if out.roots+out.records >= limit {
			return errAuthorityRepairDiscoveryLimit
		}
		out.roots++
		id, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return err
		}
		node := scan(id, 1)
		if node.err != nil {
			return node.err
		}
		if !node.affected {
			return nil
		}
		if lm.man.TotalLength != node.size {
			return fmt.Errorf("%w: repair manifest for %x has the wrong length", errAuthMismatch, id[:6])
		}
		out.candidates = append(out.candidates, authorityRepairCandidate{
			bucket: lm.bucket, key: lm.key, manifest: lm.man.ManifestUUID, identity: id, manifestSHA: lm.hash, size: node.size,
			generation: node.generation, depth: node.depth, ownsDamage: node.direct, metadataFault: node.metadata,
		})
		return nil
	})
	if err != nil {
		out.candidates = nil
		return out, err
	}
	// Bases first allows a restored shared source to heal its dependents
	// without publishing replacements for already exact bodies.
	slices.SortStableFunc(out.candidates, func(a, b authorityRepairCandidate) int {
		return cmp.Compare(a.depth, b.depth)
	})
	return out, nil
}
