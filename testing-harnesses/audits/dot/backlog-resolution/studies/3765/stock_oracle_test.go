package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
)

func scanJournalGroupsGrow3765(f io.ReaderAt, start, end int64, seq uint64, keep bool, apply func(journalRecord) error) (journalScan, journalGroupPos, error, error) {
	pos, err := journalGroupStart(f, start, seq)
	sc := journalScan{Size: end, LastStart: -1}
	if err != nil || pos.end > end {
		return sc, pos, nil, cmp.Or(err, errors.New("journal: grouped range ends before its start"))
	}
	var applyErr error
	var group []byte
	r := newSectionReader(f, pos.end, end-pos.end, journalReadBuffer)
	for pos.end < end {
		h, err := r.Peek(journalGroupBegin)
		if err != nil && err != io.EOF {
			return sc, pos, applyErr, err
		}
		if len(h) < journalGroupBegin {
			break
		}
		size, count, ok := journalGroupGeometry(h, pos)
		if !ok || int64(size) > end-pos.end {
			break
		}
		if cap(group) < size {
			group = make([]byte, 0, max(size, min(maxJournalGroup, cap(group)+cap(group)/2)))
		}
		group = group[:size]
		if _, err := io.ReadFull(r, group); err != nil {
			return sc, pos, applyErr, err
		}
		next, ok := journalCheckGroup(group, pos, count)
		if !ok {
			if typ, unknown := journalGroupUnknownType(group, pos, count); unknown {
				sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
				sc.Damage = &journalDamage{Offset: pos.end, Size: end, Seq: pos.sequence + 1, Cause: journalCauseBadType,
					Detail:     fmt.Sprintf("journal: sealed group beginning at %d holds unknown record type %d", pos.end, typ),
					CorrectLen: -1, LaterValid: -1, Probe: "complete"}
				return sc, pos, applyErr, nil
			}
			if _, sealed := journalGroupSealed(group, pos, count); sealed {
				// DF73: any other frame a sealed group cannot hold (a frame
				// version or flags this build does not know) was also written
				// whole: refuse it, never cut it as an interrupted group.
				sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
				sc.Damage = &journalDamage{Offset: pos.end, Size: end, Seq: pos.sequence + 1, Cause: "invalid-sealed-group",
					Detail:     fmt.Sprintf("journal: sealed group beginning at %d holds a frame this build cannot read", pos.end),
					CorrectLen: -1, LaterValid: -1, Probe: "complete"}
				return sc, pos, applyErr, nil
			}
			break
		}
		if apply != nil && applyErr == nil {
			journalGroupFrames(group[journalGroupBegin:size-journalGroupFooter], pos.sequence+1, count, func(rec journalRecord) {
				if applyErr == nil {
					if keep {
						rec.payload = bytes.Clone(rec.payload)
					}
					applyErr = apply(rec)
				}
			})
		}
		sc.Frames += count
		sc.LastStart = pos.end
		pos = next
	}
	sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
	if pos.end < end {
		sc.Damage, err = journalGroupDamage(f, pos, end)
	}
	return sc, pos, applyErr, err
}
