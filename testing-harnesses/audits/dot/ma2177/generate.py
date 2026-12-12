from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) AuthorityOptimize(');b=s.index('const authorityMemo',a);q=s[a:b]
old='rep.Local = loc.state("local", true)'
assert q.count(old)==1
q=q.replace(old,'''// The local solver still runs. If its accounting state is exactly the
    // current one, don't construct the same modeled read summary again.
    if !g.pol.JointPlacement && g.pol.SurvivorWeight==0 &&
       loc.bytes==cur.bytes && loc.meta==cur.meta && loc.writes==cur.writes &&
       slices.Equal(loc.sel,cur.sel) && slices.Equal(loc.live,cur.live) &&
       slices.Equal(loc.req,cur.req) && slices.Equal(loc.ref,cur.ref) &&
       loc.objective()==rep.Current.Objective {
        rep.Local=rep.Current
        rep.Local.Name="local"
    } else {
        rep.Local=loc.state("local",true)
    }''')
p.write_text(s[:a]+q+s[b:])
