import pathlib,sys,json,hashlib,struct,zstandard,pyarrow.parquet as pq,numpy as np
exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
p=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);b=p.read_bytes();assert sha(b)=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0';f=pq.ParquetFile(p);foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);meta=r.val(12);out=[]
for gi,rg in enumerate(meta[4]):
 plain=f.read_row_group(gi,columns=['float_plain','double_plain']);expected={}
 for name,w,dt in [('float_plain',4,'<u4'),('double_plain',8,'<u8')]:
  a=plain[name].combine_chunks();valid=a.is_valid().to_numpy(zero_copy_only=False);expected[w]=np.frombuffer(a.buffers()[1],dtype=dt,count=len(a))[valid].tobytes()
 for ci,cc in enumerate(rg[1]):
  if ci<2:continue
  md=cc[3];start=md[9];end=start+md[7];a=start;q=Compact(b[a:end]);h=q.val(12);assert h[1]==0 and h[5][2]==10 and md[4]==0 and a+q.i+h[3]==end
  z=b[a+q.i:end];ll=struct.unpack_from('<I',z)[0];v=z[4+ll:];width=4 if md[1]==4 else 8;lg=v[2];n=struct.unpack_from('<i',v,3)[0];vs=1<<lg;raw=expected[width];assert len(raw)==n*width
  name=f'g{gi}-c{ci}.alp';(root/name).write_bytes(v)
  out.append(dict(file=name,group=gi,column=ci,width=width,nonnull=n,wire_sha=sha(v),decoded_sha=sha(raw),vectors=[sha(raw[i*width:min(n,i+vs)*width]) for i in range(0,n,vs)]))
print(json.dumps(out,indent=2))
