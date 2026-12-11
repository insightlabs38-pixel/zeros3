package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

func (s *Store) ma1329ProjectedRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
	type change struct {
		ck   string
		kept []*historyVersionEntry
		gone [][32]byte // manifest digests of the removed rows (DF50 precise purge)
	}
	var changes []change
	pending := map[string][]*historyVersionEntry{} // a frame may name a key twice
	for _, e := range p.Entries {
		drop := make(map[string]bool, len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			drop[id] = true
		}
		ck := nsKey(e.Bucket, e.Key)
		old, ok := pending[ck]
		var kept []*historyVersionEntry
		var gone [][32]byte
		if ok {
			kept, gone = historySplitPruneRows(old, drop)
		} else {
			kept, gone, err = s.historyFindAndSplitPrune(ck, drop)
			if err != nil {
				return nil, 0, err
			}
		}
		if len(gone) != 0 {
			removed += len(gone)
			pending[ck] = kept
			changes = append(changes, change{ck, kept, gone})
		}
	}
	// A digest stays referenced while a kept row or the key's current root names it (a restore re-references
	// a retained row's manifest); a key's rows are its only possible references.
	for i := range changes {
		c := &changes[i]
		live := map[[32]byte]bool{}
		for _, h := range c.kept {
			live[h.manifestSHA256] = true
		}
		if cur, ferr := s.objFindCK(c.ck); ferr != nil {
			live[[32]byte{}] = true // unknown current root: retire nothing by name, purge wholesale
			c.gone = [][32]byte{{}}
		} else if cur != nil {
			live[cur.manifestSHA256] = true
		}
		gone := c.gone[:0]
		for _, sha := range c.gone {
			if !live[sha] || sha == ([32]byte{}) {
				gone = append(gone, sha)
			}
		}
		c.gone = gone
	}
	return func() {
		for _, c := range changes {
			s.histSetCK(c.ck, c.kept)
			for _, sha := range c.gone {
				s.retired.note(sha)
			}
		}
	}, removed, nil
}

func historySplitPruneRows(old []*historyVersionEntry, drop map[string]bool) ([]*historyVersionEntry, [][32]byte) {
	kept := make([]*historyVersionEntry, 0, len(old))
	var gone [][32]byte
	for _, h := range old {
		if drop[h.versionID] {
			gone = append(gone, h.manifestSHA256)
		} else {
			kept = append(kept, h)
		}
	}
	return kept, gone
}

func (s *Store) historyFindAndSplitPrune(ck string, drop map[string]bool) ([]*historyVersionEntry, [][32]byte, error) {
	ns := &s.ns
	if ns.damaged != nil {
		return nil, nil, ns.damaged
	}
	if l, ok := ns.histMut.find(ck); ok {
		k, g := historySplitPruneRows(l, drop)
		return k, g, nil
	}
	if ns.histFrozen != nil {
		if l, ok := ns.histFrozen.find(ck); ok {
			k, g := historySplitPruneRows(l, drop)
			return k, g, nil
		}
	}
	payload, ok, e := ns.hist.get(ck)
	if e != nil || !ok {
		return nil, nil, ns.fail(e)
	}
	cursor, e := newNSHistoryCursor(payload, ns.hist.g.strs)
	if e != nil {
		return nil, nil, ns.fail(e)
	}
	// Missing selected IDs only make the survivor slice grow. Read
	// and validate every original row, including rows not retained.
	kept := make([]*historyVersionEntry, 0, max(0, cursor.total-len(drop)))
	var gone [][32]byte
	for cursor.left != 0 {
		var w nsHistoryWire
		if e := cursor.next(&w); e != nil {
			return nil, nil, ns.fail(e)
		}
		// Compare the same decoded text as historyVersionEntry.versionID.
		// No canonicalization of the caller's ID aliases is introduced.
		id := w.id
		var tmp [36]byte
		if w.binaryID() {
			id = nsAppendUUID(tmp[:0], id)
		}
		if drop[string(id)] {
			var sha [32]byte
			copy(sha[:], w.digest)
			gone = append(gone, sha)
		} else {
			kept = append(kept, w.reify())
		}
	}
	return kept, gone, nil
}

func ma1329WalkEntries(vs []historyPruneVersion, target int, use func(journalPruneHistoryPayload) error) error {
	for start := 0; start < len(vs); {
		// Find the same split and count contiguous key groups.
		end, groups, estimate := start, 0, 0
		for end < len(vs) {
			v := vs[end]
			if end == start || vs[end-1].Bucket != v.Bucket || vs[end-1].Key != v.Key {
				estimate += len(v.Bucket) + len(v.Key) + 64
				groups++
			}
			estimate += len(v.VersionID) + 4
			end++
			if estimate >= target {
				break
			}
		}
		rb := journalPruneHistoryPayload{Entries: make([]journalPruneHistoryEntry, 0, groups)}
		// One backing slice for all groups in this frame, used only through Marshal.
		ids := make([]string, end-start)
		groupStart := start
		for i := start; i <= end; i++ {
			if i < end {
				ids[i-start] = vs[i].VersionID
			}
			if i > start && (i == end || vs[i].Bucket != vs[i-1].Bucket || vs[i].Key != vs[i-1].Key) {
				v := vs[groupStart]
				rb.Entries = append(rb.Entries, journalPruneHistoryEntry{
					Bucket: v.Bucket, Key: v.Key, VersionIDs: ids[groupStart-start : i-start : i-start],
				})
				groupStart = i
			}
		}
		if e := use(rb); e != nil {
			return e
		}
		start = end
	}
	return nil
}

