package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"slices"
	"syscall"
	"time"
)

func (s *Store) stockAuthorityRebase2314(ctx context.Context, bucket, key string, apply bool, reserve uint64, maxAmp float64) (report AuthRebaseReport, err error) {
	start := time.Now()
	defer func() { report.Elapsed = time.Since(start) }()
	if bucket == "" || key == "" {
		return report, errors.New("authority rebase requires an exact bucket and key")
	}
	rr, err := s.reachabilityScanOpts(reachOpts{dependencies: true})
	if err != nil {
		return report, err
	}
	if !rr.OK() {
		return report, errors.New("authority rebase needs a verified live set")
	}
	if rr.directChunks == nil {
		return report, nil
	}
	manifests := map[[32]byte]manifestV1{}
	err = s.eachLiveManifest(func(b, k string) bool { return b == bucket && k == key }, func(lm liveMan) error {
		if sha, err := decodeHexSHA256(lm.man.ObjectSHA256); err == nil {
			manifests[sha] = lm.man
		}
		return nil
	})
	if err != nil || len(manifests) < 2 {
		return report, err
	}
	records := make(map[[32]byte]*authRecord, len(rr.AuthLive))
	children := map[[32]byte][][32]byte{}
	componentRefs := make(map[[32]byte]int)
	for _, id := range rr.AuthLive {
		sha, _ := decodeHexSHA256(id)
		rec, err := s.authLoad(sha)
		if err != nil {
			return report, err
		}
		if rec == nil {
			return report, errAuthMissing
		}
		records[sha] = rec
		for _, base := range rec.Bases {
			children[base.SHA] = append(children[base.SHA], sha)
		}
		refs, err := s.authRecordChunks(rec)
		if err != nil {
			return report, err
		}
		seen := make(map[[32]byte]bool, len(refs))
		for _, c := range refs {
			sum, err := decodeHexSHA256(c.SHA256)
			if err != nil {
				return report, err
			}
			if !seen[sum] {
				seen[sum] = true
				componentRefs[sum]++
			}
		}
	}
	const maxObject, maxTargets, maxAnchors, maxStaging = 32 << 20, 8, 4, 16 << 20
	anchors := make([][32]byte, 0, len(manifests))
	for sha, m := range manifests {
		if r := records[sha]; m.TotalLength > 0 && m.TotalLength <= maxObject && (r == nil || len(r.Bases) == 0) {
			anchors = append(anchors, sha)
		}
	}
	slices.SortFunc(anchors, func(a, b [32]byte) int {
		return cmp.Or(manifests[b].CreatedAt.Compare(manifests[a].CreatedAt), bytes.Compare(a[:], b[:]))
	})
	anchors = anchors[:min(maxAnchors, len(anchors))]
	if len(anchors) == 0 {
		return report, nil
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(s.root, &fs); err != nil {
		return report, err
	}
	block := int64(fs.Bsize)
	if block <= 0 {
		return report, errors.New("authority rebase cannot determine filesystem allocation unit")
	}
	round := func(n int64) int64 { return (n + block - 1) / block * block }
	packs := s.packSnap()
	var locs [4]packLoc
	var bestTargets []authRebaseTarget
	var bestPin *authRecord
	var bestSaving int64
	for _, id := range rr.AuthLive {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		base, _ := decodeHexSHA256(id)
		dependents := children[base]
		if rr.authRoots[base] || records[base].Form != authFormPin || len(dependents) == 0 || len(dependents) > maxTargets {
			continue
		}
		ok := true
		for _, sha := range dependents {
			m, inScope := manifests[sha]
			r := records[sha]
			if !inScope || m.TotalLength > maxObject || !rr.authRoots[sha] || len(children[sha]) != 0 || r.Form != authFormDelta || len(r.Bases) != 1 {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}

		// Only charge exclusive dependency components. Every other verified
		// live body, even outside the requested key, can share the old pin.
		exclusive := make(map[[32]byte]bool)
		for _, p := range records[base].Pieces {
			if !rr.directChunks.has(p.SHA) && componentRefs[p.SHA] == 1 {
				exclusive[p.SHA] = true
			}
		}
		if len(exclusive) == 0 {
			continue
		}
		for _, anchor := range anchors {
			if err := ctx.Err(); err != nil {
				return report, err
			}
			anchorMan := manifests[anchor]
			source, err := s.manifestBytes(anchorMan)
			if err != nil {
				return report, err
			}
			index, err := dwDcoreBuildIndex([][]byte{source}, dwDcoreDefaultParams())
			if err != nil {
				return report, err
			}
			r := AuthRebaseReport{Base: id, Anchor: hex.EncodeToString(anchor[:]), Targets: len(dependents)}
			var pin *authRecord
			if records[anchor] == nil {
				pin, err = authPinFor(&authObj{sha: anchor, man: anchorMan})
				if err != nil {
					return report, err
				}
				raw, err := pin.marshal()
				if err != nil {
					return report, err
				}
				r.StagingBytes += round(int64(len(raw)))
			}
			r.AddedBytes = r.StagingBytes
			newPieces := map[[32]byte]bool{}
			var targets []authRebaseTarget
			for _, sha := range dependents {
				if err := ctx.Err(); err != nil {
					return report, err
				}
				old := records[sha]
				body, err := s.manifestBytes(manifests[sha])
				if err != nil {
					return report, err
				}
				blob, refs, err := xdEncodeOpsSum([]xdSrc{{anchor, source}}, xdFromDw(index.Match(body)), body, sha, (AuthPolicy{}).norm().FrameSpan)
				if err != nil {
					return report, err
				}
				if len(refs) != 1 {
					break
				}
				rec := &authRecord{SHA: sha, Gen: old.Gen + 1, Size: old.Size, Form: authFormDelta, Depth: 1, Sketch: old.Sketch, Bases: refs}
				off := 0
				for _, end := range authPieceEnds(blob) {
					p := authPiece{sha256.Sum256(blob[off:end]), int64(end - off)}
					rec.Pieces = append(rec.Pieces, p)
					if !newPieces[p.SHA] && !rr.tbl.has(p.SHA) {
						r.StagingBytes += round(p.Len)
						r.AddedBytes += round(p.Len)
					}
					newPieces[p.SHA] = true
					off = end
				}
				data, err := rec.marshal()
				if err != nil {
					return report, err
				}
				r.StagingBytes += round(int64(len(data)))
				r.AddedBytes += max(0, round(int64(len(data)))-s.authRecordBytes(sha))
				if r.StagingBytes > maxStaging {
					break
				}
				targets = append(targets, authRebaseTarget{rec, blob})
			}
			if len(targets) != len(dependents) {
				continue
			}
			r.FreedRecordBytes = s.authRecordBytes(base)
			touchedPacks := map[int32]bool{}
			for sha := range exclusive {
				if newPieces[sha] {
					continue
				}
				n, err := fileSizeOrZero(s.chunkPath(sha))
				if err != nil {
					return report, err
				}
				r.FreedRecordBytes += n
				for _, l := range packs.appendLocs(locs[:0], sha) {
					extent := int64(l.stored) + packs.locEntry(sha, l).recHdr()
					if !packs.packs[l.pack].open {
						extent += packIndexEntrySize
					}
					r.FreedRecordBytes += extent
					if l.tier == tierHot {
						r.FreedHotPackBytes += extent
					}
					touchedPacks[l.pack] = true
				}
			}
			for pack := range touchedPacks {
				info, err := os.Stat(packs.packs[pack].path)
				if err != nil {
					return report, err
				}
				r.RepackBytes += info.Size()
			}
			// Price staging and potentially rewriting a touched pack at the
			// same byte-equivalent weight as the archive optimizer.
			r.TransitionCost = int64(float64(r.StagingBytes+r.RepackBytes) * (OptimizePolicy{}).norm().MigrationWeight)
			saving := r.FreedRecordBytes - r.AddedBytes - r.TransitionCost
			if saving <= bestSaving {
				continue
			}
			report = r
			bestTargets, bestPin = targets, pin
			bestSaving = saving
		}
	}
	if apply && len(bestTargets) > 0 {
		err = s.applyAuthorityRebase(ctx, &report, bestTargets, bestPin, manifests, reserve, maxAmp)
	}
	return report, err
}
