from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2383'/'generate.py'),str(p)],check=True)
s=p.read_text()
a='var ma2383Refresh atomic.Bool\nvar ma2383Prices atomic.Uint64\n\n'
assert s.count(a)==1 and s.count('ma2383Refresh.Load() && ')==2 and s.count('ma2383Prices.Add(1)\n\t')==1
s=s.replace(a,'').replace('ma2383Refresh.Load() && ','').replace('ma2383Prices.Add(1)\n\t','')
p.write_text(s)
