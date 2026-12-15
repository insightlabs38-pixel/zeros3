from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3858/generate.py",str(a),str(b)],check=True)
s=b.read_text()
x='type authCtx struct {'
assert s.count(x)==1
s=s.replace(x,x+'''
    // MA3878: protected by pmu; source still independently owns authentication.
    ma3878Last [32]byte
    ma3878Data []byte
''')
x='''if ma3858Mode==4 {
       src.last,src.lastD=b.ma3858Last,b.ma3858Data
    }'''
assert s.count(x)==1
s=s.replace(x,x+'''
    if ma3858Mode==5 {
      b.c.pmu.Lock()
      src.last,src.lastD=b.c.ma3878Last,b.c.ma3878Data
      b.c.pmu.Unlock()
    }
''')
x='''    if ma3858Mode==4 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {'''
assert s.count(x)==1
s=s.replace(x,'''    if ma3858Mode==5 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
      b.c.pmu.Lock()
      if src.lastD!=nil && cap(src.lastD)<=256<<10 {b.c.ma3878Last,b.c.ma3878Data=src.last,src.lastD}
      b.c.pmu.Unlock()
    }
'''+x)
b.write_text(s)
