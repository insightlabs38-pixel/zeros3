from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3922/generate.py',str(a),str(b)],check=True)
s=b.read_text()
i=s.index('type authCtx struct {')
s=s[:i]+c.read_text()+'\n'+s[i:]
x='type authCtx struct {'
assert s.count(x)==1
s=s.replace(x,x+'\n ma3930Held [4]ma3930Extent\n')
l=s.index('type storeRepSource struct');h=s.index('// repCodecTrace',l)
s=s[:h].replace('type storeRepSource struct {','type storeRepSource struct {\n ma3930Owner *authCtx\n',1)+s[h:]
l=s.index('func (src *storeRepSource) chunk(');h=s.index('// Prefetch fetches',l)
p=s[l:h];x='\tif d, ok := src.mem[sum]; ok {'
assert p.count(x)==1
p=p.replace(x,'''    if src.ma3930Owner!=nil {
       if data:=src.ma3930Owner.ma3930Get(sum);data!=nil{
          data,err:=repChunkLength(sum,data,length)
          if err==nil{src.last,src.lastD=sum,data}
          return data,err
       }
    }
'''+x)
s=s[:l]+p+s[h:]
l=s.index('func (b *authRepBody) readSeek(');h=s.index('func (b *authRepBody) ReadAt(',l)
p=s[l:h]
x='    if ma3858Mode>=5 {'
assert p.count(x)==1
p=p.replace(x,'''    if ma3858Mode==7 {src.ma3930Owner=b.c}
    if ma3858Mode==5||ma3858Mode==6 {''')
x='    if ma3858Mode==6 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {'
assert p.count(x)==1
p=p.replace(x,'''    if ma3858Mode==7 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
       b.c.ma3930Remember(src.last,src.lastD)
    }
'''+x)
b.write_text(s[:l]+p+s[h:])
