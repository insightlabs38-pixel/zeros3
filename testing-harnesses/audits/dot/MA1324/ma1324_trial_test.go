package main

import "fmt"

func (s *Store) ma1324CommitPruneFrame(res *HistoryPruneResult, p journalPruneHistoryPayload, payload []byte) error {
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	apply, removed, err := s.ma1323PlanHistoryRemoval(p)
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

func (s *Store) ma1324Apply(res *HistoryPruneResult, frameTarget int) error {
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
		if err := s.submitSerialMutation(func() error { return s.ma1324CommitPruneFrame(res, p, payload) }); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true
	return nil
}
