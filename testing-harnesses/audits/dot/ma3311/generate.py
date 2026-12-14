from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3308"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q="    if a!=nil && ma3308DropBody.Load(){a.body=nil}"
assert s.count(q)==1
s=s.replace(q,"")
q="        if observe:=ma3308Observe.Load();observe!=nil{(*observe)(i,recent)}"
assert s.count(q)==2
s=s.replace(q,"")
i=s.index("\ntype ma3308Recent struct{")
s=s[:i]+'''
// authorityRecent is the immutable stale-plan witness of a finished
// transfer. Do not retain the completed closure or ordered plan here.
type authorityRecent struct {
    unique []syncChunkDescriptor
    ok bool
}
func (st *authReplStep) recentWitness() authorityRecent {
    return authorityRecent{unique:st.p.plan.unique,ok:st.err==nil}
}
'''
s=s.replace("ma3308Recent","authorityRecent").replace("ma3308Retired","recentWitness")
assert "ma3308" not in s
b.write_text(s)
