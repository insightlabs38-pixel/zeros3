from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2255/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func planRemoteObjects(');z=s.index('\n// remoteBundleTrailer',a);q=s[a:z]
needle='\n\treturn groups\n'
assert q.count(needle)==1
q=q.replace(needle,'\n ma2260Groups=groups'+needle)
p.write_text(s[:a]+'var ma2260Groups [][]offloadMember\n'+q+s[z:])
