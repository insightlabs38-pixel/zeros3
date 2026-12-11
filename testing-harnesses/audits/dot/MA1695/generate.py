from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1692/generate.py",str(p)],check=True)
s=p.read_text()
t='''	if ma1692History && o.mark==nil && obs==nil {'''
assert s.count(t)==1
s=s.replace(t,'''	ma1695HistStart:=time.Now()
'''+t)
a=s.index('\tma1695HistStart');b=s.index('// Stage 2: analyse',a)
s=s[:b]+'''	ma1695HistoryNS=time.Since(ma1695HistStart).Nanoseconds()
	'''+s[b:]
s=s.replace('var ma1692History bool','var ma1692History bool\nvar ma1695HistoryNS int64')
p.write_text(s)
