package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"syscall"
)

func (j *Journal) ma1322AppendFrames(recs []journalFrameIn, commit txnCommitFunc, scratch *[]byte) (uint64, error) {
	total := 0
	for _, r := range recs {
		if len(r.payload) > maxJournalPayload {
			return 0, fmt.Errorf("journal: payload of %d bytes exceeds max %d", len(r.payload), maxJournalPayload)
		}
		total += journalHeaderSize + len(r.payload) + 4
	}
	j.mu.Lock()
	defer j.mu.Unlock()

	if j.poisoned != nil {
		return 0, fmt.Errorf("journal: poisoned by a prior durability failure, refusing further mutations until the store is reopened: %w", j.poisoned)
	}

	first := j.nextSeq
	head, foot := 0, 0
	if j.group != nil {
		head, foot = journalGroupBegin, journalGroupFooter
		if len(recs) == 0 || len(recs) > maxJournalGroupN || total > maxJournalGroup-head-foot ||
			j.group.number == math.MaxUint64 || j.group.sequence >= math.MaxUint64-uint64(len(recs)) {
			return 0, errors.New("journal: grouped append exceeds its bounds")
		}
	}
	var frames []byte
	if j.group != nil && cap(j.groupBuffer) >= total+head+foot {
		frames = j.groupBuffer[:head]
	} else if j.group == nil && commit == nil && total <= 512<<10 {
		if cap(*scratch) < total {
			*scratch = make([]byte, 0, total)
		}
		frames = (*scratch)[:0]
	} else {
		frames = make([]byte, head, total+head+foot)
	}
	lastStart, lastCRC := 0, uint32(0)
	for i, r := range recs {
		start := len(frames)
		lastStart = start
		var header [journalHeaderSize]byte
		copy(header[0:4], journalMagic)
		binary.BigEndian.PutUint16(header[4:6], journalFrameVersion)
		header[6] = r.recType
		header[7] = 0
		binary.BigEndian.PutUint64(header[8:16], first+uint64(i))
		binary.BigEndian.PutUint32(header[16:20], uint32(len(r.payload)))
		frames = append(frames, header[:]...)
		frames = append(frames, r.payload...)
		crc := crc32.Checksum(frames[start:], castagnoliTable)
		frames = binary.BigEndian.AppendUint32(frames, crc)
		lastCRC = crc
	}

	var next journalGroupPos
	if j.group != nil {
		frames, next = journalSealGroup(frames, *j.group, len(recs))
		if cap(frames) <= 256<<10 {
			j.groupBuffer = frames[:0]
		}
	}
	if commit != nil {
		return j.publishUnit(recs, frames, first, lastStart, lastCRC, next, commit)
	}
	if n, err := j.writeFrames(frames); err != nil {
		// The caller gets the rollback's outcome too: whether the journal on
		// disk still ends at the last acknowledged frame decides what the next
		// open finds.
		rerr, clean := j.rollback(fmt.Errorf("journal: write failed: %w", err), n)
		// Out of space is transient: once the cut is durable the file ends at
		// the last acknowledged frame and the cursor already points there, so
		// a later append (after a delete or collection freed blocks) may
		// proceed. Any other write error, and any sync error, poisons.
		if !clean || !errors.Is(err, syscall.ENOSPC) && !errors.Is(err, syscall.EDQUOT) {
			j.poisoned = rerr
		}
		return 0, rerr
	}
	fireTestHook(hookAfterJournalWriteBeforeSync)
	if err := j.syncFile(); err != nil {
		j.poisoned, _ = j.rollback(fmt.Errorf("journal: sync failed: %w", err), len(frames))
		return 0, j.poisoned
	}
	// The frames are durable: advance the cursor before anything else can run
	// (a panic in the hook below must not leave the cursor behind durable
	// bytes, or the next append would overwrite them).
	j.lastFrameOff = j.writeOffset + int64(lastStart)
	j.writeOffset += int64(len(frames))
	j.nextSeq = first + uint64(len(recs))
	j.lastCRC = lastCRC
	if j.group != nil {
		*j.group = next
	}
	if err := j.advanceWatermark(); err != nil {
		return 0, err
	}
	fireTestHook(hookAfterJournalSync)
	return first, nil
}

func (s *Store) ma1322CommitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte, scratch *[]byte) error {
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	apply, removed, err := s.planHistoryRemoval(p)
	if err != nil {
		return err
	}
	_, err = func() (uint64, error) {
		s.mu.Unlock()
		defer s.mu.Lock()
		return s.journal.ma1322AppendFrames([]journalFrameIn{{recType: recordTypePruneHistory, payload: payload}}, nil, scratch)
	}()
	if err != nil {
		return err
	}
	apply()
	res.VersionsPruned += removed
	// DF41: a prune removes dependents; the family's plan may now be held back by nothing.
	if q := s.optQ.Load(); q != nil && removed > 0 {
		for _, e := range p.Entries {
			q.note(nsKey(e.Bucket, e.Key), 0)
		}
	}
	return nil
}

func (s *Store) ma1322Apply(res *HistoryPruneResult, frameTarget int) error {
	defer s.purgeServingCaches()
	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		shas := make([][32]byte, 0, len(res.Versions))
		for _, v := range res.Versions {
			shas = append(shas, v.manSHA)
		}
		s.markMemoForget(shas)
	}()
	if len(res.Versions) == 0 {
		res.Applied = true
		return nil
	}
	// A frame contains only strings and slices of strings; encoding it
	// needs no user-defined marshaler. Keep only the current wire frame
	// live as the journal commits each of them in the original order.
	started := false
	var scratch []byte
	err := visitPruneFramesBorrowed(res.Versions, frameTarget, func(payload []byte) error {
		if !started {
			fireTestHook(hookPruneBeforeFormat)
			if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
				return fmt.Errorf("upgrading store format: %w", err)
			}
			fireTestHook(hookPruneAfterFormat)
			started = true
		}
		p, err := parsePruneHistoryPayload(payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.submitSerialMutation(func() error { return s.ma1322CommitPruneFrame(res, p, payload, &scratch) }); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
		return nil
	})
	if err != nil {
		return err
	}
	res.Applied = true
	return nil
}
