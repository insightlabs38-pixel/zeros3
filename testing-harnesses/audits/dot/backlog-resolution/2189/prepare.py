import base64,hashlib,json,math,struct,pathlib,shutil
import numpy as np,zarr
base=pathlib.Path('/tmp/zs-resume/studies');d=base/'2189';out=d/'actual'
if out.exists():shutil.rmtree(out)
zarr.create_group(str(out),zarr_format=3)
oracle={x['case']:x for x in json.loads((base/'2188/results.json').read_text())}
rows=[]
for name in ['raw-3','raw-5','raw-7','raw-12','huge-raw3']:
 src=base/'2188'/name;dst=out/name;shutil.copytree(src,dst)
 m=json.loads((dst/'zarr.json').read_text());w=m['data_type']['configuration']['length_bytes'];m['data_type']='r'+str(w*8);m['fill_value']=list(base64.b64decode(m['fill_value']));(dst/'zarr.json').write_text(json.dumps(m,separators=(',',':')))
 rows.append(dict(name=name,root=oracle[name]['root'],logical=oracle[name]['logical'],pages=oracle[name]['pages'],source='actual external raw_bytes data, native core rN metadata adaptation only'))
r='3ec0d9042a259cc04c8b2846f31d35b4eb0907bd760ef890e4429e5f22512ff0'
for name in ['plain','sharded']:
 shutil.copytree(base/'2146'/name,out/name);rows.append(dict(name=name,root=r,logical=1359450,pages=21,source='actual weather external unchanged'))
for name in ['scalar','empty','bool','half','complex']:
 a=zarr.open_array(str(base/'2110/v2'/name),mode='r');dtype=np.dtype(a.dtype).newbyteorder('<');body=np.asarray(a[...],dtype=dtype)
 zarr.create_array(str(out/name),data=body,chunks=a.chunks,fill_value=a.fill_value,zarr_format=3)
 rows.append(dict(name=name,root=oracle[name]['root'],logical=oracle[name]['logical'],pages=oracle[name]['pages'],source='actual previous v2 values reencoded external v3'))
shape=(128,65536);b=pathlib.Path('/tmp/zs-base223/zeros3.go').read_bytes()[:math.prod(shape)]
a=np.frombuffer(b,dtype='u1').reshape(shape);zarr.create_array(str(out/'dense-spill'),data=a,chunks=(128,8192),fill_value=0,zarr_format=3)
P=65536;H=lambda q:hashlib.sha256(q).digest();leaves=[H(b'Z3SM1L'+b[i:i+P]) for i in range(0,len(b),P)]
while len(leaves)>1:leaves=[H(b'Z3SM1B'+leaves[i]+leaves[i+1]) for i in range(0,len(leaves),2)]
h=json.dumps([list(shape),'|u1',len(b),P],separators=(',',':')).encode();r=H(b'Z3SM1R'+struct.pack('<I',len(h))+h+leaves[0]).hex()
rows.append(dict(name='dense-spill',root=r,logical=len(b),pages=len(b)//P,source='authentic owner source bytes dense external uint8 with wide outer slab',sha256=hashlib.sha256(b).hexdigest()))
(d/'fixture.json').write_text(json.dumps(rows,indent=2)+'\n')
print(json.dumps(rows,indent=2))
