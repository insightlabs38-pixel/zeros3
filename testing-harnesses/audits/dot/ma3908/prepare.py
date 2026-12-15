from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
tmp=b.with_suffix('.3908.in')
subprocess.run([sys.executable,'ma3890/prepare.py',str(a),str(tmp)],check=True)
s=tmp.read_text().replace('MA3890','MA3908').replace('ma3890Mode','ma3908Mode')
tmp.unlink()
s=s.replace('exchange missed Pareto guard','exact selection missed Pareto guard')
b.write_text(s)
