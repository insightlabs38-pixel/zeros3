from pathlib import Path
import sys,subprocess
src,dst=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3720/generate.py'),str(src),str(dst)],check=True)
s=dst.read_text()
for old,new in [
 ('type ma3720Selection struct {','type zipColdSelection struct {'),
 ('*ma3720Selection)', '*zipColdSelection)'),
 ('var captured ma3720Selection','var captured zipColdSelection'),
 ('var p *ma3720Selection','var p *zipColdSelection'),
 ('if ma3720On && n>0 && n<=64<<10','if n>0 && n<=64<<10'),
 ('\n\t\tma3720Parses.Add(1)',''),
 ('}else{ma3720Reuse.Add(1)}','}'),
]:
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
assert "ma3720" not in s
dst.write_text(s)
