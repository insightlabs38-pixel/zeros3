from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) queryChunkRootMembership("),s.index("// readVerifiedManifestRows")
q=s[a:b]
old="return s.ma2996SortMembership(own, q)"
assert q.count(old)==1
q=q.replace(old,"return s.ma2996StreamMembership(own, q)",1)
# Only the candidate arm weights. The control and A/A use direct counting.
start=q.index("func (s *Store) ma2996SortMembership(")
end=q.index("func (s *Store) ma2996StreamMembership(")
q=q[:start]+q[end:]
q=q.replace("if ma2996Stream.Load() {\n\t\treturn s.ma2996StreamMembership(own, q)\n\t}\n","",1)
old="counter := ma2996Counter{own: own, counts: counts, elsewhere: elsewhere, first: make(map[rootRef]int)}"
assert q.count(old)==1
q=q.replace(old,old+"\n\tif ma2996Stream.Load() { counter.manifests=len(hits) }",1)
old="\treturn counts, elsewhere, nil\n}\n\ntype ma2996Counter"
assert q.count(old)==1
q=q.replace(old,'''	for i, w := range counter.weights {
		if w.n==0 { continue }
		for _, j := range hits[i] {
			counts[j] += w.n
			elsewhere[j] = elsewhere[j] || w.other
		}
	}
	return counts, elsewhere, nil
}

type ma2997Weight struct { n int; other bool }

type ma2996Counter''',1)
old="type ma2996Counter struct {"
q=q.replace(old,old+"\n\tmanifests int\n\tweights []ma2997Weight",1)
old="\t\tc.first[ref] = i\n"
assert q.count(old)==1
q=q.replace(old,old+'''
		if c.manifests != 0 && i >= 0 && len(got) >= 8 {
			if c.weights == nil {c.weights=make([]ma2997Weight,c.manifests)}
			w:= &c.weights[i]
			w.n++
			w.other=w.other || other
			return
		}
''',1)
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
