from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1701/generate.py",str(p)],check=True)
s=p.read_text()
o='''	if o.mark==nil && obs==nil {
		steps,err=s.appendHistoryReachSteps(steps)'''
assert s.count(o)==1
s=s.replace(o,'''	if ma1702Blocks && o.mark==nil && obs==nil {
		steps,err=s.appendHistoryReachSteps(steps)''')
a=s.index('func (s *Store) appendHistoryReachSteps(')
s=s[:a]+'var ma1702Blocks bool\n\n'+s[a:]
p.write_text(s)
