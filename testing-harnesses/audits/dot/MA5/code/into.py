from pathlib import Path
p=Path("zeros3.go")
s=p.read_text().replace(
'''			r, ok := st.runFindValue(ix.run, &sum)
			if !ok {
				continue
			}
			loc = r.loc()''', '''			var r locRec
			if !st.runFindInto(ix.run, &sum, &r) {
				continue
			}
			loc = r.loc()''')
a=s.index('func (st *packState) runFind(lv *locRunLevel')
b=s.index('// runCursor',a)
s=s[:a]+'''func (st *packState) runFind(lv *locRunLevel, sum *[32]byte) *locRec {
	var dst locRec
	if !st.runFindInto(lv, sum, &dst) {
		return nil
	}
	r := dst
	return &r
}

// runFindInto writes the result only if the run answers: misses leave dst alone.
func (st *packState) runFindInto(lv *locRunLevel, sum *[32]byte, dst *locRec) bool {
	var buf [4]locRec
	rows, fb := lv.rows(sum, buf[:0])
	if fb != nil {
		if r := st.find(fb, sum); r != nil {
			*dst = *r
			return true
		}
		return false
	}
	for i := range rows {
		if st.recLive(&rows[i]) {
			*dst = rows[i]
			return true
		}
	}
	return false
}

'''+s[b:]
p.write_text(s)
