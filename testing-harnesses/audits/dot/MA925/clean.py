from pathlib import Path
import difflib
import re
import subprocess
a=Path(__file__).resolve().parent
root=a.parent
pristine=(root/'ma879/pristine/zeros3.go').read_text()
mark=re.compile(r'^// BEGIN rgProducerSource$.*?^// END rgProducerSource$',re.M|re.S)
stamps=mark.findall(pristine)
assert len(stamps)==1
target=a/'source/zeros3.go'
target.write_text(pristine)
for n,stage in [(907,'qualify'),(909,'recovery'),(911,'qualify'),(919,'qualify')]:
 p=root/f'ma{n}'
 assert (p/f'{stage}.exit').read_text().strip()=='0'
 src=p/'source/zeros3.go'
 if not src.exists():raise FileNotFoundError(src)
 s=src.read_text()
 assert len(mark.findall(s))==1,(src,'multiple producer stamps')
 s=mark.sub(lambda m:stamps[0],s)
 d=''.join(difflib.unified_diff(pristine.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go',n=3))
 assert d and 'rgProducerSource' not in d
 f=a/'parts'/f'ma{n}-without-stamp.patch';f.write_text(d)
 subprocess.run(['patch','--batch','--fuzz=0','-s','-d',str(a/'source'),'-p1'],stdin=f.open('rb'),check=True)
stamped=target.read_text()
assert mark.findall(stamped)==stamps
