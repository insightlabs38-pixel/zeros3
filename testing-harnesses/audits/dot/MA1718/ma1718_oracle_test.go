package main

func (s *Store) ma1718Incumbent(f *reconFamily, order [][32]byte) (now, planned float64) {
	st := s.packSnap()
	type win struct {
		pack int64
		w    int64
	}
	cur := map[[32]byte][2]int64{} // pack, offset
	for sha := range f.pieces {
		if loc, ok := st.lookup(sha); ok {
			cur[sha] = [2]int64{int64(loc.pack), int64(loc.off)}
		}
	}
	plan := map[[32]byte][2]int64{}
	// Planned packs get negative numbers so they never alias a current pack.
	var vpack, voff, vlog int64 = 0, 0, defaultPackTargetBytes
	for _, sha := range order {
		loc, ok := st.lookup(sha)
		if !ok {
			continue
		}
		if vlog >= defaultPackTargetBytes {
			vpack, voff, vlog = vpack-1, packHeaderSize, 0
		}
		plan[sha] = [2]int64{vpack, voff + packRecordHeaderSize}
		voff += packRecordHeaderSize + int64(loc.stored)
		vlog += int64(loc.logical) + packRecordHeaderSize
	}
	count := func(where map[[32]byte][2]int64, got [][32]byte) int {
		ws := map[win]bool{}
		for _, sha := range got {
			p, ok := where[sha]
			if !ok {
				continue
			}
			loc, _ := st.lookup(sha)
			for w := (p[1] - packRecordHeaderSize) >> reconWindow; w <= (p[1]+int64(loc.stored)-1)>>reconWindow; w++ {
				ws[win{p[0], w}] = true
			}
		}
		return len(ws)
	}
	var a, b int
	for _, got := range f.probes {
		a += count(cur, got)
		b += count(plan, got)
	}
	if len(f.probes) == 0 {
		return 0, 0
	}
	return float64(a) / float64(len(f.probes)), float64(b) / float64(len(f.probes))
}
