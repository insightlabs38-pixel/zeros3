import pathlib,json,hashlib,numpy as np,tensorstore as ts,subprocess,struct
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-native2586')
jar='/workspace/scratch/59970b1bf780/zs-java-n5-2562/lz4-java-1.8.0.jar'
program=pathlib.Path(__file__).with_name('Decode.java')
for f in sorted(base.glob('lane-*/external.json')):
 rows=json.loads(f.read_text());jobs=[];raws=[]
 for i,r in enumerate(rows):
  s=pathlib.Path(r['Path']);d=f.parent/f'java-decoded-{i}';d.mkdir(exist_ok=True)
  m=json.loads((s/'attributes.json').read_text());assert m['compression']['type']=='lz4';m['compression']=dict(type='raw');(d/'attributes.json').write_text(json.dumps(m)+'\n')
  for p in sorted(s.rglob('*')):
   if not p.is_file()or p.name=='attributes.json':continue
   with p.open('rb')as fd:mode,rank=struct.unpack('>HH',fd.read(4));assert mode==0
   jobs.append(f'{p}\t{d/p.relative_to(s)}\t{4+4*rank}')
  raws.append((d,r['SHA']))
 joblist=f.parent/'independent-decode.tsv';joblist.write_text('\n'.join(jobs)+'\n')
 p=subprocess.run(['java','-cp',jar,str(program),str(joblist)],check=True,capture_output=True,text=True);print(p.stdout.strip())
 for d,sha in raws:
  a=ts.open(dict(driver='n5',kvstore=dict(driver='file',path=str(d)+'/'))).result().read().result()
  assert hashlib.sha256(np.ascontiguousarray(a).tobytes()).hexdigest()==sha
 print(f.parent.name,len(rows),'actual Java then TensorStore datasets exact')
