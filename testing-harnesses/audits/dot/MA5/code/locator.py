from pathlib import Path
p=Path("zeros3.go")
s=p.read_text()
a=s.index('func (st *packState) lookup(sum [32]byte)')
b=s.index('// appendLocs',a)
s=s[:a]+'''func (st *packState) lookup(sum [32]byte) (packLoc, bool) {
	var best packLoc
	have := false
	for _, ix := range st.levels {
		var loc packLoc
		if ix.run != nil {
			r, ok := st.runFindValue(ix.run, &sum)
			if !ok {
				continue
			}
			loc = r.loc()
		} else {
			r := st.find(ix, &sum)
			if r == nil {
				continue
			}
			loc = r.loc()
		}
		if !have || loc.tier < best.tier {
			best, have = loc, true
			if best.tier == tierHot {
				break
			}
		}
	}
	return best, have
}

'''+s[b:]
a=s.index('func (st *packState) runFind(lv *locRunLevel')
b=s.index('// runCursor',a)
s=s[:a]+'''func (st *packState) runFind(lv *locRunLevel, sum *[32]byte) *locRec {
	r, ok := st.runFindValue(lv, sum)
	if !ok {
		return nil
	}
	return &r
}

// runFindValue is the same exact point lookup with caller-owned result.
func (st *packState) runFindValue(lv *locRunLevel, sum *[32]byte) (locRec, bool) {
	var buf [4]locRec
	rows, fb := lv.rows(sum, buf[:0])
	if fb != nil {
		if r := st.find(fb, sum); r != nil {
			return *r, true
		}
		return locRec{}, false
	}
	for i := range rows {
		if st.recLive(&rows[i]) {
			return rows[i], true
		}
	}
	return locRec{}, false
}

'''+s[b:]
p.write_text(s)
