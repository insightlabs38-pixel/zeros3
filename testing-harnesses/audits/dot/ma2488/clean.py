from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2487/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('var ma2487Share bool');b=s.index('\n// =============================================================================',a)
f=s[a:b]
for old,new in [
 ('var ma2487Share bool\nvar ma2487Aliased,ma2487Fresh atomic.Uint64\n\n',''),
 ('ma2487Share && len(p.reads)','len(p.reads)'),
 ('\t\tvar n uint64\n\t\tfor _,v:=range followers{n+=uint64(len(v))}\n\t\tma2487Aliased.Add(n)\n',''),
 ('\tma2487Fresh.Add(uint64(len(p.reads)))\n',''),
]:
 assert f.count(old)==1,old
 f=f.replace(old,new)
s=s[:a]+f+s[b:]
p.write_text(s.replace('ma2487Distinct','distinct'))
