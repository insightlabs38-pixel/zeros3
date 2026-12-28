import pathlib,json,hashlib,struct,subprocess,collections
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-java-n5-2562');sha=lambda b:hashlib.sha256(b).hexdigest()
r=json.loads((p.parent/'2557/fixtures.json').read_text());jobs=[];streams=[];datasets=[]
for row in r:
 if row['name']!='raw':continue
 source=pathlib.Path(row['path'])
 for bs in (1024,65536):
  dest=d/f'n5-lz4-{bs}-{row["stage"]}';dest.mkdir(exist_ok=True)
  a=json.loads((source/'attributes.json').read_text());a['compression']=dict(type='lz4',blockSize=bs);(dest/'attributes.json').write_text(json.dumps(a,separators=(',',':')))
  dataset=dict(name=f'java-lz4-{bs}',stage=row['stage'],path=str(dest),queries=row['queries'],shape=row['shape'],dtype=row['dtype'])
  datasets.append(dataset)
  for name in row['files']:
   if name=='attributes.json':continue
   path=source/name;b=path.read_bytes();rank=struct.unpack_from('>H',b,2)[0];off=4+4*rank;target=dest/name
   jobs.append((path,target,off,bs));streams.append((f'{dest.name}/{name}',target,off,sha(b[off:]),len(b)-off))
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
fashion=pathlib.Path('/workspace/scratch/59970b1bf780/zs-fashion2350/t10k-images-idx3-ubyte.gz').read_bytes();assert sha(fashion)=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073'
for name,b,bs in [('go-4096',source[:512<<10],4096),('sift-65536',sift[:512<<10],65536),('fashion-65536',fashion[:512<<10],65536),('small-64',source[:2048],64),('empty',b'',65536)]:
 src=d/(name+'.plain');src.write_bytes(b);dst=d/(name+'.lz4');jobs.append((src,dst,0,bs));streams.append((name,dst,0,sha(b),len(b)))
(p/'jobs.tsv').write_text(''.join(f'{src}\t{dst}\t{off}\t{bs}\n'for src,dst,off,bs in jobs))
subprocess.run(['java','-cp',str(d/'lz4-java-1.8.0.jar'),str(p/'Produce.java'),str(p/'jobs.tsv')],check=True)
rows=[];methods=collections.Counter()
for name,path,off,plain,n in streams:
 raw=path.read_bytes();pos=off
 while pos<len(raw):
  assert raw[pos:pos+8]==b'LZ4Block';tag,enc,dec,check=struct.unpack_from('<BIII',raw,pos+8);pos+=21
  if enc==dec==0:assert check==0 and pos==len(raw);break
  methods[tag&240]+=1;pos+=enc
 rows.append(dict(name=name,path=str(path),offset=off,sha=sha(raw),plainSHA=plain,plain=n))
for r in datasets:r['files']={x.relative_to(r['path']).as_posix():dict(sha=sha(x.read_bytes()),bytes=x.stat().st_size)for x in sorted(pathlib.Path(r['path']).rglob('*'))if x.is_file()}
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n');(p/'datasets.json').write_text(json.dumps(datasets,indent=1)+'\n')
print('actual Java streams',len(rows),'data blocks',methods,'datasets',len(datasets),'TensorStore original logical query hashes',sum(len(r['queries'])for r in datasets))
