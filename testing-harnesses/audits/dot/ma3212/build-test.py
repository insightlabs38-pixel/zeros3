from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
s=subprocess.check_output(['gofmt',str(a)],text=True).split("func TestMA3191WarmGraph")[0]
s=s.replace('\n\t"runtime"','\n\t"runtime"\n\t"runtime/pprof"\n\t"crypto/sha256"\n\t"fmt"') if '"runtime"' not in s else s.replace('\n\t"runtime"','\n\t"runtime"\n\t"runtime/pprof"')
s=s.replace('\n\t"time"','')
c.write_text(s+b.read_text())
