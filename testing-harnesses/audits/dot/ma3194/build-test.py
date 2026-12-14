from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3192/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text().replace('\n\t"sync"','').replace('\n\t"net/http"','')
c.write_text(s)
