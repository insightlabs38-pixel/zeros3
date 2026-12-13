from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func packPrimary(')
b=s.index('\n}\n',a)+3
f=s[a:b]
assert f.count('st.lookup(sum)')==1
p=s.index('// locBatch is the width')
q="""
// primaryReadLoc selects a copy as best does, but consumes a persisted
// record within the row buffer's lifetime instead of retaining it on the
// heap. The full fallback and tier ordering are unchanged.
func (st *packState) primaryReadLoc(sum *[32]byte) (packLoc, bool) {
	var best packLoc
	var have bool
	for _, ix := range st.levels {
		var r *locRec
		if ix.run == nil {
			r = st.find(ix, sum)
		} else {
			var buf [4]locRec
			rows, fb := ix.run.rows(sum, buf[:0])
			if fb != nil {
				r = st.find(fb, sum)
			} else {
				for i := range rows {
					if st.recLive(&rows[i]) {
						r = &rows[i]
						break
					}
				}
			}
		}
		if r != nil && (!have || r.tier() < best.tier) {
			best, have = r.loc(), true
			if best.tier == tierHot {
				break
			}
		}
	}
	return best, have
}

"""
s=s[:a]+f.replace('st.lookup(sum)','st.primaryReadLoc(&sum)')+s[b:]
assert s[p:].startswith('// locBatch is the width')
Path(dst).write_text(s[:p]+q+s[p:])
