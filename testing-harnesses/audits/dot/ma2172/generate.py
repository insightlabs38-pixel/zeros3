from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) AuthorityOptimize(');b=s.index('const authorityMemo',a);q=s[a:b]
old='rep.Local = loc.state("local", true)'
assert q.count(old)==1
q=q.replace(old,'''if cached,ok:=ma2172Reuse(loc,cur,rep.Current,"local");ok {
        rep.Local=cached
    } else {
        rep.Local=loc.state("local",true)
    }''')
old='rep.Planned = e.state(pol.Algorithm, true)'
assert q.count(old)==1
q=q.replace(old,'''if cached,ok:=ma2172Reuse(e,loc,rep.Local,pol.Algorithm);ok {
        rep.Planned=cached
    } else {
        rep.Planned=e.state(pol.Algorithm,true)
    }''')
s=s[:a]+q+s[b:]
p.write_text(s+'''
var ma2172Mode atomic.Int32
var ma2172Hits,ma2172Checks atomic.Int64
func ma2172Reuse(later,prior *rgEval,previous OptimizeState,name string) (OptimizeState,bool) {
 if ma2172Mode.Load()==0 {return OptimizeState{},false}
 ma2172Checks.Add(1)
 if later.g!=prior.g || later.g.pol.JointPlacement || later.g.pol.SurvivorWeight!=0 ||
   later.bytes!=prior.bytes || later.meta!=prior.meta || later.writes!=prior.writes ||
   !slices.Equal(later.sel,prior.sel) || !slices.Equal(later.live,prior.live) ||
   !slices.Equal(later.req,prior.req) || !slices.Equal(later.ref,prior.ref) ||
   later.objective()!=previous.Objective {
     return OptimizeState{},false
 }
 previous.Name=name
 ma2172Hits.Add(1)
 return previous,true
}
''')
