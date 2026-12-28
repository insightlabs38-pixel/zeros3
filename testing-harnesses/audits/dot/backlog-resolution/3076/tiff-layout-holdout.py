import pathlib,sys,json,hashlib,subprocess,numpy as np
root=pathlib.Path(sys.argv[1]);root.mkdir();src=pathlib.Path(sys.argv[2])/'input.dat';n=769*1025;raw=np.fromfile(src,dtype='<i2').reshape(3,n)
def run(a):return subprocess.run(a,check=True,capture_output=True,text=True).stdout
def sha(b):return hashlib.sha256(b).hexdigest()
rows=[]
for name,opts in [('big-endian-planar',['TILED=YES','BLOCKXSIZE=128','BLOCKYSIZE=128','BIGTIFF=YES','ENDIANNESS=BIG','INTERLEAVE=BAND','COMPRESS=DEFLATE','PREDICTOR=2']),('strip-planar',['TILED=NO','BLOCKYSIZE=32','BIGTIFF=NO','ENDIANNESS=LITTLE','INTERLEAVE=BAND','COMPRESS=DEFLATE','PREDICTOR=2'])]:
 f=root/(name+'.tif');args=['gdal_translate','--config','GDAL_TIFF_INTERNAL_MASK','YES','-q','-of','GTiff','-b','1','-b','2','-mask','3','-a_nodata','-9999','-a_srs','EPSG:4326','-a_ullr','-120','45','-110','35'];
 for o in opts:args+=['-co',o]
 run(args+[str(src),str(f)]);info=json.loads(run(['gdalinfo','-json',str(f)]));data=root/(name+'.dat');mask=root/(name+'-mask.dat');run(['gdal_translate','-q','-of','ENVI','-co','INTERLEAVE=BSQ',str(f),str(data)]);run(['gdal_translate','-q','-of','ENVI','-b','mask',str(f),str(mask)]);assert np.array_equal(np.fromfile(data,dtype='<i2'),raw[:2].reshape(-1));assert np.array_equal(np.fromfile(mask,dtype='u1'),raw[2].astype('u1'));rows.append(dict(file=f.name,wire_bytes=f.stat().st_size,wire_sha=sha(f.read_bytes()),data_sha=sha(data.read_bytes()),mask_sha=sha(mask.read_bytes()),image_structure=info.get('metadata',{}).get('IMAGE_STRUCTURE',{}),band_block=info['bands'][0]['block']))
print(json.dumps(rows,indent=2))
