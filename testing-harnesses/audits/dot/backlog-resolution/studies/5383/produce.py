import pathlib,json,hashlib,numpy as np,netCDF4 as nc,gzip,tarfile,struct
out=pathlib.Path(__file__).parent/'out';base=out.parent.parent
refs=json.load(open(base/'5382/out/compare.json'));root=pathlib.Path('/tmp/zs-frontier5383');root.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
data={}
with tarfile.open('/tmp/zs-siftsmall5313.tgz')as z:
 b=z.extractfile('siftsmall_base.fvecs').read();d=struct.unpack('<i',b[:4])[0];data['sift']=np.frombuffer(b,'<u4').reshape(-1,d+1)[:,1:].copy().reshape(-1)
b=gzip.open('/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz','rb').read();data['mnist']=np.frombuffer(b[16:],np.uint8).astype('<f4').view('<u4')
with nc.Dataset('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')as md:
 md.set_auto_maskandscale(False)
 for name in ('air','time'):
  a=np.asarray(md.variables[name][...]);data['weather-'+name]=np.ascontiguousarray(a.astype(a.dtype.newbyteorder('<'),copy=False)).view(np.dtype('<u'+str(a.dtype.itemsize))).reshape(-1)
rows=[]
with open(root/'pages.bin','wb')as f:
 for r in refs:
  fam=r['family']
  if fam not in data:continue
  width=r['width'];at=r['page']*(65536//width);a=data[fam][at:at+r['size']//width]
  b=a.tobytes();assert sha(b)==r['sha'] and len(b)==r['size']
  offset=f.tell();f.write(b)
  rows.append(dict(family=fam,page=r['page'],width=width,offset=offset,size=len(b),sha256=sha(b),openzl=r['codecs']['openzl-Compress-7']['size']))
manifest=dict(payload_sha=sha((root/'pages.bin').read_bytes()),rows=rows)
(out/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
print('native ready pages',len(rows),sum(r['size']for r in rows),manifest['payload_sha'])
