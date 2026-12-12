from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='''    if ma2402Mode==2 {return p.used+compact<=p.budget}
    var floor int64'''
assert s.count(old)==1
p.write_text(s.replace(old,'''    if ma2402Mode==2 {return p.used+compact<=p.budget}
    if ma2402Mode==4 {
        // The eviction rank visits unborrowed, ready indexes before other
        // kinds, ordered by release tick. Only compact if avoiding eviction
        // of at least one of the first two such anchors is provable.
        var first *rgWinEnt
        var candidates int
        for _,e:=range p.m {
            if e.k.kind!='x'||e.refs>0||e.err!=nil {continue}
            select {case <-e.ready: default: continue}
            candidates++
            if first==nil || e.tick<first.tick {first=e}
        }
        if first==nil {return false}
        if p.used+compact<=p.budget {return true}
        return candidates>=2 && p.used+compact-first.cost<=p.budget && p.used+cost-first.cost>p.budget
    }
    var floor int64'''))
