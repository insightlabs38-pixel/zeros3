import pathlib,sys,json,hashlib,subprocess,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);root.mkdir();ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));
with tiledb.open(sys.argv[2],'r',timestamp=3000,ctx=ctx) as a:d=a[:]
seed=np.asarray(d['v'],dtype='<i2');h,w=769,1025;n=h*w;v=np.resize(seed,n).reshape(h,w).astype('<i2');v2=np.roll(v,19,axis=1).copy();v2[200:216,250:277]+=7;mask=np.full((h,w),255,dtype='<i2');mask[40:104,90:300]=0;mask[512:640,512:640]=0;v[mask==0]=-9999;v2[mask==0]=-9999;raw=np.stack((v,v2,mask)).astype('<i2');src=root/'input.dat';src.write_bytes(raw.tobytes());(root/'input.hdr').write_text(f'ENVI\nsamples = {w}\nlines = {h}\nbands = 3\nheader offset = 0\nfile type = ENVI Standard\ndata type = 2\ninterleave = bsq\nbyte order = 0\n')
def run(a):return subprocess.run(a,check=True,capture_output=True,text=True).stdout
def sha(b):return hashlib.sha256(b).hexdigest()
rows=[]
for name,driver,opts in [('tiled-deflate','GTiff',['TILED=YES','BLOCKXSIZE=128','BLOCKYSIZE=128','COMPRESS=DEFLATE','PREDICTOR=2','BIGTIFF=NO','INTERLEAVE=PIXEL']),('cog-deflate','COG',['BLOCKSIZE=128','COMPRESS=DEFLATE','PREDICTOR=STANDARD','BIGTIFF=NO','OVERVIEW_COUNT=2','RESAMPLING=NEAREST']),('cog-big-zstd','COG',['BLOCKSIZE=256','COMPRESS=ZSTD','PREDICTOR=STANDARD','BIGTIFF=YES','OVERVIEW_COUNT=2','RESAMPLING=NEAREST']),('cog-lzw','COG',['BLOCKSIZE=256','COMPRESS=LZW','PREDICTOR=STANDARD','BIGTIFF=NO','OVERVIEW_COUNT=2','RESAMPLING=NEAREST'])]:
 f=root/(name+'.tif');args=['gdal_translate','--config','GDAL_TIFF_INTERNAL_MASK','YES','-q','-of',driver,'-b','1','-b','2','-mask','3','-a_nodata','-9999','-a_srs','EPSG:4326','-a_ullr','-120','45','-110','35'];
 for opt in opts:args+=['-co',opt]
 run(args+[str(src),str(f)]);info=json.loads(run(['gdalinfo','-json',str(f)]));dump=root/(name+'.dat');run(['gdal_translate','-q','-of','ENVI','-co','INTERLEAVE=BSQ',str(f),str(dump)]);actual=np.fromfile(dump,dtype='<i2');assert np.array_equal(actual,raw[:2].reshape(-1));m=root/(name+'-mask.dat');run(['gdal_translate','-q','-of','ENVI','-b','mask',str(f),str(m)]);assert np.array_equal(np.fromfile(m,dtype='u1'),mask.astype('u1').reshape(-1));ov=[]
 for j,vv in enumerate(info['bands'][0].get('overviews',[])):
  dst=root/f'{name}-overview{j}.dat';run(['gdal_translate','-q','-of','ENVI','-ovr',str(j),'-co','INTERLEAVE=BSQ',str(f),str(dst)]);ov.append(dict(index=j,size=vv['size'],sha=sha(dst.read_bytes()),bytes=dst.stat().st_size))
 rows.append(dict(file=f.name,wire_bytes=f.stat().st_size,wire_sha=sha(f.read_bytes()),shape=[2,h,w],data_sha=sha(dump.read_bytes()),mask_sha=sha(m.read_bytes()),overviews=ov,image_structure=info.get('metadata',{}).get('IMAGE_STRUCTURE',{}),band_block=info['bands'][0]['block']))
print(json.dumps(rows,indent=2))
