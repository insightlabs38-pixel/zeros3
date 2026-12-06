from pathlib import Path
import sys,re
s=Path(sys.argv[1]).read_text();a=s.index('type repTCReader struct');b=s.index('// ---- Q10 DRAFT',a);s=s[a:b]
for old,new in [('repTCReader','ma98RefReader'),('repTCNewReader','ma98RefNew'),('repTCunzig32','ma98RefZ32'),('repTCunzig64','ma98RefZ64'),('repTCvalidElem','ma98RefValid')]:
 s=re.sub(r'\b'+old+r'\b',new,s)
Path(sys.argv[2]).write_text('package main\nimport "fmt"\n'+s)
