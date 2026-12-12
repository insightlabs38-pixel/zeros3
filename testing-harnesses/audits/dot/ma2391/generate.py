from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2386'/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('var ma2386Mode atomic.Uint32');b=s.index('func ma2386Compact(',a);z=s.index('// The byte mode prices',b)
q=s[b:z].replace('func ma2386Compact(','func maintMergeSmall(').replace('rep *MaintReport, rolling bool','rep *MaintReport')
i=q.index('        var bytes int64\n')
j=q.index('            if bytes<bestBytes',i)
q=q[:i]+'''        for i:=0;i+smallMergeFanIn<=len(order);i++ {
            var bytes int64
            for _,d:=range order[i:i+smallMergeFanIn]{bytes+=us[d.pos].Size}
'''+q[j:]
assert 'rolling' not in q and 'ma2386' not in q
p.write_text(s[:a]+q+s[z:])
