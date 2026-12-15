from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3844/generate.py",str(a),str(b)],check=True)
s=b.read_text().replace("ma3844Mode","ma3850Mode")
lo=s.index('type authRepBody struct');hi=s.index('\n}',lo)
s=s[:hi]+'\n\tma3850SeekWork int64'+s[hi:]
lo=s.index('func (b *authRepBody) readSeek(');hi=s.index('func (b *authRepBody) ReadAt(',lo)
p=s[lo:hi].replace('ma3850Mode==3','ma3850Mode>=3')
x='''	b.c.pmu.Lock()
	b.c.fetched += src.stats.LogicalBytes'''
assert p.count(x)==1
p=p.replace(x,'''    if ma3850Mode>=4 && b.rec.Size <= repMaxInspect && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
        denom:=int64(16)
        if ma3850Mode==5 {denom=4}
        limit:=max(1,b.rec.Size/denom)
        work:=src.stats.LogicalBytes
        if work>=limit-b.ma3850SeekWork {
            b.noSeek=true
        } else {
            b.ma3850SeekWork+=work
        }
    }
'''+x)
b.write_text(s[:lo]+p+s[hi:])
