package main

func lr69PlanReference(c *repCLCtx, slots, blobSlots []repCLSlot, ilCount int) *repCLDirLife {
	if len(slots) < 4096 {
		return nil
	}
	var phase [repCLNumTables][repCLNumStreams]uint16
	var tick uint16
	for _, g := range []struct {
		stream uint8
		tables []int
	}{
		{repCLStG0a, repCLstageG0a}, {repCLStG0b, repCLstageG0b},
	} {
		for _, t := range g.tables {
			tick++
			phase[t][g.stream] = tick
		}
	}
	tick++
	blob := tick
	tick++
	g1 := tick
	for _, t := range repCLstageG2 {
		tick++
		phase[t][repCLStG2] = tick
	}
	tick++
	rp := tick
	tick++
	il := tick
	p := &repCLDirLife{row: make(map[[2]int]uint16), alias: make(map[uint64]uint16)}
	record := func(s *repCLSlot, n uint16, all bool) bool {
		switch s.Sp {
		case repCLSpLayout:
			return true
		case repCLSpStr:
			p.heap[0] = max(p.heap[0], n)
		case repCLSpGuid:
			p.heap[1] = max(p.heap[1], n)
		case repCLSpUS:
			p.heap[2] = max(p.heap[2], n)
		case repCLSpBlob:
			if all {
				p.all = max(p.all, n)
			} else {
				p.pre = max(p.pre, n)
			}
		case repCLSpRow:
			key := [2]int{int(s.Set), int(s.Self)}
			p.row[key] = max(p.row[key], n)
		default:
			return false
		}
		return true
	}
	// The plan is conservative for self-delta slots, which may not be
	// consumed. Membership is never computed from decoded field values.
	for i := range slots {
		s := &slots[i]
		if s.Sp == repCLSpLayout {
			continue
		}
		if int(s.Table) >= len(phase) || s.Stream >= repCLNumStreams {
			return nil
		}
		n := phase[s.Table][s.Stream]
		if s.Stream == repCLStG1 {
			n = g1
		}
		if s.Stream == repCLStR {
			n = rp
		}
		if n == 0 || !record(s, n, s.Stream >= repCLStG1) {
			return nil
		}
	}
	for i := range blobSlots {
		if !record(&blobSlots[i], blob, true) {
			return nil
		}
	}
	if ilCount != 0 {
		p.heap[2] = il
		for _, set := range []int{repCLSetTokMethod, repCLSetTokField, repCLSetTokType, repCLSetTokSig, repCLSetTokAny} {
			p.row[[2]int{set, -1}] = il
		}
	}
	for k, n := range p.row {
		if sig, ok := repCLAliasSig(c.F, uint8(k[0]), k[1]); ok {
			p.alias[sig] = max(p.alias[sig], n)
		}
	}
	return p
}
