from pathlib import Path
import sys
stock,earlier=[Path(x).read_text() for x in sys.argv[1:3]]
def query(s):
    a=s.index('func projectionQuery(')
    b=s.index('func (srv *Server) handleNamespaceProjection',a)
    return a,b,s[a:b]
a,b,before=query(stock)
_,_,sized=query(earlier)
i=sized.index('		stride := namespaceProjectionWidth * width')
j=sized.index('	case projectionHintsRequest:',i)
new='''		childrenLevel := &t.levels[level+1]
		if childrenLevel.dense != nil {
			out = make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
			for _, id := range ids {
				children := childrenLevel.dense[id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]
				for _, child := range children {
					out = append(out, child[:width]...)
				}
			}
			break
		}
'''+sized[i:j]
Path(sys.argv[3]).write_text(stock[:a]+sized[:i]+new+sized[j:]+stock[b:])
Path(sys.argv[4]).write_text('package main\nimport "encoding/binary"\n'+before.replace('func projectionQuery(', 'func ma2680OldQuery(')+sized.replace('func projectionQuery(', 'func ma2680SizedQuery('))
