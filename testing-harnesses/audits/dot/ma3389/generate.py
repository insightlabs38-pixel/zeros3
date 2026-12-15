from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3383/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='var ma3383CoverageMode atomic.Int32'
assert s.count(p)==1
s=s.replace(p,p+'\nvar ma3389Reads, ma3389Bytes atomic.Int64')
p='if _,err:=jl.ReadAt(w.win,u.off);err!=nil {'
assert s.count(p)==1
s=s.replace(p,'''ma3389Reads.Add(1)
        ma3389Bytes.Add(int64(len(w.win)))
        '''+p)
b.write_text(s)
