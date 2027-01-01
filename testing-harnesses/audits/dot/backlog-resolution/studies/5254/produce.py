from pathlib import Path
import sys,json,zipfile,hashlib,shutil,importlib.util
import numpy as np,tensorstore as ts
spec=importlib.util.spec_from_file_location('ng5244',Path('studies/5244/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);source=m.source;sha=m.sha
def files(root):return {p.relative_to(root).as_posix():p.read_bytes()for p in sorted(root.rglob('*'))if p.is_file()and not p.name.endswith('.lock')}
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);a=source();ret=[];block=[3,5,31,2]
 codecs=[('raw',{'type':'raw'}),('gzip',{'type':'gzip','level':6}),('zlib',{'type':'gzip','level':6,'useZlib':True}),('bzip2',{'type':'bzip2','blockSize':2}),('xz',{'type':'xz','preset':3}),('zstd',{'type':'zstd','level':3})]
 for label,comp in codecs:
  p=root/label;p.mkdir();sp={'driver':'n5','kvstore':{'driver':'file','path':str(p)+'/'},'metadata':{'dimensions':list(a.shape),'blockSize':block,'dataType':'uint16','compression':comp,'axes':['x','y','sample','channel'],'units':['','', '',''],'resolution':[1,1,1,1]},'create':True,'open':False}
  t=ts.open(sp).result();t.write(a).result();assert np.array_equal(t.read().result(),a);f=files(p)
  ret.append(dict(label=label,shape=a.shape,files=len(f),bytes=sum(map(len,f.values())),source_sha=sha(a.tobytes()),phase='base',paths=[dict(path=k,bytes=len(b),sha256=sha(b))for k,b in f.items()]))
  if label in ('raw','gzip'):
   for flag in (False,True):
    q=root/f'{label}-resize-{"metadata"if flag else"default"}';shutil.copytree(p,q);x=ts.open({'driver':'n5','kvstore':{'driver':'file','path':str(q)+'/'}}).result();before=files(q)
    shrink=list(a.shape);shrink[2]=1703;x=x.resize(exclusive_max=shrink,resize_metadata_only=flag).result();small=x.read().result();assert np.array_equal(small,a[:,:,:1703,:]);after=files(q)
    # Keep exact original intermediate physical snapshot so independent decoder checks clipped header geometry.
    shutil.copytree(q,root/(q.name+'-shrink'))
    x=x.resize(exclusive_max=list(a.shape),resize_metadata_only=flag).result();grown=x.read().result();assert np.array_equal(grown[:,:,:1703,:],a[:,:,:1703,:]);end=files(q)
    outside=grown[:,:,1703:,:];outside_original=a[:,:,1703:,:]
    ret.append(dict(label=q.name,phase='resize',metadata_only=flag,shrink_shape=shrink,shape=a.shape,shrink_source_sha=sha(small.tobytes()),grown_sha=sha(grown.tobytes()),outside_nonzero=int(np.count_nonzero(outside)),outside_original_nonzero=int(np.count_nonzero(outside_original)),outside_exact_original=bool(np.array_equal(outside,outside_original)),shrink_removed=len(set(before)-set(after)),shrink_changed=len([k for k in after if before.get(k)!=after[k]]),shrink_bytes=sum(map(len,after.values())),grown_bytes=sum(map(len,end.values())),grown_files=len(end)))
 out=Path('studies/5254/out');entries=[]
 with zipfile.ZipFile(out/'actual-n5.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.rglob('*')):
   if p.is_file()and not p.name.endswith('.lock'):
    name=p.relative_to(root).as_posix();b=p.read_bytes();entries.append(dict(path=name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-n5.zip').read_bytes()),files=entries),indent=2)+'\n')
 print(json.dumps(ret,indent=2,sort_keys=True))
if __name__=='__main__':main()
