from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='rep.Planned = e.state(pol.Algorithm, true)'
assert s.count(old)==1
s=s.replace(old,old+'''
    lr693Compare(g,ec,cur,loc,e)
''')
p.write_text(s+'''
type lr693Count struct { live, sameRoot, sameClosure int }
var lr693Comparison [4]lr693Count

func lr693Compare(g *rgGraph, a,b,c,d *rgEval) {
    pairs := [][2]*rgEval{{a,b},{b,c},{c,d},{a,d}}
    for k,pair:=range pairs {
       l,r:=pair[0],pair[1]
       var count lr693Count
       for i,v:=range g.nodes {
          if !v.live {continue}
          count.live++
          if l.sel[i]!=r.sel[i] || l.sel[i]<0 {continue}
          count.sameRoot++
          // We compare only data used by one node's selected read closure.
          // Conservatively reject unverified/large walks from this bound.
          stack:=[]int32{int32(i)}
          seen:=make(map[int32]bool)
          good:=true
          for len(stack)>0 {
             x:=stack[len(stack)-1]
             stack=stack[:len(stack)-1]
             if seen[x] {continue}
             seen[x]=true
             if len(seen)>512 || l.sel[x]!=r.sel[x] || l.sel[x]<0 {good=false;break}
             stack=append(stack,g.nodes[x].opts[l.sel[x]].bases...)
          }
          if good {count.sameClosure++}
       }
       lr693Comparison[k]=count
    }
}
''')
