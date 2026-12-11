from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for n in (1693,1688,1694):
 subprocess.run([sys.executable,f"ma{n}/generate.py",str(p)],check=True)
s=p.read_text().replace('var ma1686Trial bool\n\n','').replace('var ma1694Stack bool\n\n','')
s=s.replace('if ma1686Trial && o.mark==nil && obs==nil','if o.mark==nil && obs==nil')
s=s.replace('if ma1694Stack && v.from<0','if v.from<0').replace('ma1686CurrentSteps','currentReachSteps')
assert 'ma1686' not in s and 'ma1694' not in s
p.write_text(s)
