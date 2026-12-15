from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3386/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
assert s.count('var ma3386MPUDebt atomic.Bool\n')==1
s=s.replace('var ma3386MPUDebt atomic.Bool\n','')
s=s.replace('ma3386MPUDebt.Load() && ','').replace('ma3386AfterMultipart','nsMultipartDebtApplied')
assert 'ma3386' not in s
b.write_text(s)
