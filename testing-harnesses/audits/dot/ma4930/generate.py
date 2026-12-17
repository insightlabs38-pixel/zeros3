from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index("func (g *nsGen) decodeHistory(")
b=s.index("\n}\n",a)+3
m=s[a:b]
def make(tag,prefix,start,finish):
    a=m.replace("decodeHistory(payload []byte) ([]*historyVersionEntry, error)",tag+"(payload []byte, typed bool) ([]*historyVersionEntry,int64,int64,error)")
    a=a.replace("return nil, ","return nil,0,0,")
    a=a.replace("out := make([]*historyVersionEntry, 0, n)",'''var out []*historyVersionEntry
    var sum int64
    if typed {out=make([]*historyVersionEntry,0,n)}
'''+prefix)
    a=a.replace("\t\tv := &historyVersionEntry{}",start)
    a=a.replace("out = append(out, v)",finish)
    a=a.replace("return out, nil","return out,int64(n),sum,nil")
    return a
merge=make("decodeHistoryLoopPointerMA4930",
           '''var scratch *historyVersionEntry
              if !typed {scratch=new(historyVersionEntry)}''',
           '''v:=scratch
              if typed {v=new(historyVersionEntry)} else {*v=historyVersionEntry{}}''',
           '''if typed {out=append(out,v)}else{sum+=v.size}''')
copy=make("decodeHistoryLoopStackMA4930","",
          '''var v historyVersionEntry''',
          '''if typed {x:=v;out=append(out,&x)}else{sum+=v.size}''')
q.write_text(s+"\n"+merge+"\n"+copy)
