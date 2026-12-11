from pathlib import Path
import difflib, subprocess
p=Path(__file__).resolve().parent
q=p.parent
a=(q/'recovery-df6970/src/zeros3.go').read_text()
b=(q/'ma1330/src/zeros3.go').read_text()
for tag in ('rgProducerSource','rgProducerSums'):
    lo='// BEGIN '+tag
    hi='// END '+tag
    i=a.index(lo);j=a.index(hi,i)
    k=b.index(lo);l=b.index(hi,k)
    b=b[:k]+a[i:j]+b[l:]
delta=''.join(difflib.unified_diff(a.splitlines(keepends=True),b.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go'))
assert '// BEGIN rgProducer' not in delta
out=p/'src/zeros3.go'
out.write_text((q/'recovery-df7172/src/zeros3.go').read_text())
rec=subprocess.run(['patch','--batch','--fuzz=0','-p1'],cwd=out.parent,input=delta,text=True,check=True,capture_output=True)
(p/'raw/semantic-port.log').write_text(rec.stdout)
(p/'semantic-delta-from-ma1330.patch').write_text(delta)
t=(q/'ma1330/src/ma1330_test.go').read_text().replace('MA1330Integrated','MA1332Integrated')
(p/'src/ma1332_test.go').write_text(t)
