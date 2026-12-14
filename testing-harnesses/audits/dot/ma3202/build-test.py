from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3200/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text().replace('TestMA3200SharedPresenceHints','TestMA3202OfflinePackedPublication').replace('\n "runtime"','').replace('\n "time"','').replace('\n "testing"','\n "testing"\n "errors"')
s=s[:s.index(' dir:=filepath.Join(l.dir,rgPlanCacheDir)')]+(p/'ma3202/payload.in').read_text()+s[s.index('const ma3197OldCMake'):]
c.write_text(s)
