from pathlib import Path
import re, subprocess
p=Path(__file__).resolve().parent
root=p.parent
out=p/'src'/'zeros3.go'
base=(root/'recovery-df6970'/'src'/'zeros3.go').read_text()
blocks={}
for marker in ['rgProducerSource','rgProducerSums']:
 pat=re.compile(r'^// BEGIN '+marker+r'$.*?^// END '+marker+r'$',re.M|re.S)
 m=pat.search(base)
 assert m,marker
 blocks[marker]=(pat,m[0])
assert out.read_text()==base
tmp=p/'tmp'
for candidate in ['ma1179','ma1180','ma1181']:
 assert (root/candidate/'run.exit').read_text().strip()=='0'
 modified=(root/candidate/'src'/'zeros3.go').read_text()
 for pat,original in blocks.values():
  modified,n=pat.subn(lambda _m:original,modified,1)
  assert n==1
 normalized=tmp/(candidate+'-semantic.go')
 normalized.write_text(modified)
 diff=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(root/'recovery-df6970'/'src'/'zeros3.go'),str(normalized)],capture_output=True)
 assert diff.returncode==1 and diff.stdout
 assert all(m not in diff.stdout.decode() for m in ('BEGIN rgProducerSource','BEGIN rgProducerSums'))
 run=subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',str(out.parent)],input=diff.stdout,check=True)
