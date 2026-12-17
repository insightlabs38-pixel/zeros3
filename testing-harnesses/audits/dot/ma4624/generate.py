from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('''func (g *remoteRegistry) next(sum string) *remoteRegistry {
	n := *g''','''func (g *remoteRegistry) next(sum string) *remoteRegistry {
	return g.nextWithOwnedRoots(sum, slices.Clone(g.Roots))
}

// nextWithOwnedRoots takes an independently allocated root slice.
func (g *remoteRegistry) nextWithOwnedRoots(sum string, roots []remoteRootRef) *remoteRegistry {
	n := *g''')
one('n.Roots = slices.Clone(g.Roots)','n.Roots = roots')
one('''	next := g.next(g.Sum)
	i, _ := slices.BinarySearchFunc(next.Roots, id, func(r remoteRootRef, id string) int { return strings.Compare(r.ID, id) })
	next.Roots = slices.Insert(next.Roots, i, ref)''','''	i, _ := slices.BinarySearchFunc(g.Roots, id, func(r remoteRootRef, id string) int { return strings.Compare(r.ID, id) })
	roots := make([]remoteRootRef, len(g.Roots)+1)
	copy(roots,g.Roots[:i])
	roots[i]=ref
	copy(roots[i+1:],g.Roots[i:])
	next := g.nextWithOwnedRoots(g.Sum,roots)''')
b.write_text(s)
