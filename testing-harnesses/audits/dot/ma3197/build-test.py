from pathlib import Path
import sys,subprocess
a,b,c=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'lr873/build-test.py'),str(a),str(p/'lr873/payload.in'),str(c)],check=True)
s=c.read_text().split('func TestLR873RealCacheBlocks')[0]
s=s.replace('\n "encoding/json"','').replace('\n "sync"','').replace('\n "testing"','\n "testing"\n "runtime"\n "time"')
c.write_text(s+(p/'lr873/payload.in').read_text()+b.read_text())
