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
stock=stock.replace('projectedPackBytes(', 'ma3131StockPackBytes(',1)
header="""
var ma3131CorrectTail bool
var ma3131SamePlan [4]int64

func (e *rgEval) projectedPackBytes()(int64,int64) {
    if ma3131CorrectTail { return e.ma3131CorrectedPackBytes() }
    return e.ma3131StockPackBytes()
}
"""
body=owner[:a]+header+stock+'\n'+new+owner[b:]
anchor='\trep.Planned = e.state(pol.Algorithm, true)'
assert body.count(anchor)==1
body=body.replace(anchor,anchor+"""
    if pol.JointPlacement {
        ref, alt := *e, *e
        ref.layoutValid,alt.layoutValid=false,false
        rp,rw:=ref.ma3131StockPackBytes()
        ap,aw:=alt.ma3131CorrectedPackBytes()
        ma3131SamePlan=[4]int64{rp,rw,ap,aw}
    }""",1)
Path(sys.argv[2]).write_text(body)
