from pathlib import Path
import subprocess,sys
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3412/generate.py'),*sys.argv[1:]],check=True)
b=Path(sys.argv[2]);s=b.read_text()
i=s.index('func txnUnitsOf(')
j=s.index('// readTxnUnits returns',i)
q=s[i:j];p='units = append(units, us...)'
assert q.count(p)==1
q=q.replace(p,'''if ma3423FirstRoster.Load() && len(units)==0 {
                units = us
            } else {
                units = append(units, us...)
            }''')
b.write_text(s[:i]+'var ma3423FirstRoster atomic.Bool\n\n'+q+s[j:])
