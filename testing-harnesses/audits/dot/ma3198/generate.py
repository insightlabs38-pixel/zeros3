from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3197/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
lo=s.index('    f,err:=os.Open(p)\n    var b []byte\n    shadow:=false')
hi=s.index('\n    payload,ok:=rgPlanCacheOpen(b,kind,k)',lo)
s=s[:lo]+'''    var b []byte
    var err error
    if (kind=='D'||kind=='E') {
        if pack:=ma3197Shadow.Load();pack!=nil {b=pack.frame(p)}
    }
    shadow:=b!=nil
    if !shadow{
        f,e:=os.Open(p)
        if e!=nil{return nil}
        b,err=io.ReadAll(io.LimitReader(f,rgPlanCacheEntry+1))
        f.Close()
    }'''+s[hi:]
b.write_text(s)