// ma1329VisitOwned hands the consumer owned payload bytes.
func ma1329VisitOwned(vs []historyPruneVersion, target int, use func([]byte) error) error {
	return ma1329WalkEntries(vs, target, func(frame journalPruneHistoryPayload) error {
		b, e := json.Marshal(frame)
		if e != nil {
			return e
		}
		return use(b)
	})
}

// ma1329VisitBorrowed hands the synchronous apply consumer a
// slice valid until use returns. The standard encoder appends one
// newline, which is not part of the existing journal payload.
func ma1329VisitBorrowed(vs []historyPruneVersion, target int, use func(journalPruneHistoryPayload, []byte) error) error {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	return ma1329WalkEntries(vs, target, func(frame journalPruneHistoryPayload) error {
		buffer.Reset()
		if e := encoder.Encode(frame); e != nil {
			return e
		}
		encoded := buffer.Bytes()
		if len(encoded) == 0 || encoded[len(encoded)-1] != '\n' {
			return errors.New("prune-history: encoder did not terminate the frame")
		}
		return use(frame, encoded[:len(encoded)-1:len(encoded)-1])
	})
}

func ma1329ValidateEntries(p journalPruneHistoryPayload) error {
	if len(p.Entries) == 0 {
		return errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {
		if e.Bucket == "" || e.Key == "" || !utf8.ValidString(e.Bucket) || !utf8.ValidString(e.Key) || len(e.VersionIDs) == 0 {
			return errors.New("prune-history: malformed entry")
		}
		for _, id := range e.VersionIDs {
			if _, ok := nsParseUUID(id); !ok {
				return fmt.Errorf("prune-history: malformed version ID %q", id)
			}
		}
	}
	return nil
}

// ma1329ResolveGenerated reuses in-process values if they have the
// same valid form as replay. An invalid generated value goes through the
// normal parser: JSON may normalize legacy non-UTF-8 names or IDs.
func ma1329ResolveGenerated(p journalPruneHistoryPayload, payload []byte) (journalPruneHistoryPayload, error) {
	if e := ma1329ValidateEntries(p); e != nil {
		return parsePruneHistoryPayload(payload)
	}
	return p, nil
}

func (s *Store) ma1329BufferedProjected(res *HistoryPruneResult, frameTarget int) error {
	defer s.purgeServingCaches()
	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		s.markMemoForget(res.Versions)
	}()
	if len(res.Versions) == 0 {
		res.Applied = true
		return nil
	}
	frames, err := buildPruneFrames(res.Versions, frameTarget)
	if err != nil {
		return err
	}
	fireTestHook(hookPruneBeforeFormat)
	if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
		return fmt.Errorf("upgrading store format: %w", err)
	}
	fireTestHook(hookPruneAfterFormat)
	for _, payload := range frames {
		p, err := parsePruneHistoryPayload(payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.submitSerialMutation(func() error { return s.ma1329Commit(res, p, payload, true) }); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true
	return nil
}

func (s *Store) ma1329Commit(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte, project bool) error {
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	prepare := s.planHistoryRemoval
	if project {
		prepare = s.ma1329ProjectedRemoval
	}
	apply, removed, err := prepare(p)
	if err != nil {
		return err
	}
	if _, err := s.appendMutationFrameLocked(recordTypePruneHistory, payload); err != nil {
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

func (s *Store) ma1329Typed(res *HistoryPruneResult, frameTarget int, project bool) error {
	defer s.purgeServingCaches()
	defer func() { s.markMemoForget(res.Versions) }()
	if len(res.Versions) == 0 {
		res.Applied = true
		return nil
	}
	// A frame contains only strings and slices of strings; encoding it
	// needs no user-defined marshaler. Keep only the current wire frame
	// live as the journal commits each of them in the original order.
	started := false
	err := ma1329VisitBorrowed(res.Versions, frameTarget, func(frame journalPruneHistoryPayload, payload []byte) error {
		if !started {
			fireTestHook(hookPruneBeforeFormat)
			if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
				return fmt.Errorf("upgrading store format: %w", err)
			}
			fireTestHook(hookPruneAfterFormat)
			started = true
		}
		p, err := ma1329ResolveGenerated(frame, payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.submitSerialMutation(func() error { return s.ma1329Commit(res, p, payload, project) }); err != nil {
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
