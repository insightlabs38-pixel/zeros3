from pathlib import Path
import sys,json,hashlib,zipfile
import numpy as np,tensorstore as ts
import importlib.util
spec=importlib.util.spec_from_file_location('ng5244',Path('studies/5244/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);digits_source=m.source;sha=m.sha
def source(dtype):
 a=digits_source();pix=a[:,:,:,0].astype(dtype);classes=a[:,:,:,1].astype(dtype)+1
 shift=12 if dtype=='<u4' else 40
 b=np.where(pix>0,(classes<<shift)|pix,0).astype(dtype);return b[:,:,:,None]
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);results=[]
 for dtype,label,hashname,outer in [('<u4','u32-raw','identity','raw'),('<u4','u32-gzip','murmurhash3_x86_128','gzip'),('<u8','u64-raw','murmurhash3_x86_128','raw'),('<u8','u64-gzip','identity','gzip')]:
  a=source(dtype);p=root/label;p.mkdir();sh={'@type':'neuroglancer_uint64_sharded_v1','hash':hashname,'preshift_bits':1,'minishard_bits':2,'shard_bits':4,'minishard_index_encoding':outer,'data_encoding':outer}
  spec={'driver':'neuroglancer_precomputed','kvstore':{'driver':'file','path':str(p)+'/'},'multiscale_metadata':{'type':'segmentation','data_type':'uint32'if dtype=='<u4'else'uint64','num_channels':1},'scale_metadata':{'key':'scale','size':list(a.shape[:3]),'voxel_offset':[11,-7,19],'resolution':[4,6,9],'chunk_size':[3,5,31],'encoding':'compressed_segmentation','compressed_segmentation_block_size':[2,3,7],'sharding':sh},'create':True,'open':False}
  t=ts.open(spec).result();t.write(a).result();assert np.array_equal(t.read().result(),a)
  files=[dict(path=q.relative_to(p).as_posix(),bytes=q.stat().st_size,sha256=sha(q.read_bytes()))for q in sorted(p.rglob('*'))if q.is_file()and not q.name.endswith('.lock')]
  results.append(dict(label=label,dtype=dtype,raw_bytes=a.nbytes,source_sha=sha(a.tobytes()),max_label=int(a.max()),files=files,bytes=sum(x['bytes']for x in files)))
 out=Path('studies/5245/out');files=[]
 with zipfile.ZipFile(out/'actual-segmentation.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.rglob('*')):
   if not p.is_file()or p.name.endswith('.lock'):continue
   name=p.relative_to(root).as_posix();b=p.read_bytes();files.append(dict(path=name,bytes=len(b),sha256=sha(b)))
   i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-segmentation.zip').read_bytes()),files=files),indent=2)+'\n')
 print(json.dumps(results,indent=2,sort_keys=True))
if __name__=='__main__':main()
