from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
def r(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
s,n=re.subn(r"(end\s+)\[16\]uint8",r"\1[17]uint8",s)
assert n==1
r("g[i].end[j] =","g[i].end[j+1] =")
r("""	lo := grp.base
	if k != 0 {
		lo += uint32(grp.end[k-1])
	}
	return lo, grp.base + uint32(grp.end[k])""",
"""	return grp.base + uint32(grp.end[k]), grp.base + uint32(grp.end[k+1])""")
r("int64(len(r.ma2768Blocks))*20","int64(len(r.ma2768Blocks))*24")
Path(sys.argv[2]).write_text(s)
