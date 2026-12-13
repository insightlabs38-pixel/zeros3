from pathlib import Path
import sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (s *Store) verifyWholeObjects('); b=s.index('// wholeCollect appends',a)
old=s[a:b]
needle='''	var ms []wholeMember
	for _, pt := range parts {
		ms = append(ms, pt...)
	}'''
assert old.count(needle)==1
new=old.replace(needle, '\tms := concatWholeMembers(parts)')
helper='''// concatWholeMembers retains worker-block order. Its readers never
// mutate the members; the only nonempty block can be borrowed as-is.
func concatWholeMembers(parts [][]wholeMember) []wholeMember {
	var first []wholeMember
	n := 0
	for _, pt := range parts {
		if n == 0 && len(pt) != 0 {
			first = pt
		}
		n += len(pt)
	}
	if n == len(first) {
		return first
	}
	out := make([]wholeMember, 0, n)
	for _, pt := range parts {
		out = append(out, pt...)
	}
	return out
}

'''
q.write_text(s[:a]+new+helper+s[b:])
t.write_text('package main\nimport("maps";"slices")\n'+old.replace('func (s *Store) verifyWholeObjects(', 'func ma2550OldProof(s *Store,',1))
