from pathlib import Path
import hashlib, subprocess, zipfile
d=Path(__file__).resolve().parent
subprocess.run(['python3',str(d.parent/'lr934'/'hydrate.py')],check=True)
out=d/'fixtures';out.mkdir(exist_ok=True)
for k,alias in [('text','sqlglot'),('binary','pydantic-core')]:
 with zipfile.ZipFile(d.parent/'lr934'/'fixtures'/(alias+'.whl')) as z:
  names=sorted(n for n in z.namelist() if n.endswith('.py' if k=='text' else '.so'))
  assert len(names)>0
  raw=b'\n'.join(z.read(n) for n in names)
 plain=out/(k+'.plain');compressed=out/(k+'.zst')
 plain.write_bytes(raw)
 subprocess.run(['zstd','-q','-f','-T1','-9','--long=22',str(plain),'-o',str(compressed)],check=True)
 print(k,len(raw),hashlib.sha256(raw).hexdigest(),compressed.stat().st_size,hashlib.sha256(compressed.read_bytes()).hexdigest())
