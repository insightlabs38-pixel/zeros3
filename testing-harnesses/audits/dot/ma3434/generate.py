from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (m *authMigrator) candidates(');j=s.index('func (m *authMigrator) canUseDeltaBase(',i)
v=s[i:j]
p='type cs struct{ j, n int }\n\tvar all []cs'
assert v.count(p)==1
v=v.replace(p,'''type cs struct{ j,n int }
    if ma3432SmallRank.Load() && len(score)>=16 && m.pol.Candidates>0 && m.pol.Candidates<=8{
        var arr [8]cs
        top:=arr[:0]
        limit:=m.pol.Candidates
        for j,n:=range score{
            if !m.canUseDeltaBase(j,windowed){continue}
            at:=len(top)
            for at>0{
                t:=top[at-1]
                if t.n>n || (t.n==n && t.j>j){break}
                at--
            }
            if at==limit{continue}
            if len(top)<limit{top=top[:len(top)+1]}
            copy(top[at+1:],top[at:])
            top[at]=cs{j,n}
        }
        if len(top)==0{return nil}
        out:=make([]int,len(top))
        for i,c:=range top{out[i]=c.j}
        return out
    }
    var all []cs''')
b.write_text(s[:i]+'var ma3432SmallRank atomic.Bool\n\n'+v+s[j:])
