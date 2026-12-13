from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for q in ('ma2503/clean.py','ma2499/generate.py'):
 subprocess.run([sys.executable,q,str(p)],check=True)
s=p.read_text()
for a,b in [
 ('var ma2499LowMemory bool\nvar ma2499Observe func([]snapshotDescriptorV1)\n\n',''),
 ('\tif ma2499Observe!=nil{ma2499Observe(valid)}\n',''),
 ('live[digest] = struct{}{} }, !ma2499LowMemory)','live[digest] = struct{}{} }, false)'),
]:
 assert s.count(a)==1,a
 s=s.replace(a,b)
p.write_text(s)
