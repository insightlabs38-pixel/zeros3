package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"
	"unicode/utf8"
	"uuid"
)

func ma1335LegacyBuildPruneFrames(vs []historyPruneVersion, target int) ([][]byte, error) {
	var frames [][]byte
	var cur journalPruneHistoryPayload
	size := 0
	flush := func() error {
		if len(cur.Entries) == 0 {
			return nil
		}
		b, err := json.Marshal(cur)
		if err != nil {
			return err
		}
		frames = append(frames, b)
		cur, size = journalPruneHistoryPayload{}, 0
		return nil
	}
	for _, v := range vs {
		n := len(cur.Entries)
		if n == 0 || cur.Entries[n-1].Bucket != v.Bucket || cur.Entries[n-1].Key != v.Key {
			cur.Entries = append(cur.Entries, journalPruneHistoryEntry{Bucket: v.Bucket, Key: v.Key})
			size += len(v.Bucket) + len(v.Key) + 64
			n++
		}
		cur.Entries[n-1].VersionIDs = append(cur.Entries[n-1].VersionIDs, v.VersionID)
		size += len(v.VersionID) + 4
		if size >= target {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return frames, nil
}

func (s *Store) ma1335LegacyApplyHistoryPrune(res *HistoryPruneResult, frameTarget int) error {
	defer s.purgeServingCaches()
	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		shas := make([][32]byte, 0, len(res.Versions))
		for _, v := range res.Versions {
			shas = append(shas, v.manSHA)
		}
		s.ma1335LegacyMarkMemoForget(shas)
	}()
	if len(res.Versions) == 0 {
		res.Applied = true
		return nil
	}
	frames, err := ma1335LegacyBuildPruneFrames(res.Versions, frameTarget)
	if err != nil {
		return err
	}
	fireTestHook(hookPruneBeforeFormat)
	if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
		return fmt.Errorf("upgrading store format: %w", err)
	}
	fireTestHook(hookPruneAfterFormat)
	for _, payload := range frames {
		p, err := ma1335LegacyParsePruneHistoryPayload(payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.ma1335LegacyApplyPruneFrame(res, p, payload); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true
	return nil
}

func (s *Store) ma1335LegacyApplyPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte) error {
	return s.submitSerialMutation(func() error { return s.ma1335LegacyCommitPruneFrame(res, p, payload) })
}

func (s *Store) ma1335LegacyCommitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte) error {
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	apply, removed, err := s.ma1335LegacyPlanHistoryRemoval(p)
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

func ma1335LegacyParsePruneHistoryPayload(payload []byte) (journalPruneHistoryPayload, error) {
	var p journalPruneHistoryPayload
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return p, fmt.Errorf("prune-history: %w", err)
	}
	if dec.More() || len(p.Entries) == 0 {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {
		if e.Bucket == "" || e.Key == "" || !utf8.ValidString(e.Bucket) || !utf8.ValidString(e.Key) || len(e.VersionIDs) == 0 {
			return p, errors.New("prune-history: malformed entry")
		}
		for _, id := range e.VersionIDs {
			if u, err := uuid.Parse(id); err != nil || u.String() != id {
				return p, fmt.Errorf("prune-history: malformed version ID %q", id)
			}
		}
	}
	return p, nil
}

func (s *Store) ma1335LegacyPlanHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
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
		if !ok {
			if old, err = s.ma1335LegacyHistFindCK(ck); err != nil {
				return nil, 0, err
			}
		}
		kept := make([]*historyVersionEntry, 0, len(old))
		var gone [][32]byte
		for _, h := range old {
			if drop[h.versionID] {
				removed++
				gone = append(gone, h.manifestSHA256)
				continue
			}
			kept = append(kept, h)
		}
		if len(kept) != len(old) {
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

func (s *Store) ma1335LegacyHistFindCK(ck string) ([]*historyVersionEntry, error) {
	ns := &s.ns
	if ns.damaged != nil {
		return nil, ns.damaged
	}
	if l, ok := ns.histMut.find(ck); ok {
		return l, nil
	}
	if ns.histFrozen != nil {
		if l, ok := ns.histFrozen.find(ck); ok {
			return l, nil
		}
	}
	payload, ok, err := ns.hist.get(ck)
	if err != nil || !ok {
		return nil, ns.fail(err)
	}
	l, err := ns.hist.g.ma1335LegacyDecodeHistory(payload)
	return l, ns.fail(err)
}

func (g *nsGen) ma1335LegacyDecodeHistory(payload []byte) ([]*historyVersionEntry, error) {
	r := nsReader{b: payload, strs: g.strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, errNSCorrupt
	}
	out := make([]*historyVersionEntry, 0, n)
	var seq uint64
	for range n {
		fl := r.take(1)
		if r.err != nil {
			return nil, r.err
		}
		flags := fl[0]
		v := &historyVersionEntry{}
		seq += r.uv()
		v.seq = seq
		if flags&nsFlagUTC != 0 {
			sec, n := binary.Varint(r.b)
			if n < 1 {
				return nil, errNSCorrupt
			}
			r.b = r.b[n:]
			v.archivedAt = time.Unix(sec, int64(r.uv())).UTC()
		} else if err := v.archivedAt.UnmarshalBinary(r.lenBytes()); err != nil {
			return nil, err
		}
		v.reason = r.ref()
		v.contentType = r.ref()
		copy(v.manifestSHA256[:], r.take(sha256.Size))
		v.size = int64(r.uv())
		v.manifestUUID, v.etag = r.identity(flags)
		switch {
		case flags&nsFlagVersionID == 0:
			v.versionID = v.manifestUUID
		case flags&nsFlagIDUUID != 0:
			if raw := r.take(16); r.err == nil {
				v.versionID = string(nsAppendUUID(nil, raw))
			}
		default:
			v.versionID = string(r.lenBytes())
		}
		if r.err != nil || v.size < 0 {
			return nil, errNSCorrupt
		}
		out = append(out, v)
	}
	if len(r.b) != 0 {
		return nil, errNSCorrupt
	}
	return out, nil
}

func (s *Store) ma1335LegacyMarkMemoForget(shas [][32]byte) {
	for {
		cur := s.markMemo.Load()
		if cur == nil || len(shas) == 0 {
			return
		}
		next := &markMemo{m: make(map[[32]byte]*reachManifest, len(cur.m)), bytes: cur.bytes}
		maps.Copy(next.m, cur.m)
		for _, sha := range shas {
			if v := next.m[sha]; v != nil {
				next.bytes -= markMemoCost(v)
				delete(next.m, sha)
			}
		}
		if s.markMemo.CompareAndSwap(cur, next) {
			return
		}
	}
}
