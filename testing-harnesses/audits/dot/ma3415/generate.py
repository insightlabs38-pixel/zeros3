from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as td:
  p=Path(td)/"multipart.go"
  q=Path(td)/"busy.go"
  for stage,src,out in (("ma3392",a,p),("ma3411",p,q),("ma3394",q,b)):
    subprocess.run([sys.executable,str(r/stage/'generate.py'),str(src),str(out)],check=True)
