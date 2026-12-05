"""Independent exact graph partition storage changes (no solver policy changes)."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:3])
features=set(sys.argv[3:])
assert features <= {"flat","owner"}
s=src.read_text()
lo=s.index("func (g *rgGraph) partition()")
hi=s.index("// markSurvivors",lo)
q=s[lo:hi]
def once(a,b):
    global q
    assert q.count(a)==1,(q.count(a),a)
    q=q.replace(a,b,1)
if "owner" in features:
    once('''	owner := make([]int32, len(g.cphys))
	for i := range owner {
		owner[i] = -1
	}''','''	// Node ordinals are non-negative int32; use an unsigned one-based
	// label so freshly allocated zeros already mean no owner.
	owner := make([]uint32, len(g.cphys))''')
    once('''				if owner[c] < 0 {
					owner[c] = int32(i)
				} else {
					union(int32(i), owner[c])
				}''','''				seen := owner[c]
				if seen == 0 {
					owner[c] = uint32(i) + 1
				} else if seen != uint32(i)+1 {
					union(int32(i), int32(seen-1))
				}''')
if "flat" in features:
    a=q.index("	byRoot := map[int32][]int32{}")
    b=q.index("\n}\n",a)
    q=q[:a]+'''	// Union chooses the smallest node ordinal as root. Scanning roots in
	// ordinal order therefore yields the old sorted partition order directly.
	count := make([]int, n)
	nparts := 0
	for i := range parent {
		root := find(int32(i))
		parent[i] = root
		count[root]++
		if count[root] == 1 { nparts++ }
	}
	g.partOf = make([]int32, n)
	g.parts = nil
	if nparts == 0 { return }
	g.parts = make([][]int32, 0, nparts)
	members := make([]int32, n)
	pos := 0
	for root, size := range count {
		if size == 0 { continue }
		g.partOf[root] = int32(len(g.parts))
		end := pos + size
		g.parts = append(g.parts, members[pos:end:end])
		count[root] = pos  // per-part write cursor
		pos = end
	}
	for i, root := range parent {
		members[count[root]] = int32(i)
		count[root]++
		g.partOf[i] = g.partOf[root]
	}'''+q[b:]
dst.write_text(s[:lo]+q+s[hi:])
