from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3844/generate.py",str(a),str(b)],check=True)
s=b.read_text().replace("ma3844Mode","ma3858Mode")
lo=s.index('type authRepBody struct');hi=s.index('\n}',lo)
s=s[:hi]+'\n\tma3858Last [32]byte\n\tma3858Data []byte'+s[hi:]
lo=s.index('func (b *authRepBody) readSeek(');hi=s.index('func (b *authRepBody) ReadAt(',lo)
p=s[lo:hi].replace('ma3858Mode==3','ma3858Mode>=3')
x='read,err:=repRangeReader(call,off,want)'
assert p.count(x)==1
p=p.replace(x,'''if ma3858Mode==4 {
       src.last,src.lastD=b.ma3858Last,b.ma3858Data
    }
    '''+x)
x='\tif int64(len(buf)) != want {'
assert p.count(x)==1
p=p.replace(x,'''    if ma3858Mode==4 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
        if src.lastD!=nil && cap(src.lastD)<=256<<10 {
            b.ma3858Last,b.ma3858Data=src.last,src.lastD
        } else {b.ma3858Data=nil}
    }
'''+x)
b.write_text(s[:lo]+p+s[hi:])
