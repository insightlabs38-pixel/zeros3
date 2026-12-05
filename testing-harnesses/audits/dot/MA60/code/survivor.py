"""Exact independent survivor and joint-holder key variants."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
modes=set(sys.argv[3:])
assert modes <= {"prefix","cut","holder"}
s=src.read_text()
def one(s,a,b):
    assert s.count(a)==1,(s.count(a),a)
    return s.replace(a,b,1)
if "prefix" in modes or "cut" in modes:
    a,b=s.index('func (g *rgGraph) markSurvivors()'),s.index('func (g *rgGraph) currentSel()')
    q=s[a:b]
    if "prefix" in modes:
        lo=q.index("	prefix := func(")
        hi=q.index("	union := func(",lo)
        q=q[:lo]+'''	type prefixKey struct { bucket, dir string }
	// Assign exact bucket and directory identities once for all candidate edges.
	// Bucket names cannot contain the separator used by the prior concatenation.
	ids := make(map[prefixKey]int32)
	prefix := make([]int32, n)
	for i, nd := range g.nodes {
		if !g.survives[i] || nd.obj == nil { continue }
		p := prefixKey{nd.obj.bucket, nd.obj.key[:strings.LastIndexByte(nd.obj.key, '/')+1]}
		label := ids[p]
		if label == 0 {
			label = int32(len(ids))+1
			ids[p] = label
		}
		prefix[i] = label
	}
'''+q[hi:]
        q=one(q,'''		pi, ok := prefix(int32(i))
		if !ok {''','''		pi := prefix[i]
		if pi == 0 {''')
        q=one(q,'''if pb, ok := prefix(b); ok && pb == pi {''','''if prefix[b] == pi {''')
        q=one(q,'''	unlinked := map[string]int32{}
	for i := range g.nodes {
		if p, ok := prefix(int32(i)); ok && !linked[i] {''','''	unlinked := map[int32]int32{}
	for i, p := range prefix {
		if p != 0 && !linked[i] {''')
    if "cut" in modes:
        aa=q.index("	for _, vs := range fam {")
        bb=q.index("\n}\n",aa)
        q=q[:aa]+'''	order := func(a, b int32) int {
		return cmp.Or(g.nodes[b].obj.t.Compare(g.nodes[a].obj.t), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	}
	for _, vs := range fam {
		if len(vs) <= k {
			continue
		}
		// Most retention horizons are small. Keep exactly the same ordered
		// K winners without sorting or moving the entire history.
		if k <= 16 && k <= len(vs)/8 {
			var tmp [16]int32
			best := tmp[:0]
			for _, v := range vs {
				at, _ := slices.BinarySearchFunc(best, v, order)
				if at >= k {
					continue
				}
				if len(best) < k {
					best = append(best, 0)
				}
				copy(best[at+1:], best[at:len(best)-1])
				best[at] = v
			}
			for _, v := range vs { g.survives[v] = false }
			for _, v := range best { g.survives[v] = true }
			continue
		}
		slices.SortFunc(vs, order)
		for _, v := range vs[k:] { g.survives[v] = false }
	}'''+q[bb:]
    s=s[:a]+q+s[b:]
if "holder" in modes:
    a,b=s.index('// jointMoves switches'),s.index('// arborescence starts')
    q=s[a:b]
    q=one(q,'// jointMoves switches','''// rgHolderKey renders the same decimal list as fmt.Sprint, including its
// ordering. The first improving group wins, so a binary key is not equivalent.
func rgHolderKey(vs []int32) string {
	var tmp [768]byte
	out := append(tmp[:0], '[')
	for i, v := range vs {
		if i != 0 { out = append(out, ' ') }
		out = strconv.AppendInt(out, int64(v), 10)
	}
	return string(append(out, ']'))
}

// jointMoves switches''')
    q=one(q,'k := fmt.Sprint(hs)','k := rgHolderKey(hs)')
    s=s[:a]+q+s[b:]
dst.write_text(s)
