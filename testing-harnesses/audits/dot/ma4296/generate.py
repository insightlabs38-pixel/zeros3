from pathlib import Path
import subprocess,sys,tempfile
a,b,stock,baseline=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4296-numeric-') as tmp:
    p=Path(tmp)/'moded.go'
    subprocess.run([sys.executable,str(baseline),str(a),str(p),str(stock)],check=True)
    s=p.read_text()
for part in ('ma4286Mode&1 != 0 && ','ma4286Mode&2 != 0 && '):
    assert s.count(part)==1
    s=s.replace(part,'')
# Keep the incumbent helper itself unchanged for narrowed and other
# modes, so no new call or inlining boundary applies to their hot path.
orig=a.read_text()
x='func ncNumcoreApplyResidual('
i=orig.index(x)
j=orig.index('\n}',i)+2
old=orig[i:j]
i=s.index(x)
j=s.index('\n}',s.index('func ncNumcoreApplyResidualInto(',i))+2
s=s[:i]+old+"""

func ncNumcoreApplyExactKeyInto(w int, resid,pred,dst []byte) {
	if w==4 {
		for i:=0;i<len(resid);i+=4 {
			r,p:=binary.LittleEndian.Uint32(resid[i:]),binary.LittleEndian.Uint32(pred[i:])
			binary.LittleEndian.PutUint32(dst[i:],ncNumcore_unkey4(ncNumcore_key4(p)+ncNumcore_unzigzag4(r)))
		}
		return
	}
	for i:=0;i<len(resid);i+=2 {
		r,p:=binary.LittleEndian.Uint16(resid[i:]),binary.LittleEndian.Uint16(pred[i:])
		binary.LittleEndian.PutUint16(dst[i:],ncNumcore_unkey2(ncNumcore_key2(p)+ncNumcore_unzigzag2(r)))
	}
}
"""+s[j:]
assert s.count('len(pred) == len(dst) && w == u {')==1
s=s.replace('len(pred) == len(dst) && w == u {','len(pred) == len(dst) && w == u && (w == 2 || w == 4) {')
assert s.count('ncNumcoreApplyResidualInto(ncNumcoreRKey, w, resid, pred, dst)')==1
s=s.replace('ncNumcoreApplyResidualInto(ncNumcoreRKey, w, resid, pred, dst)','ncNumcoreApplyExactKeyInto(w, resid, pred, dst)')
b.write_text(s)
stock.write_text(stock.read_text().replace('ma4286StockRebuild','ma4296StockRebuild'))
