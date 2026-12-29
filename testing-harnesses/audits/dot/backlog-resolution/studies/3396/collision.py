import pathlib,sys,struct,json,hashlib,os,subprocess,re,shutil,tempfile
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3394'))
from hashes import *
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-collision3396';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a,ok=(0,)):
 r=subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True);assert r.returncode in ok;return r.stdout.decode()
seed=struct.unpack('<4I',bytes.fromhex('aba0f8c261ae4ec3868f11d7daf74a31'));prefix=b'x'*192;st=list(seed);probe=prefix+b'00000000'
for i in range(0,192,32):st=md4half(st,words(probe[i:],8,True))
def name(i):return prefix+f'{i:08x}'.encode()
def major(i):return final(md4half(st,words(f'{i:08x}'.encode(),8,True))[1])
seen={};pair=None
for i in range(200000):
 h=major(i)
 if h in seen:pair=(seen[h],i,h);break
 seen[h]=i
assert pair is not None
a,b,h=pair;assert hashname(name(a),1,seed)[0]==hashname(name(b),1,seed)[0]==h
before=[i for k,i in sorted(seen.items()) if k<h][-48:]
after=[i for k,i in sorted(seen.items()) if k>h][:48]
assert len(before)>20 and len(after)>25
def generate(folder):
 src=folder/'source';src.mkdir()
 for n in range(10,21):
  dr=src/f'd{n}';dr.mkdir()
  for i in before[-n:]+[a,b]+after[:35]:(dr/name(i).decode()).touch()
 image=folder/'collision.img';image.touch();os.truncate(image,64<<20)
 call('mke2fs','-q','-F','-t','ext4','-b','4096','-U','1647f804-5c53-4072-9f09-22ce382caf30','-E','lazy_itable_init=0,lazy_journal_init=0,hash_seed=aba0f8c2-61ae-4ec3-868f-11d7daf74a31','-d',src,image)
 # Normalize generated source inode metadata, then reindex and normalize superblock clocks.
 cmd=folder/'normalize.txt';lines=[]
 for path in ['/','/lost+found']+['/'+str(x.relative_to(src)) for x in sorted(src.rglob('*'))]:
  for k in ('atime','mtime','ctime','crtime'):lines.append(f'set_inode_field {path} {k} @1610000000')
  for k in ('atime_extra','mtime_extra','ctime_extra','crtime_extra'):lines.append(f'set_inode_field {path} {k} 0')
  for k in ('uid','gid'):lines.append(f'set_inode_field {path} {k} {0 if path in ("/","/lost+found") else 1000}')
 cmd.write_text('\n'.join(lines)+'\n');call('debugfs','-w','-f',cmd,image)
 call('e2fsck','-f','-D','-y',image,ok=(0,1));call('debugfs','-w','-R','set_super_value lastcheck @1610000000',image);call('debugfs','-w','-R','set_super_value wtime @1610000000',image);call('e2fsck','-f','-n',image)
 rows=[]
 for n in range(10,21):
  out=call('debugfs','-R',f'htree_dump /d{n}',image)
  header=[(int(x,16),int(k))for x,k in re.findall(r'^Entry #\d+: Hash 0x([0-9a-f]+), block (\d+)$',out,re.M)]
  exact=[k for hv,k in header if hv==h|1]
  rows.append(dict(dir=f'/d{n}',boundaries=header,collision_continuation=exact))
 assert any(x['collision_continuation'] for x in rows),rows
 return dict(pair=[name(a).decode(),name(b).decode()],major=f'{h:08x}',minor=[f'{hashname(name(i),1,seed)[1]:08x}'for i in (a,b)],search_trials=b+1,wire_sha=hashlib.sha256(image.read_bytes()).hexdigest(),rows=rows)
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,replay='two fresh actual e2fsprogs collision fixtures identical'),indent=2))
