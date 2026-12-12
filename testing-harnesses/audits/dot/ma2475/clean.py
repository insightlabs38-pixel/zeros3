from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2467/generate.py',str(p)],check=True)
s=p.read_text()
for old,new in [
 ('var ma2467Align bool\nvar ma2467Adjust atomic.Uint64\n\n',''),
 ('if f.seed && ma2467Align {','if f.seed {'),
 ('\t\tif alt != size { ma2467Adjust.Add(1) }\n',''),
]:
 assert s.count(old)==1,old
 s=s.replace(old,new)
p.write_text(s.replace('ma2467SeedSize','seededScanWindowSize'))
