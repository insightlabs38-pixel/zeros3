from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3388/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
assert s.count('var ma3388RecheckDebt atomic.Bool\n\n')==1
assert s.count('ma3388RecheckDebt.Load() && s.nsDebtDue()')==1
s=s.replace('var ma3388RecheckDebt atomic.Bool\n\n','').replace('ma3388RecheckDebt.Load() && s.nsDebtDue()','s.nsDebtDue()')
assert 'ma3388' not in s
b.write_text(s)
