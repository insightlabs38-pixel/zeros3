import pathlib,json,hashlib,struct,lzma,subprocess
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-xz-2558');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for stage in (0,1):
 root=pathlib.Path(f'/workspace/scratch/59970b1bf780/zs-n5-2557/xz-{stage}')
 for f in sorted(root.rglob('*')):
  if not f.is_file() or f.name=='attributes.json':continue
  b=f.read_bytes();rank=struct.unpack_from('>H',b,2)[0];at=4+4*rank;q=b[at:];raw=lzma.decompress(q)
  rows.append(dict(name=f'n5-{stage}-{f.relative_to(root)}',path=str(f),offset=at,sha=sha(b),decodedSHA=sha(raw),decoded=len(raw),supported=True))
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
for name,raw,options,support in [('go-crc32',source[:1<<20],['--block-size=64KiB','--check=crc32','-3'],True),('go-sha256',source[2<<20:3<<20],['--block-size=128KiB','--check=sha256','-5'],True),('sift-crc64',sift[:1<<20],['--block-size=96KiB','--check=crc64','-4'],True),('go-none',source[:131072],['--check=none','-1'],True),('bcj-control',source[:131072],['--x86','--lzma2=preset=3'],False)]:
 q=subprocess.run(['xz','-c',*options],input=raw,check=True,stdout=subprocess.PIPE).stdout;assert lzma.decompress(q)==raw
 path=d/(name+'.xz');path.write_bytes(q);rows.append(dict(name=name,path=str(path),offset=0,sha=sha(q),decodedSHA=sha(raw),decoded=len(raw),supported=support))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
print('actual XZ producer streams',len(rows),'decoded',sum(r['decoded'] for r in rows),'native scope',sum(r['supported']for r in rows))
