from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1106/src/zeros3.go').read_text()
a=s.index('func repPQdecodeRange(')
b=s.index('var repPQreplayTokens',a)
q=s[a:b]
o='''			j.values, j.levels = bytes.Clone(j.values), bytes.Clone(j.levels)'''
i=q.index(o)
q=q[:i]+'''			if ma1121Inline.Load() && len(q)==0 && (si+1==rec.segmentCount() || rec.segmentOff(si+1)>=end){
                // No later overlapping page: keep the same global replay
                // token, but avoid queueing work and copying the cursors.
                b,err:=func()([]byte,error){
                    repPQreplayTokens<-struct{}{}
                    defer func(){<-repPQreplayTokens}()
                    return repPQpageFinish(d.cp,j)
                }()
                if err!=nil{return d.stats,err}
                if int64(len(b))!=s.Total{return d.stats,repPQrecipeErr("segment rebuilt as %d bytes, expected %d",len(b),s.Total)}
                if _,err=w.Write(b[a:z]);err!=nil{return d.stats,err}
                ma1121Used.Add(1)
                continue
            }
'''+q[i:]
(p/'src/zeros3.go').write_text(s[:a]+q+s[b:])
