from pathlib import Path
import sys,json,hashlib,shutil,zipfile
import numpy as np,tensorstore as ts
from sklearn.datasets import load_digits
def sha(b):return hashlib.sha256(b).hexdigest()
def source():
 d=load_digits();pix=np.ascontiguousarray(d.images.transpose(1,2,0),dtype='<u2');labels=np.broadcast_to(d.target[None,None,:],pix.shape).astype('<u2')
 a=np.stack([pix,labels],axis=-1);a[:3,:5,:31,:]=0
 return a
def filemap(root):return {p.relative_to(root).as_posix():p.read_bytes()for p in sorted(root.rglob('*'))if p.is_file()and not p.name.endswith('.lock')}
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);a=source();delta=a.copy();delta[6,7,1796,0]+=1;offset=[11,-7,19];chunk=[3,5,31];ret=[]
 for label,codec in [('plain',None),('shard-raw','raw'),('shard-gzip','gzip')]:
  working=root/(label+'-work');working.mkdir();base={'driver':'file','path':str(working)+'/'}
  sharding=None if codec is None else {'@type':'neuroglancer_uint64_sharded_v1','hash':'identity','preshift_bits':1,'minishard_bits':2,'shard_bits':4,'minishard_index_encoding':codec,'data_encoding':codec}
  spec={'driver':'neuroglancer_precomputed','kvstore':base,'multiscale_metadata':{'type':'image','data_type':'uint16','num_channels':2},'scale_metadata':{'key':'scale','size':list(a.shape[:3]),'voxel_offset':offset,'resolution':[4,6,9],'chunk_size':chunk,'encoding':'raw','sharding':sharding},'create':True,'open':False}
  t=ts.open(spec).result();assert list(t.domain.inclusive_min)==offset+[0]
  t.write(a).result();assert np.array_equal(t.read().result(),a);d=root/(label+'-base');shutil.copytree(working,d);old=filemap(d)
  t[offset[0]+6,offset[1]+7,offset[2]+1796,0].write(np.uint16(delta[6,7,1796,0])).result()
  assert np.array_equal(t.read().result(),delta);d=root/(label+'-changed');shutil.copytree(working,d);new=filemap(d)
  changed={k:v for k,v in new.items()if old.get(k)!=v}
  ret.append(dict(label=label,base_files=len(old),base_bytes=sum(map(len,old.values())),changed_files=len(changed),changed_bytes=sum(map(len,changed.values())),removed=len(set(old)-set(new)),base_sha=sha(a.tobytes()),changed_sha=sha(delta.tobytes()),base=[dict(path=k,bytes=len(v),sha256=sha(v))for k,v in old.items()],changed=[dict(path=k,bytes=len(v),sha256=sha(v))for k,v in new.items()]))
  shutil.rmtree(working)
 out=Path('studies/5244/out');files=[]
 with zipfile.ZipFile(out/'actual-neuroglancer.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.rglob('*')):
   if not p.is_file()or p.name.endswith('.lock'):continue
   name=p.relative_to(root).as_posix();body=p.read_bytes();files.append(dict(path=name,bytes=len(body),sha256=sha(body)))
   i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,body)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-neuroglancer.zip').read_bytes()),files=files),indent=2)+'\n')
 print(json.dumps(dict(shape=a.shape,offset=offset,chunk=chunk,results=ret),indent=2,sort_keys=True))
if __name__=='__main__':main()
