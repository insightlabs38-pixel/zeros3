from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
i=s.index("func (g *nsGen) decodeHistory")
j=s.index("\n}\n",i)+3
m=s[i:j]
# Byte-for-byte decoder body apart from skipping allocation of the list
# and consuming each checked row value before advancing the same reader.
m=m.replace("func (g *nsGen) decodeHistory(payload []byte) ([]*historyVersionEntry, error)",
            "func (g *nsGen) historyStatsMA4914(payload []byte) (int64,int64,error)")
m=m.replace("out := make([]*historyVersionEntry, 0, n)", "var total int64")
m=m.replace("return nil,","return 0,0,").replace("v := &historyVersionEntry{}","var v historyVersionEntry")
m=m.replace("out = append(out, v)","total += v.size").replace("return out, nil","return int64(n),total,nil")
assert "return int64(n),total,nil" in m and "out " not in m
start=s.index("func (s *Store) statsHistoryTotalsMA4912")
old='''        list,err:=v.value()
        if err!=nil{return 0,0,s.nsFailed(err)}
        bucket,key,_:=bytes.Cut(v.key, []byte{0})
'''
new=old.split("        list,err")[0]+'''        bucket,key,_:=bytes.Cut(v.key, []byte{0})
        if v.from<0&&statsViewMA4912.Load()&4!=0{
            // Even out-of-scope rows still decode fully, in original order.
            count,sz,err:=v.base.t.g.historyStatsMA4914(v.payload)
            if err!=nil{return 0,0,s.nsFailed(err)}
            if sel.matches(string(bucket),string(key)){n+=count;b+=sz}
            continue
        }
        list,err:=v.value()
        if err!=nil{return 0,0,s.nsFailed(err)}
'''
assert s[start:].count(old)==1
s=s[:start]+s[start:].replace(old,new)
q.write_text(s+"\n"+m)
