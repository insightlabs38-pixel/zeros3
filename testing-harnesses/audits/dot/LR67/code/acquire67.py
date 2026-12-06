from pathlib import Path
import hashlib,io,sys,urllib.request,zipfile
from concurrent.futures import ThreadPoolExecutor
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
families={'System.Reflection.Metadata':('9.0.4','10.0.3','10.0.4'),'System.Memory':('4.6.0','4.6.2','4.6.3'),'Microsoft.CodeAnalysis.Common':('4.12.0','4.13.0','4.14.0')}
def grab(item):
 name,v=item
 dll='Microsoft.CodeAnalysis' if name=='Microsoft.CodeAnalysis.Common' else name
 url=f'https://api.nuget.org/v3-flatcontainer/{name.lower()}/{v}/{name.lower()}.{v}.nupkg'
 with urllib.request.urlopen(url, timeout=30) as resp:
  z=resp.read(30<<20)
 entry=f'lib/netstandard2.0/{dll}.dll'
 with zipfile.ZipFile(io.BytesIO(z)) as arch:b=arch.read(entry)
 f=f'{name}-{v}.dll'
 (out/f).write_bytes(b)
 return '\t'.join([f,url,entry,str(len(z)),hashlib.sha256(z).hexdigest(),str(len(b)),hashlib.sha256(b).hexdigest()])
print('file\turl\tentry\tarchive_B\tarchive_sha256\tdll_B\tdll_sha256')
with ThreadPoolExecutor(4) as t:
 for a in t.map(grab,[(name,v) for name,vs in families.items() for v in vs]):print(a,flush=True)
