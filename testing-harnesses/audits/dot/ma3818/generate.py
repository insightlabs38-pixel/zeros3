from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
lo=s.index('func (p *repGTPack) Resolve()')
hi=s.index('func (p *repGTPack) Object(',lo)
p=s[lo:hi]
x='''	register := func(i int, t repGTObjType, payload []byte, depth int) error {
		e := &p.Entries[i]
		e.Type, e.RSize, e.Depth = t, int64(len(payload)), depth
		e.ID = repGTObjectID(p.Algo, t, payload)'''
assert p.count(x)==1
p=p.replace(x,'''    register := func(i int, t repGTObjType, payload []byte, size int64, depth int, id []byte) error {
        e:=&p.Entries[i]
        e.Type,e.RSize,e.Depth=t,size,depth
        if id==nil{id=repGTObjectID(p.Algo,t,payload)}
        e.ID=id''')
x='''		pl, err := p.Inflate(r)'''
assert p.count(x)==1
p=p.replace(x,'''        if ma3818Stream && len(refWait)==0 && len(ofsKids[r])==0 {
            t:=repGTObjType(e.Kind)
            h:=p.Algo.New()
            _,_=h.Write(repGTCanonHeader(t,e.Size))
            if err:=p.InflateTo(r,h);err!=nil{return st,err}
            st.Inflated+=e.Size
            st.Full++
            if err:=register(r,t,nil,e.Size,0,h.Sum(nil));err!=nil{return st,err}
            if ma3818Count{ma3818Bytes+=e.Size;ma3818Leaves++}
            continue
        }
'''+x)
x='register(r, repGTObjType(e.Kind), pl, 0)'
assert p.count(x)==1
p=p.replace(x,'register(r, repGTObjType(e.Kind), pl, int64(len(pl)), 0, nil)')
x='register(k, p.Entries[f.idx].Type, out, p.Entries[f.idx].Depth+1)'
assert p.count(x)==1
p=p.replace(x,'register(k, p.Entries[f.idx].Type, out, int64(len(out)), p.Entries[f.idx].Depth+1, nil)')
b.write_text(s[:lo]+p+s[hi:])
