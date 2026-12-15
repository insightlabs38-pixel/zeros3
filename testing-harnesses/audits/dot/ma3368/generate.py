"""Share point lookup precedence; avoid protected on-disk history allocation only for pruning."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3362/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (s *Store) histFindCK(")
j=s.index("\n// histSet",i)
v=s[i:j]
assert "ns.hist.g.decodeHistory(payload)" in v and v.count("ns.histMut.find") == 1
s=s[:i]+'''// histLookupCK gives either the overlay value, or the exact base-table
// payload and its generation. The caller still holds s.mu.
func (s *Store) histLookupCK(ck string)([]*historyVersionEntry,[]byte,*nsGen,error){
    ns:=&s.ns
    if ns.damaged!=nil{return nil,nil,nil,ns.damaged}
    if rows,ok:=ns.histMut.find(ck);ok{return rows,nil,nil,nil}
    if ns.histFrozen!=nil{
        if rows,ok:=ns.histFrozen.find(ck);ok{return rows,nil,nil,nil}
    }
    payload,ok,err:=ns.hist.get(ck)
    if err!=nil||!ok{return nil,nil,nil,ns.fail(err)}
    return nil,payload,ns.hist.g,nil
}

func (s *Store) histFindCK(ck string)([]*historyVersionEntry,error){
    rows,payload,gen,err:=s.histLookupCK(ck)
    if err!=nil||gen==nil{return rows,err}
    rows,err=gen.decodeHistory(payload)
    return rows,s.ns.fail(err)
}

func (s *Store) histPrunePoint(ck string,keep *int)([]*historyVersionEntry,int,error){
    s.mu.Lock()
    defer s.mu.Unlock()
    rows,payload,gen,err:=s.histLookupCK(ck)
    if err!=nil||gen==nil{return rows,len(rows),err}
    if keep!=nil{
        var scratch [36]byte
        if count,_,ok:=countProtectedHistoryRow(payload,gen.strs,*keep,scratch[:0]);ok{
            return nil,count,nil
        }
    }
    rows,err=gen.decodeHistory(payload)
    return rows,len(rows),s.ns.fail(err)
}
'''+s[j:]
i=s.index("func (s *Store) walkHistoryPruneRows(")
j=s.index("\n// buildPruneFrames",i)
v=s[i:j]
q="""        s.mu.Lock()
        l,err:=s.histFind(bucket,only)
        s.mu.Unlock()
        if err==nil&&len(l)>0{add([]byte(only),l,len(l))}
        return err"""
assert v.count(q)==1
v=v.replace(q,"""        l,n,err:=s.histPrunePoint(nsKey(bucket,only),keep)
        if err==nil&&n>0{add([]byte(only),l,n)}
        return err""")
b.write_text(s[:i]+v+s[j:])
