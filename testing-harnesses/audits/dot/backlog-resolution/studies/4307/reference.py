import pathlib,sys,json,hashlib,copy,struct,zlib
import numpy as np,pydicom
from pydicom.pixels import pixel_array,compress
from pydicom.encaps import generate_frames
from pydicom.uid import RLELossless,JPEGLSLossless
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
names=['MR_small.dcm','MR_small_implicit.dcm','MR_small_bigendian.dcm','MR_small_RLE.dcm','MR_small_jp2klossless.dcm','MR_small_jpeg_ls_lossless.dcm']
base=pydicom.dcmread(root/names[0]);canonical=pixel_array(root/names[0],raw=True).astype('<i2').tobytes();canonSHA=sha(canonical);rows=[];total=0;rawRecipe=0;ordinaryCompressed=0;metadataCompressed=0;residualCompressed=0
for name in names:
 p=root/name;wire=p.read_bytes();d=pydicom.dcmread(p);r=d.get_item(pydicom.tag.Tag(0x7fe00010));a=pixel_array(p,raw=True).astype('<i2').tobytes();assert a==canonical
 ts=str(d.file_meta.TransferSyntaxUID);assert d.Rows==64 and d.Columns==64 and d.BitsAllocated==16 and d.BitsStored==16 and d.PixelRepresentation==1 and d.SamplesPerPixel==1
 mode='retained original encoded frame';exactExternal=None
 if r.length!=0xffffffff:
  start=r.value_tell;end=start+r.length;payload=canonical if ts!='1.2.840.10008.1.2.2' else np.frombuffer(canonical,dtype='<i2').astype('>i2').tobytes()
  assert payload==wire[start:end];mode='canonical little endian' if ts!='1.2.840.10008.1.2.2' else 'canonical word swap';retained=b''
 else:
  item=r.value;off=8+struct.unpack_from('<I',item,4)[0];g,e,n=struct.unpack_from('<HHI',item,off);assert (g,e)==(0xfffe,0xe000) and off+8+n==len(item)
  start=r.value_tell+off+8;end=start+n;frame=wire[start:end];assert frame==next(generate_frames(item,number_of_frames=1));retained=frame;payload=frame
  if ts in (str(RLELossless),str(JPEGLSLossless)):
   clone=copy.deepcopy(base)
   try:
    compress(clone,ts,generate_instance_uid=False);new=next(generate_frames(clone.PixelData,number_of_frames=1));exactExternal=(new==frame)
    if exactExternal:mode='exact external codec wire witness';retained=b'';payload=new
   except Exception as exc:exactExternal='external encoder unavailable: '+type(exc).__name__
 prefix,suffix=wire[:start],wire[end:];assert prefix+payload+suffix==wire
 total+=len(wire);rawRecipe+=len(prefix)+len(suffix)+len(retained)+64;ordinaryCompressed+=len(zlib.compress(wire,3));metadataCompressed+=len(zlib.compress(prefix+suffix,3))+64;residualCompressed+=len(zlib.compress(retained,3)) if retained else 0
 rows.append(dict(file=name,sourceSHA=sha(wire),sourceBytes=len(wire),syntax=ts,canonicalSHA=canonSHA,pixelOffset=start,pixelBytes=end-start,pixelWireSHA=sha(wire[start:end]),prefixBytes=len(prefix),prefixSHA=sha(prefix),suffixBytes=len(suffix),suffixSHA=sha(suffix),mode=mode,retainedPixelBytes=len(retained),exactExternalReencode=exactExternal,completeReplaySHA=sha(prefix+payload+suffix)))
print(json.dumps(dict(rows=rows,canonicalBytes=len(canonical),canonicalSHA=canonSHA,sourceBytes=total,modeledRawRecipeBytes=rawRecipe+len(canonical),separateZlibBytes=ordinaryCompressed,modeledCompressedRecipeBytes=metadataCompressed+residualCompressed+len(zlib.compress(canonical,3))),separators=(',',':')))
