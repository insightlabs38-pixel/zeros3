from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('func newProjectionTree(')
end=s.index('func (t *projectionTree) root()',start)
p=s[start:end]
a='''	for depth := range t.levels {'''
b='''	// A keyed 16-child bank needs one bit. Measuring occupancy before
	// writing avoids building a sparse array and copying it into a dense
	// one during the same construction.
	var lower [1 << (4 * (namespaceProjectionDepth - 1)) / 64]uint64
	for leaf := range t.leaves {
		bank := leaf / namespaceProjectionWidth
		lower[bank/64] |= uint64(1) << uint(bank%64)
	}
	var groups [namespaceProjectionDepth + 1]int
	for _, word := range lower {
		groups[namespaceProjectionDepth] += bits.OnesCount64(word)
		for shift := 0; shift < 64; shift += namespaceProjectionWidth {
			if (word>>uint(shift))&0xffff != 0 {
				groups[namespaceProjectionDepth-1]++
			}
		}
	}
	for depth := range t.levels {'''
assert p.count(a)==1
p=p.replace(a,b)
old='depth < 3 || len(t.leaves) >= level.size/namespaceProjectionWidth'
new='depth < 3 || groups[depth] > (level.size/namespaceProjectionWidth)*3/5'
assert p.count(old)==1
p=p.replace(old,new)
Path(sys.argv[2]).write_text(s[:start]+p+s[end:])
