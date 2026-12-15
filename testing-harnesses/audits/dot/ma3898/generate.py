from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3878/generate.py",str(a),str(b)],check=True)
s=b.read_text()
x='ma3878Data []byte'
assert s.count(x)==1
s=s.replace(x,x+'''
    ma3898Last [32]byte
    ma3898Data []byte
''')
x='	lastD []byte'
assert s.count(x)>0
l=s.index('type storeRepSource struct');h=s.index('// repCodecTrace',l)
p=s[l:h];assert p.count(x)==1
p=p.replace(x,x+'''
    ma3898Last [32]byte
    ma3898Data []byte
''')
s=s[:l]+p+s[h:]
l=s.index('func (src *storeRepSource) chunk(');h=s.index('// Prefetch fetches',l)
p=s[l:h]
x='''	if d, ok := src.mem[sum]; ok {'''
assert p.count(x)==1
p=p.replace(x,'''    if src.ma3898Data!=nil && src.ma3898Last==sum {
        data,err:=repChunkLength(sum,src.ma3898Data,length)
        if err==nil {src.last,src.lastD=sum,data}
        return data,err
    }
'''+x)
s=s[:l]+p+s[h:]
l=s.index('func (b *authRepBody) readSeek(');h=s.index('func (b *authRepBody) ReadAt(',l)
p=s[l:h]
x='''    if ma3858Mode==5 {
      b.c.pmu.Lock()
      src.last,src.lastD=b.c.ma3878Last,b.c.ma3878Data
      b.c.pmu.Unlock()
    }'''
assert p.count(x)==1
p=p.replace(x,x.replace('ma3858Mode==5','ma3858Mode>=5').replace('      b.c.pmu.Unlock()', '''      if ma3858Mode==6 {src.ma3898Last,src.ma3898Data=b.c.ma3898Last,b.c.ma3898Data}
      b.c.pmu.Unlock()'''))
x='''    if ma3858Mode==5 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {'''
assert p.count(x)==1
p=p.replace(x,'''    if ma3858Mode==6 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
      b.c.pmu.Lock()
      b.c.ma3898Remember(src.last,src.lastD)
      b.c.pmu.Unlock()
    }
'''+x)
p='''// ma3898Remember is called with pmu held.
func (c *authCtx) ma3898Remember(id [32]byte, data []byte) {
    if data==nil || cap(data)>256<<10 {return}
    if c.ma3878Data!=nil && c.ma3878Last==id {return}
    c.ma3898Last,c.ma3898Data=c.ma3878Last,c.ma3878Data
    c.ma3878Last,c.ma3878Data=id,data
    if cap(c.ma3878Data)+cap(c.ma3898Data)>256<<10 {c.ma3898Data=nil}
}

'''+p
b.write_text(s[:l]+p+s[h:])
