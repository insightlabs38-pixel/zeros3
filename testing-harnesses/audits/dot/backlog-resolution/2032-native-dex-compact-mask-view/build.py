from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();i=s.index('func repDXEncodeAt(');j=s.index('\nfunc ',i+10); # function ends before next top-level function
# Ensure the section contains the only two exact window constructors in the DEX encoder.
q=s[i:j]
assert q.count('repIXNewWindowView(')==2 and q.count('patches := make([]repIXPatch, slotCount)')==1
n=q.replace('patches := make([]repIXPatch, slotCount)','patches := make([]repDXcompactMask, slotCount)').replace('patches[patchIndex] = repIXPatch{Off: s.Off, Len: s.Len, Bytes: b}','p,e:=repDXcompactMaskOf(s.Off,s.Len,b);if e!=nil{return e};patches[patchIndex]=p').replace('repIXNewWindowView(', 'repDXNewCompactView(')
o=s[:i]+(d/'compact-core.txt').read_text()+'\n'+n+s[j:]
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock-oracle.txt').write_text(q.replace('func repDXEncodeAt(', 'func repDXEncodeStock2032(',1))
