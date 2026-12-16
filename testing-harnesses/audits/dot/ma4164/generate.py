from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (m *repZSmatchModel) advance(")
j=s.index("func (m *repZSmatchModel) walk(",i+1)
p=s[i:j]
a0="\tfor ; m.ins < limit; m.ins++ {"
assert p.count(a0)==1
p=p.replace(a0,'''    // Compare one dispatch per advance with the per-bucket test shim.
    if ma4140Mode&64!=0{
        if m.labHeads==nil&&m.labHeadMap==nil{
            for ;m.ins<limit;m.ins++{
                i:=m.ins-v.base
                h:=m.hash(v.buf[i:])
                m.prev[uint32(m.ins)&m.mask]=m.head[h]
                m.head[h]=uint32(m.ins)+1
            }
            return
        }
        if m.labHeads!=nil&&!m.labHeadFold{
            mask:=uint32(len(m.labHeads)-1)
            for ;m.ins<limit;m.ins++{
                i:=m.ins-v.base
                h:=m.hash(v.buf[i:])
                k:=h*2654435761
                for{
                    p:=&m.labHeads[k&mask]
                    if p.pos==0||p.key==h{
                        m.prev[uint32(m.ins)&m.mask]=p.pos
                        p.pos,p.key=uint32(m.ins)+1,h
                        break
                    }
                    k++
                }
            }
            return
        }
    }
''' + a0)
s=s[:i]+p+s[j:]
old="p := m.ma4146Prev(m.hash(cur))"
assert s.count(old)==1
s=s.replace(old,'''h:=m.hash(cur)
    var p uint32
    if ma4140Mode&64!=0&&m.labHeads==nil&&m.labHeadMap==nil{
        p=m.head[h]
    }else{
        p=m.ma4146Prev(h)
    }''')
b.write_text(s)
