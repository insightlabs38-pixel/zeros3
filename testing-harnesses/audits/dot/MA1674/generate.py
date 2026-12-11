from pathlib import Path
import subprocess, sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1671/generate.py",str(p)],check=True)
s=p.read_text().replace('var ma1671Scratch bool\n\n','').replace('if ma1671Scratch && len(page.contents)>=16','if len(page.contents)>=16')
assert 'ma1671Scratch' not in s
s=s.replace('if s:=h; s!=nil && s.listRecordScratch!=nil && n<=64<<10 {\n\t\tp:=s.listRecordScratch','if h!=nil && h.listRecordScratch!=nil && n<=64<<10 {\n\t\tp:=h.listRecordScratch')
p.write_text(s)
