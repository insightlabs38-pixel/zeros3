from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func projectionQuery(')
b=s.index('func (srv *Server) handleNamespaceProjection',a)
current=s[a:b]
old='''		out = make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
		for _, id := range ids {
			children := t.levels[level+1].bank(id)
			for _, child := range children {
				out = append(out, child[:width]...)
			}
		}'''
new='''		stride := namespaceProjectionWidth * width
		out = make([]byte, len(ids)*stride)
		for i, id := range ids {
			children := t.levels[level+1].bank(id)
			if children == &projectionZeroBank {
				continue // the pre-zeroed reply already represents this bank
			}
			dst := out[i*stride : (i+1)*stride]
			for j := range children {
				copy(dst[j*width:(j+1)*width], children[j][:width])
			}
		}'''
assert current.count(old)==1
Path(sys.argv[2]).write_text(s[:a]+current.replace(old,new)+s[b:])
Path(sys.argv[3]).write_text('package main\nimport "encoding/binary"\n'+current.replace('func projectionQuery(', 'func ma2677OldQuery('))
