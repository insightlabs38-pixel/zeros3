from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/2009/final/zeros3.go').read_text();o=s
a='type ZarrViewResult struct {';assert o.count(a)==1;o=o.replace(a,(d/'inner-core.txt').read_text()+'\n'+a+'\nInnerPresent,InnerMissing uint64\nIndexBytes,IndexReadBytes int64',1)
a='start, end := make([]int64, n), make([]int64, n)';assert o.count(a)==1
o=o.replace(a,'for i,z:=range l.Shape { if g[i]>0&&lo[i]>=0&&hi[i]>lo[i]&&hi[i]<=z&&(lo[i]%g[i]!=0||hi[i]%g[i]!=0&&hi[i]!=z){return s.zarrInnerView(ctx,r,tree,prefix,dest,l,raw,lo,hi)} }\n'+a,1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
