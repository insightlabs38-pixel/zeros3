from pathlib import Path
import sys
stock,banked=map(lambda p:Path(p).read_text(),sys.argv[1:3])
out=Path(sys.argv[3])
a=stock.index('type projectionTree struct')
b=stock.index('type projectionCursor struct',a)
tree=stock[a:b].rstrip().split('\n// projectionCursor',1)[0].replace('newProjectionTree','ma2671DenseNew').replace('projectionTree','ma2671DenseTree')
a=stock.index('func projectionQuery(')
b=stock.index('func (srv *Server) handleNamespaceProjection',a)
dispatch=stock[a:b].replace('func projectionQuery(', 'func ma2671DenseQuery(').replace('e *projectionCacheEntry','e *ma2671DenseEntry')
a=banked.index('func newProjectionTree(')
b=banked.index('func (t *projectionTree) root()',a)
adapt=banked[a:b].replace('func newProjectionTree(', 'func ma2671TinyNew(')
old='len(t.leaves) >= level.size/namespaceProjectionWidth'
assert adapt.count(old)==1
adapt=adapt.replace(old,'len(t.leaves) >= min(513, level.size/namespaceProjectionWidth)')
out.write_text('package main\nimport("cmp";"encoding/binary";"slices")\n'+tree+'''
type ma2671DenseEntry struct {
 tree *ma2671DenseTree
 token [16]byte
 mirror,bucketExists bool
}
'''+dispatch+adapt)
