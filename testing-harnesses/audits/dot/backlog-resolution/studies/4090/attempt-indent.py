import pathlib,subprocess,sys,hashlib,json,collections,random,os
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);repo=root/'repo';repo.mkdir();subprocess.run(['git','init','--bare',str(repo)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
src=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();tool=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes()
def cmd(*args,body=None):return subprocess.check_output(['git','-C',str(repo),*args],input=body)
def sha(b):return hashlib.sha256(b).hexdigest()
objects=[];rng=random.Random(4090);size=4<<20
def save(b,path):
 oid=cmd('hash-object','-w','--stdin',body=b).decode().strip();objects.append((oid,path,sha(b),len(b)))
def edit(b,step,branch):
 a=bytearray(b);i=(step*104729+branch*65537)%(len(a)-4096);patch=bytes(rng.getrandbits(8)for _ in range(512));a[i:i+512]=patch
 return bytes(a)
for family,base in [('source',src[:size]),('elf',tool[:size])]:
 assert len(base)==size;save(base,f'{family}/root.bin')
 main=base
 for k in range(1,9):main=edit(main,k,0);save(main,f'{family}/main.bin')
 for branch in range(1,4):
  b=main
  for k in range(1,6):b=edit(b,k,branch);save(b,f'{family}/branch-{branch}.bin')
# Larger authentic, independently packaged binaries after the deep path families.
toolroot=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64')
extra={}
for name,n in [('compile',12<<20),('link',8<<20)]:
 b=(toolroot/name).read_bytes();assert len(b)>=n;extra[name]=sha(b);save(b[:n],f'zz-late/{name}.bin')
assert len({x[0]for x in objects})==len(objects)
ordered=sorted(objects,key=lambda x:(x[1],x[0]));lst=''.join(f'{oid} {path}\n'for oid,path,_,_ in ordered).encode()
pack=cmd('-c','pack.threads=1','pack-objects','--stdout','--delta-base-offset','--window=96','--depth=32','--compression=6',body=lst)
p=root/'fixture.pack';p.write_bytes(pack)
cmd('index-pack','-o',str(root/'fixture.idx'),str(p))
v=cmd('verify-pack','-v',str(root/'fixture.idx')).decode().splitlines();rows=[];byId={x[0]:x for x in objects}
for line in v:
 f=line.split()
 if len(f) not in (5,7)or f[0]not in byId:continue
 oid,kind,n,compressed,off=f[:5];assert kind=='blob';orig=byId[oid];row={'id':oid,'sha':orig[2],'bytes':orig[3],'offset':int(off),'packedBytes':int(compressed),'depth':int(f[5])if len(f)==7 else 0}
 if len(f)==7:row['base']=f[6]
 rows.append(row)
assert len(rows)==len(objects);rows.sort(key=lambda x:x['offset']);kids=collections.Counter(x['base']for x in rows if 'base'in x)
assert max(kids.values(),default=0)>=2 and max(x['depth']for x in rows)>=2
 roots=[(i,r['bytes'])for i,r in enumerate(rows)if 'base'not in r];assert any(i>0 and n>=8<<20 for i,n in roots),roots
print(json.dumps({'sourceSHA':sha(src),'toolSHA':sha(tool),'extraToolSHA':extra,'roots':roots,'gitVersion':cmd('--version').decode().strip(),'packSHA':sha(pack),'packBytes':len(pack),'indexSHA':sha((root/'fixture.idx').read_bytes()),'objects':rows,'branchingParents':sum(v>1 for v in kids.values()),'maxChildren':max(kids.values()),'maxDepth':max(x['depth']for x in rows)},sort_keys=True,separators=(',',':')))
