"""Generate only scratch variants; normal stock path remains selectable."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (r *remoteStore) prefetch(key string')
s1,s2=s[:i],s[i:]
s2='var lr142Policy int\n\n'+s2
old='''	gap := r.gapBytes()
	merged := ranges[:1]
	for _, x := range ranges[1:] {
		if m := &merged[len(merged)-1]; x[0] <= m[1]+gap {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}'''
new='''	gap := r.gapBytes()
	if lr142Policy == 1 {
		gap = 0 // only overlapping and adjacent ranges
	}
	merged := ranges[:1]
	spanCap := int64(0)
	if lr142Policy == 2 {
		spanCap = min(r.pieceBytes(), max(remotePageBytes, remoteCacheBytes/8))
	}
	for _, x := range ranges[1:] {
		m := &merged[len(merged)-1]
		span := max(m[1], x[1])-m[0]
		if x[0] <= m[1]+gap && (lr142Policy != 2 || x[0] <= m[1] || span <= spanCap) {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}'''
assert s2.count(old)==1
Path(sys.argv[2]).write_text(s1+s2.replace(old,new,1))
