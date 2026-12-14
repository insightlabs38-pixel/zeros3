from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) bindFencedRuns(')
b=s.index('// build derives runs',a)
x=s[a:b]
k='\tst := &packState{}'
assert x.count(k)==1
x=x.replace(k,'''	// The validated accounts know the exact descriptor count; numbering
	// below still follows the first occurrence in the opened runs.
	covered := 0
	for i := range accts {
		a := &accts[i]
		if a.ok && a.rows == a.want {
			covered++
		}
	}
	st := &packState{}
	if covered != 0 {
		st.packs = make([]packInfo, 0, covered)
	}''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
