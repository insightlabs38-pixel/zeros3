from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) keepOpt(');b=s.index('// repTopCodec returns',a)
q=s[a:b]
old='''if mode&1!=0 && r.Form!=authFormRep {
        for _,p:=range r.Pieces {add(p.SHA,p.Len)}'''
assert q.count(old)==1
q=q.replace(old,'''if mode&1!=0 && r.Form!=authFormRep {
        if mode&4!=0 && len(r.Pieces)>1 {o.pieces=make([]int32,0,len(r.Pieces))}
        for _,p:=range r.Pieces {add(p.SHA,p.Len)}''')
old='''var off int64
		for k, p := range r.Pieces {
			o.units = append(o.units, rgUnit{off, off + p.Len, int32(k), int32(k + 1)})
			off += p.Len
		}'''
assert q.count(old)==1
q=q.replace(old,'''var off int64
        if mode&8!=0 && len(r.Pieces)>1 {
            o.units=make([]rgUnit,len(r.Pieces))
            for k,p:=range r.Pieces {
                o.units[k]=rgUnit{off,off+p.Len,int32(k),int32(k+1)}
                off+=p.Len
            }
        } else {
            for k,p:=range r.Pieces {
                o.units=append(o.units,rgUnit{off,off+p.Len,int32(k),int32(k+1)})
                off+=p.Len
            }
        }''')
p.write_text(s[:a]+q+s[b:])
