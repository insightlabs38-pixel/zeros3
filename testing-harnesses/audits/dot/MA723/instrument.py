from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="""func (s *Store) collectHistory(v *nsView[[]*historyVersionEntry]) ([]historyNamespaceObject, error) {
	var out []historyNamespaceObject
"""
assert s.count(a)==1
b="""var ma723HistoryHint bool

func (s *Store) collectHistory(v *nsView[[]*historyVersionEntry]) ([]historyNamespaceObject, error) {
 var out []historyNamespaceObject
 if ma723HistoryHint && v.base.t == nil && len(v.layers)==1 {
  // An immutable replay-only layer has no disk rows or overlapping keys.
  // The hint does not replace value decoding or iteration checks.
  it:=v.layers[0]
  n:=0
  for bi:=it.bi;bi<len(it.blocks);bi++{
   first:=0
   if bi==it.bi {first=it.i}
   for _,row:=range it.blocks[bi][first:]{
    n+=len(row.v)
   }
  }
  if n>0{out=make([]historyNamespaceObject,0,n)}
 }
"""
Path(sys.argv[2]).write_text(s.replace(a,b))
