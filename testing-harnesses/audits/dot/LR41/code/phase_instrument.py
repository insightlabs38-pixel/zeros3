"""Add lab-only apply phase and preparation observations to either variant."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
edit('func (g *rgGraph) apply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {\n',
'''var ma65Observe func(byte, *rgEval, []int32)

func (g *rgGraph) apply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {
 if ma65Observe != nil {
  ma65Observe('A', e, nil)
  defer ma65Observe('Z', e, nil)
 }
''')
edit('\t\treturn cmp.Or(cmp.Compare(e.depth(a), e.depth(b)), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))\n\t})\n',"""		return cmp.Or(cmp.Compare(e.depth(a), e.depth(b)), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	})
 if ma65Observe != nil { ma65Observe('C',e,changed) }
""")
edit('\tout := make([]rgPrepared, len(batch))\n',
''' if ma65Observe != nil { ma65Observe('P',e,batch) }
 out := make([]rgPrepared, len(batch))
''')
p.write_text(s)
