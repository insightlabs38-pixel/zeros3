from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess
import sys
owner=Path(sys.argv[1]).read_text()
a=owner.index('func (e *rgEval) projectedPackBytes(')
b=owner.index('\n}\n',a)+3
stock=owner[a:b]
with TemporaryDirectory() as d:
    f=Path(d)/'forecast.go'
    subprocess.run([sys.executable,'ma3130/generate.py',sys.argv[1],str(f)],check=True)
    s=f.read_text()
i=s.index('func (e *rgEval) projectedPackBytes(')
j=s.index('\n}\n',i)+3
new=s[i:j].replace('projectedPackBytes(', 'ma3131CorrectedPackBytes(',1)
stock=stock.replace('if e.layoutValid {','if ma3131CorrectTail {\n\t\treturn e.ma3131CorrectedPackBytes()\n\t}\n\tif e.layoutValid {',1)
Path(sys.argv[2]).write_text(owner[:a]+'var ma3131CorrectTail bool\n\n'+stock+'\n'+new+owner[b:])
