import pathlib,sys,os,re,json,struct,subprocess,hashlib
from hashes import *
base=pathlib.Path(sys.argv[1]);tools=base/'zs-extfs3383/root';p=base/'zs-extfs3390/extent-htree.img'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu')
def debug(cmd):return subprocess.check_output([str(tools/'usr/sbin/debugfs'),'-R',cmd,str(p)],env=env,stderr=subprocess.DEVNULL).decode()
with p.open('rb')as f:f.seek(1024+0xec);seed=struct.unpack('<4I',f.read(16))
q=debug('htree_dump /bigdir')
pairs=re.findall(r'\d+\s+0x([0-9a-f]+)-([0-9a-f]+)\s+\(\d+\)\s+(entry-\d+\.dat)',q)
assert len(pairs)==1536
for a,b,name in pairs:assert hashname(name.encode(),1,seed)==(int(a,16),int(b,16))
control=[]
for version in range(6):
 for name in ['a','été','漢字','x'*31,'x'*32,'x'*33,'prefix-'+('é'*43),'z'*255]:
  a,b=hashname(name.encode(),version,seed);out=debug(f'dx_hash -h {version} -s aba0f8c2-61ae-4ec3-868f-11d7daf74a31 {name}');match=re.search(r'is 0x([0-9a-f]+) \(minor 0x([0-9a-f]+)\)',out);assert match and (a,b)==tuple(int(x,16)for x in match.groups()),(version,name,a,b,out)
  control.append(dict(version=version,length=len(name.encode()),major=f'{a:08x}',minor=f'{b:08x}'))
print(json.dumps(dict(actual_directory_pairs=len(pairs),external_controls=len(control),controls=control,linux_source_sha=hashlib.sha256((base/'zs-ext-hash3394/hash.c').read_bytes()).hexdigest(),seed_words=list(seed)),indent=2))
