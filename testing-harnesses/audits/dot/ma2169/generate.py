from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='func (e *rgEval) state(name string, whole bool) OptimizeState {'
assert s.count(old)==1
s=s.replace(old,old+'''
    if ma2169States != nil {
       start:=time.Now()
       defer func(){ma2169States[name]+=time.Since(start).Nanoseconds()}()
    }''')
old='rep.Planned = e.state(pol.Algorithm, true)'
assert s.count(old)==1
s=s.replace(old,'''if ma2169States != nil {
        if slices.Equal(e.sel,loc.sel) && e.objective()==loc.objective() {ma2169Comparable|=1}
        if slices.Equal(e.sel,cur.sel) && e.objective()==cur.objective() {ma2169Comparable|=2}
        if slices.Equal(loc.sel,cur.sel) && loc.objective()==cur.objective() {ma2169Comparable|=4}
    }
    rep.Planned = e.state(pol.Algorithm,true)''')
a=s.index('func (s *Store) AuthorityOptimize(')
b=s.index('const authorityMemo',a)
q=s[a:b]
old='runtime.GC()'
assert q.count(old)==1
q=q.replace(old,'''var gcStart time.Time
    if ma2169States!=nil {gcStart=time.Now()}
    runtime.GC()
    if ma2169States!=nil {ma2169States["gc"]=time.Since(gcStart).Nanoseconds()}''')
s=s[:a]+q+s[b:]
p.write_text(s+'\nvar ma2169States map[string]int64\nvar ma2169Comparable int\n')
