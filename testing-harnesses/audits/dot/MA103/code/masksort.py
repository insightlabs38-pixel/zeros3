import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
old='sort.SliceStable(v.patches, func(i, j int) bool { return v.patches[i].Off < v.patches[j].Off })'
assert s.count(old)==1
new="""compare := func(a,b repIXPatch) int { return cmp.Compare(a.Off,b.Off) }
	if !slices.IsSortedFunc(v.patches, compare) {
		slices.SortStableFunc(v.patches, compare)
	}"""
Path(sys.argv[2]).write_text(s.replace(old,new))
