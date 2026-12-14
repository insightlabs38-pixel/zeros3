from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='defer func() { // whether or not every frame applied: forgetting only makes the next mark read more\n'
assert s.count(q)==1
s=s.replace(q,q+'''        if ma3315Direct.Load(){
            s.ma3315ForgetVersions(res.Versions,ma3315Miss.Load())
            return
        }
''')
s+='''
var ma3315Direct,ma3315Miss atomic.Bool
var ma3315NoHitHook atomic.Pointer[func()]
func (s *Store) ma3315ForgetVersions(rows []historyPruneVersion, noCopy bool){
    for {
        cur:=s.markMemo.Load()
        if cur==nil || len(rows)==0{return}
        from:=0
        if noCopy {
            for from<len(rows)&&cur.m[rows[from].manSHA]==nil{from++}
            if from==len(rows){
                if h:=ma3315NoHitHook.Load();h!=nil{(*h)()}
                if s.markMemo.Load()==cur{return}
                continue
            }
        }
        next:=&markMemo{m:make(map[[32]byte]*reachManifest,len(cur.m)),bytes:cur.bytes}
        maps.Copy(next.m,cur.m)
        for _,v:=range rows[from:]{
            if old:=next.m[v.manSHA];old!=nil{
                next.bytes-=markMemoCost(old)
                delete(next.m,v.manSHA)
            }
        }
        if s.markMemo.CompareAndSwap(cur,next){return}
    }
}
'''
b.write_text(s)
