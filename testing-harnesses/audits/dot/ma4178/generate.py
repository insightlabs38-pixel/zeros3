from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def part(start,stop,fn):
    global s
    i=s.index(start)
    j=s.index(stop,i+len(start))
    s=s[:i]+fn(s[i:j])+s[j:]
def once(p,x,y):
    assert p.count(x)==1,(x,p.count(x))
    return p.replace(x,y)
part('type repZSmatchModel struct', '// Port source:',lambda p:once(p,'prev   []uint32',
    'sparse []ma4178entry\n\tprobe int\n\tprev []uint32'))
part('func repZSnewMatchModelBounded(', 'func (m *repZSmatchModel) hash(',lambda p:once(p,
    'return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}',
    '''
    m:=&repZSmatchModel{window:window,hbits:hb,prev:make([]uint32,size),mask:size-1,lo:math.MaxInt64}
    if probe:=int(ma4178Probe.Load());probe>0&&complete>0&&complete<=384<<10{
        slots:=uint32(1)
        for int64(slots)<2*complete{slots<<=1}
        if int64(slots)*8 <= int64(2)<<hb {
            m.sparse=make([]ma4178entry,slots);m.probe=probe
            return m
        }
    }
    m.head=make([]uint32,1<<hb)
    return m
'''))
part('func (m *repZSmatchModel) advance(', '// walk visits',lambda p:once(p,'for ; m.ins < limit; m.ins++ {','''
    if tab:=m.sparse;tab!=nil{
        mask:=uint32(len(tab)-1)
        for ;m.ins<limit;m.ins++{
            i:=m.ins-v.base
            h:=m.hash(v.buf[i:])
            key:=ma4178Key(h)
            found:=false
            for n:=0;n<m.probe;n++{
                item:=&tab[(key+uint32(n))&mask]
                if item.pos==0||item.hash==h{
                    m.prev[uint32(m.ins)&m.mask]=item.pos
                    item.hash,item.pos=h,uint32(m.ins)+1
                    found=true
                    break
                }
            }
            if !found {
               m.head=make([]uint32,1<<m.hbits)
               for _,item:=range tab{
                   if item.pos!=0{m.head[item.hash]=item.pos}
               }
               m.sparse=nil
               ma4178Fallbacks.Add(1)
               break // process this same position on the original dense loop
            }
        }
    }
    for ; m.ins < limit; m.ins++ {'''))
part('func (m *repZSmatchModel) walk(', 'func repZSlce(',lambda p:once(p,'p := m.head[m.hash(cur)]','''
    h:=m.hash(cur)
    var p uint32
    if tab:=m.sparse;tab!=nil{
        mask:=uint32(len(tab)-1)
        key:=ma4178Key(h)
        for n:=0;n<m.probe;n++{
            a:=tab[(key+uint32(n))&mask]
            if a.pos==0{break}
            if a.hash==h{p=a.pos;break}
        }
    }else{p=m.head[h]}
''')+'''
type ma4178entry struct{hash,pos uint32}
func ma4178Key(h uint32)uint32{
  v:=h*0x9e3779b9
  return v^(v>>16)
}
''')
b.write_text(s)
