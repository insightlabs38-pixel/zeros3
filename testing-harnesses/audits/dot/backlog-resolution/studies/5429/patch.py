from pathlib import Path
import sys,subprocess
p=Path(sys.argv[1]);root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'5425/patch.py'),str(p)],check=True)
s=p.read_text()
a='m.most>=bagDefaultSpill||m.limit<1<<20'
b='m.most>=bagDefaultSpill||m.most/8>m.limit||m.limit<1<<20'
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('A tighter-than-default physical spill allowance favors compact immutable','A constrained physical spill allowance (within eight memory budgets) favors compact immutable')
p.write_text(s)
