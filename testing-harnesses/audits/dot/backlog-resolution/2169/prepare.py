from pathlib import Path
import hashlib,json
from packaging.version import Version,InvalidVersion
from packaging.specifiers import Specifier
from packaging.utils import parse_wheel_filename
b=Path('/tmp/zs-resume/studies/1937/wheels')
rows=[]
for f in sorted(b.glob('*.whl')):
 n,v,_,_=parse_wheel_filename(f.name); r='.'.join(map(str,v.release))+'.0'
 if v.epoch:r=f'{v.epoch}!'+r
 if v.pre:r+='.'+{'a':'alpha','b':'beta','rc':'preview'}[v.pre[0]]+'.'+str(v.pre[1])
 if v.post is not None:r+='.rev.'+str(v.post)
 if v.dev is not None:r+='.dev.'+str(v.dev)
 if v.local:r+='+'+v.local
 assert Version(r)==v and str(v)!=r
 rows.append(dict(name=str(n),version=str(v),alias=r,file=f.name,sha=hashlib.sha256(f.read_bytes()).hexdigest()))
vals=['1','1.0','1.0.0','v01.00','1.0+local','1.0+LOCAL','1.0+foo.001','1.0+foo-1','1.0+foo001','1.0-alpha','1.0a0','1.0preview2','1.0rc2','1.0c2','1.0.post','1.0-0','1.0.rev0','1.0.dev','1.0.dev0','1!1','01!1.0.0','0!1.0','123456789012345678901.0','1.0.post0.dev0','1.0.dev1','1.0+1','1.0+01']
vals.extend(x for p in rows for x in (p['version'],p['alias']))
pairs=[]
for a in vals:
 for b in vals:
  pairs.append(dict(a=a,b=b,eq=Version(a)==Version(b),match=Specifier('=='+b).contains(a,prereleases=True)))
p=Path('/tmp/zs-resume/studies/2169')
(p/'manifest.json').write_text(json.dumps(rows,indent=2));(p/'version-oracle.json').write_text(json.dumps(pairs,separators=(',',':')))
print(len(rows),len(pairs))
