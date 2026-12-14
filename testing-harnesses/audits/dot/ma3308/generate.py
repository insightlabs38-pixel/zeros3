from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
anchor="func (a *authPrepared) close() {"
assert s.count(anchor)==1
s=s.replace(anchor,anchor+'''
    if a!=nil && ma3308DropBody.Load(){a.body=nil}''')
i=s.index("func replicateAuthorityPipelined(")
j=s.index("\nvar errNativeBatchSize",i)
t=s[i:j]
assert t.count('recent := make([]*authReplStep, authReplLookahead)')==1
t=t.replace('recent := make([]*authReplStep, authReplLookahead)','recent := make([]ma3308Recent, authReplLookahead)')
slot="recent[i%len(recent)] = st"
assert t.count(slot)==2
t=t.replace(slot,'''recent[i%len(recent)] = st.ma3308Retired()
        if observe:=ma3308Observe.Load();observe!=nil{(*observe)(i,recent)}''')
assert t.count("recent []*authReplStep")==4
t=t.replace("recent []*authReplStep","recent []ma3308Recent")
q='''if prev == nil || prev.err != nil {
\t\t\tcontinue
\t\t}
\t\tfor _, d := range prev.p.plan.unique {'''
assert t.count(q)==1
t=t.replace(q,'''if !prev.ok {
            continue
        }
        for _, d:=range prev.unique {''')
s=s[:i]+t+s[j:]
s+='''
type ma3308Recent struct{
    unique []syncChunkDescriptor
    ok bool
    retained *authReplStep // control tracks the stock ring's complete step ownership
}
var ma3308DropBody,ma3308Compact atomic.Bool
var ma3308Observe atomic.Pointer[func(int, []ma3308Recent)]
func (st *authReplStep) ma3308Retired() ma3308Recent {
    r:=ma3308Recent{unique:st.p.plan.unique,ok:st.err==nil}
    if !ma3308Compact.Load(){r.retained=st}
    return r
}
'''
b.write_text(s)
