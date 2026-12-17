"""Compare lazily encoded cohorts and suppressed online-only observations."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) remoteOffload(opt ")
z=s.index("\n// errOffloadShared",a)
code=s[a:z]
def once(s,a,b):
    if s.count(a)!=1: raise ValueError(a)
    return s.replace(a,b,1)
def twin(name, mode):
    t=once(code,"remoteOffload(opt RemoteOffloadOptions)","offload"+name+"MA4740(opt RemoteOffloadOptions, observe func([][]offloadMember))")
    t=once(t,"if !opt.Apply || len(groups) == 0 {","if observe != nil { observe(groups) }\n if !opt.Apply || len(groups) == 0 {")
    if mode:
        t=once(t,'root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key','var root string')
        t=once(t,'set[root] = struct{}{}','if root == "" { root = scope.String() + "\\x00" + bucket + "\\x00" + key }; set[root] = struct{}{}')
    if mode==2:
        t=once(t,'rr, err := s.computeReachabilityObserved(false, func(', 'var observeCohort rootObserver\n if !opt.ignoreCohorts && !(opt.online && remoteBundleHold>0) {\n observeCohort=func(')
        t=once(t,'\n\t})\n\tif err != nil {','\n }\n }\n rr,err:=s.computeReachabilityObserved(false,observeCohort)\n if err != nil {')
        t=once(t,'cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)})','cohort := ""; if observeCohort!=nil { cohort=remoteCohort(owners[int32(i)], false) }; cands=append(cands, offloadMember{info:p,mod:fi.ModTime(),cohort:cohort})')
    return t
Path(sys.argv[2]).write_text('package main\nimport("cmp";"context";"errors";"fmt";"os";"slices")\n'+twin("Stock",0)+twin("Lazy",1)+twin("Skip",2))
