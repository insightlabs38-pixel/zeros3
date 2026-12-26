package main

import (
	"bytes"
	"errors"
	"io"
	"syscall"
)

func (m *authMigrator) stockPlanRepGroupsUnion1840(kinds map[int]repKind, count map[repKind]int) error {
	groups := map[repKind][]int{}
	for i := range m.order {
		if kind, ok := kinds[i]; ok && count[kind] >= m.pol.MinRepGroup {
			groups[kind] = append(groups[kind], i)
		}
	}
	cache := m.pol.cache
	for kind, members := range groups {
		if cache != nil && cache.repAbort[kind] {
			continue
		}
		allCDCRefs := m.groupCDCRefs(members)
		cdc := m.groupReclaimable(members, allCDCRefs)
		// reference to beat: CDC reclaimable, or the delta plan's cost when known
		bound := cdc
		// The delta plan's cost for this group: each member with a delta pays its
		// added bytes; a member without one stays CDC and keeps its chunks.
		var deltaCost, deltaRatio int64
		deltaRatio = -1
		if cache != nil && len(cache.deltaAdd) > 0 {
			var keep []int
			for _, i := range members {
				if a, ok := cache.deltaAdd[m.order[i].sha]; ok {
					deltaCost += a
				} else {
					keep = append(keep, i)
				}
			}
			deltaCost += m.groupChunkBytes(keep)
			if deltaCost < bound {
				bound = deltaCost
			}
			deltaRatio = deltaCost
		}
		if all := m.groupChunkBytes(members); m.pol.RepSkipIfDeltaAtMost > 0 && deltaRatio >= 0 && all > 0 && float64(deltaRatio) <= m.pol.RepSkipIfDeltaAtMost*float64(all) {
			if cache != nil {
				cache.repAbort[kind] = true
				cache.rejected += len(members)
			}
			continue
		}
		bound = int64(float64(bound) * (1 - m.pol.MinSaving))
		seen := map[[32]byte]bool{}
		var union int64
		var built []int
		abandoned := false
		for k, i := range members {
			if err := m.ctx.Err(); err != nil {
				return err
			}
			var rc *authRepCand
			if cache != nil {
				rc = cache.repC[m.order[i].sha]
			}
			if rc == nil {
				if err := m.s.checkAuthDiskReserve(m.pol.ReserveFreeBytes, 0, 0); err != nil {
					return err
				}
				var src io.ReaderAt
				if man := m.order[i].man; man.TotalLength <= authWindowMin {
					if b, err := m.source(man); err == nil {
						src = bytes.NewReader(b)
					}
				}
				var mem map[[32]byte][]byte
				if m.dryRep {
					mem = map[[32]byte][]byte{}
				}
				root, _, err := m.s.repConstructMem(m.order[i].man, src, func() bool { return m.ctx.Err() == nil }, m.pol.ReserveFreeBytes, true, mem)
				if errors.Is(err, syscall.ENOSPC) {
					return err
				}
				if spaceErr := m.s.checkAuthDiskReserve(m.pol.ReserveFreeBytes, 0, 0); spaceErr != nil {
					return spaceErr
				}
				if err != nil {
					continue
				}
				cl, err := m.s.repClosureMem(root, mem)
				if err != nil {
					continue
				}
				// a planning build prices the components it did not stage exactly as the pack writer would
				for sum, d := range mem {
					if _, ok := m.phys[sum]; !ok {
						if _, err := m.s.casStat(sum); err != nil {
							m.phys[sum] = authStagedChunkPrice(d, m.pol.PriceCurrentStorage)
						}
					}
				}
				rc = &authRepCand{kind: kind, root: root, chunks: cl.chunks, lazy: mem != nil}
				if kind == repKindConcat {
					rc.csegs = m.s.concatCodecSegs(root, mem)
				}
				rc2 := *rc
				if cache != nil {
					cache.repC[m.order[i].sha] = &rc2
				}
			} else {
				c2 := *rc
				rc = &c2
				rc.marginal, rc.accepted = 0, false
			}
			for _, c := range rc.chunks {
				sum, _ := decodeHexSHA256(c.SHA256)
				if seen[sum] {
					continue
				}
				seen[sum] = true
				if m.refs[sum] <= allCDCRefs[sum] {
					rc.marginal += m.s.physChunk(sum, c.Length, m.phys, m.pol.PriceCurrentStorage)
				}
			}
			union += rc.marginal
			m.repC[i] = rc
			built = append(built, i)
			// Progressive abandonment only for large groups: in a history each later revision usually
			// adds far less than the first ones (F-Droid classes2.dex: 5.7, 4.7, 0.3, 5.4, 4.4, 1.0 MB),
			// so projecting the current marginal onto the rest rejected a group whose union wins.
			if len(members) > authRepAbandonMin && len(built) >= m.pol.MinRepGroup && k+1 < len(members) {
				rest := int64(len(members) - k - 1)
				proj := union + rest*rc.marginal/2 + 160*int64(len(members))
				if proj > bound {
					abandoned = true
					if cache != nil {
						cache.repAbort[kind] = true
						cache.rejected += len(members) - len(built)
					}
					break
				}
			}
		}
		abandoned = abandoned || len(built) < m.pol.MinRepGroup
		against := "cdc"
		if deltaRatio >= 0 && deltaCost < cdc {
			against = "delta plan"
		}
		if !abandoned {
			builtCDCRefs := m.groupCDCRefs(built)
			builtBound := int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))
			bound = min(bound, builtBound)
			var err error
			union, err = m.priceRepGroup(built, builtCDCRefs)
			if err != nil {
				return err
			}
		}
		info := &AuthGroup{Kind: repKindName(kind), Members: len(members), AddedBytes: union, Against: against,
			Required: m.pol.MinSaving, Admitted: !abandoned && union <= bound, Abandoned: abandoned}
		if info.CDCBytes = cdc; !abandoned {
			info.CDCBytes = m.groupReclaimable(built, m.groupCDCRefs(built))
			info.Members = len(built)
		}
		if ref := float64(info.CDCBytes); against == "delta plan" {
			info.Saving = 1 - float64(union)/float64(max(deltaCost, 1))
		} else if ref > 0 {
			info.Saving = 1 - float64(union)/ref
		}
		for _, i := range members {
			m.groups[i] = info
		}
		if abandoned || union > bound {
			for _, i := range members {
				delete(m.repC, i)
			}
			if cache != nil {
				cache.repAbort[kind] = true
			}
			continue
		}
		for _, i := range members {
			if m.repC[i] != nil {
				m.repC[i].accepted = true
			}
		}
	}
	return m.ctx.Err()
}
