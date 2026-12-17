from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index("func (g *nsGen) decodeHistory")
b=s.index("\n}\n",a)+3
m=s[a:b]
i=m.index("\t\tfl := r.take(1)")
j=m.index("\t\tout = append(out, v)",i)
v=m[i:j]
v=v.replace("\t\tv := &historyVersionEntry{}\n","").replace("seq += r.uv()","*seq += r.uv()").replace("v.seq = seq","v.seq = *seq")
v=v.replace("return nil, ", "return ")
helper="func (r *nsReader) readHistoryValueMA4926(seq *uint64, v *historyVersionEntry) error {\n"+v+"return nil\n}\n"
typed=m[:i]+'''        v := &historyVersionEntry{}
        if err:=r.readHistoryValueMA4926(&seq,v);err!=nil {return nil,err}
'''+m[j:]
typed=typed.replace("decodeHistory(","decodeHistorySharedMA4926(")
fold=m[:i]+'''        var v historyVersionEntry
        if err:=r.readHistoryValueMA4926(&seq,&v);err!=nil {return 0,0,err}
        total+=v.size
'''+m[m.index("\n\t}",j)+1:]
fold=fold.replace("decodeHistory(","countHistorySharedMA4926(").replace("([]*historyVersionEntry, error)","(int64,int64,error)").replace("out := make([]*historyVersionEntry, 0, n)","var total int64").replace("return nil, ","return 0,0,").replace("return out, nil","return int64(n),total,nil")
assert "return int64(n),total,nil" in fold and "var v historyVersionEntry" in fold
q.write_text(s+"\n"+helper+"\n"+typed+"\n"+fold)
