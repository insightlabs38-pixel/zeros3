from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3198/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
exact='''    if (kind=='D'||kind=='E') {
        if pack:=ma3197Shadow.Load();pack!=nil {b=pack.frame(p)}
    }'''
assert s.count(exact)==1
s=s.replace(exact,'''    if pack:=ma3197Shadow.Load();pack!=nil {b=pack.frame(p)}''')
b.write_text(s)
