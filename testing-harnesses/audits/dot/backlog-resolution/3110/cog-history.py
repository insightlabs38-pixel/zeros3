import pathlib,sys,json,hashlib,subprocess,numpy as np
root=pathlib.Path(sys.argv[1]);root.mkdir();source=pathlib.Path(sys.argv[2]);h,w=769,1025;base=np.fromfile(source/'input.dat',dtype='<i2').reshape(3,h,w);a=base.copy()
rows=[]
for i in range(3):
 if i==1:a[0,20:39,500:520]+=17;a[1,200:220,700:720]-=23
 if i==2:a[0,200:266,120:260]+=11;a[1,200:266,120:260]+=5;a[2,330:370,390:450]=0;a[:2,330:370,390:450]=-9999
 # Update actual only where unmasked; preserve declared validity for every cell.
 a[:2,a[2]==0]=-9999
 f=root/'current.dat';f.write_bytes(a.astype('<i2').tobytes());(root/'current.hdr').write_text(f'ENVI\nsamples = {w}\nlines = {h}\nbands = 3\nheader offset = 0\nfile type = ENVI Standard\ndata type = 2\ninterleave = bsq\nbyte order = 0\n')
 p=root/f'v{i}.tif';args=['gdal_translate','--config','GDAL_TIFF_INTERNAL_MASK','YES','-q','-of','COG','-b','1','-b','2','-mask','3','-a_nodata','-9999','-a_srs','EPSG:4326','-a_ullr','-120','45','-110','35']
 for opt in ['BLOCKSIZE=128','COMPRESS=DEFLATE','PREDICTOR=STANDARD','BIGTIFF=NO','OVERVIEW_COUNT=2','RESAMPLING=NEAREST']:args+=['-co',opt]
 subprocess.run(args+[str(f),str(p)],check=True,capture_output=True)
 out=root/'verify.dat';subprocess.run(['gdal_translate','-q','-of','ENVI','-co','INTERLEAVE=BSQ',str(p),str(out)],check=True,capture_output=True);data=out.read_bytes();assert data==a[:2].astype('<i2').tobytes()
 m=root/'mask.dat';subprocess.run(['gdal_translate','-q','-of','ENVI','-b','mask',str(p),str(m)],check=True,capture_output=True);mask=m.read_bytes();assert mask==a[2].astype('u1').tobytes()
 rows.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),data_sha=hashlib.sha256(data).hexdigest(),mask_sha=hashlib.sha256(mask).hexdigest()))
# Only transient scratch products; every TIFF output and original source remain.
for p in root.iterdir():
 if p.is_file() and p.suffix!='.tif':p.unlink()
print(json.dumps(rows,indent=2))
