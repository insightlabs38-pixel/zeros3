//go:build df33bench && df36bench && df42bench

package main

// Candidate-only: the compiled program cache's counters for the attribution rows.
func init() { df42Stats = func(s *Store) any { return s.xdprogs.stats() } }
