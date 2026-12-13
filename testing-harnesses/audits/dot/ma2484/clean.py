from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2481/generate.py',str(p)],check=True)
s=p.read_text()
for old,new in [
 ('var ma2481OnlyWhole bool\nvar ma2481Observe func(*reachabilityResult)\n\n',''),
 ('deep && ma2481OnlyWhole && testHook == nil','deep && testHook == nil'),
 ('\t\tif ma2481Observe!=nil {ma2481Observe(&rr)}\n',''),
 ('if !v.loaded || !v.ok {return false} // the merge','if v==nil || !v.loaded || !v.ok {return false} // the merge'),
]:
 assert s.count(old)==1,old
 s=s.replace(old,new)
p.write_text(s)
