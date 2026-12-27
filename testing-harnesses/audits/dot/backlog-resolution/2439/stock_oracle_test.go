package main

import (
	"errors"
	"fmt"
	"slices"
)

func (s *Store) stockExpRemove2439(k *rootKind, id string, gens []uint64, all bool, except func(holder string) bool) error {
	again := errors.New("published since")
	for {
		if _, _, err := s.capturedRoots(); err != nil {
			return err
		}
		s.vols.mu.Lock()
		at := s.vols.published
		var held error
		for holder, l := range s.vols.expHeld {
			if except != nil && except(holder) {
				continue
			}
			for _, g := range gens {
				if slices.Contains(l, volKey(id, g)) {
					held = fmt.Errorf("%w: %s is kept by experiment %s; delete or prune that first", errVolumeBusy, volKeyOf(id, g), expShown(holder))
				}
			}
		}
		s.vols.mu.Unlock()
		if held != nil {
			return held
		}
		err := s.removeRootsIf(k, id, gens, all, func() error {
			if s.vols.published != at {
				return again
			}
			return nil
		})
		if err != again {
			return err
		}
	}
}
