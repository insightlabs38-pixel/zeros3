from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3362/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (s *Store) walkHistoryPruneRows(")
j=s.index("\n// buildPruneFrames",i)
v=s[i:j]
q='''        if !strings.HasPrefix(only,prefix){return nil}
        s.mu.Lock()'''
assert v.count(q)==1
v=v.replace(q,'''        if !strings.HasPrefix(only,prefix){return nil}
        if ma3365Point.Load(){
            l,n,err:=s.ma3365ExactKey(nsKey(bucket,only),keep)
            if err==nil&&n>0{add([]byte(only),l,n)}
            return err
        }
        s.mu.Lock()''')
s=s[:i]+v+s[j:]+'''
var ma3365Point atomic.Bool

// Lab only: keep the same point lookup, precedence and original error path.
func (s *Store) ma3365ExactKey(key string,keep *int)([]*historyVersionEntry,int,error){
    s.mu.Lock()
    defer s.mu.Unlock()
    ns:=&s.ns
    if ns.damaged!=nil{return nil,0,ns.damaged}
    if l,ok:=ns.histMut.find(key);ok{return l,len(l),nil}
    if ns.histFrozen!=nil{
        if l,ok:=ns.histFrozen.find(key);ok{return l,len(l),nil}
    }
    payload,ok,err:=ns.hist.get(key)
    if err!=nil||!ok{return nil,0,ns.fail(err)}
    if keep!=nil{
        var scratch [36]byte
        if n,_,ok:=countProtectedHistoryRow(payload,ns.hist.g.strs,*keep,scratch[:0]);ok{
            return nil,n,nil
        }
    }
    l,err:=ns.hist.g.decodeHistory(payload)
    return l,len(l),ns.fail(err)
}
'''
b.write_text(s)
