import sys
from pathlib import Path
from sys import argv
import subprocess
a,b,trial=map(Path,argv[1:])
subprocess.run([sys.executable,str(trial),str(a),str(b)],check=True)
s=b.read_text()
x='if ma4306Scratch && u.Records>=32768 && u.Records<=rawSampleIndexScratchMax {'
assert s.count(x)==1 and s.count('\n\t\tma4306Calls++\n')==1
s=s.replace(x,x.replace('ma4306Scratch && ','')).replace('\n\t\tma4306Calls++\n','\n')
assert 'ma4306' not in s
b.write_text(s)
