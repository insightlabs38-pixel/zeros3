import pathlib,sys,hashlib,json,zlib,struct
import numpy as np,pydicom
from pydicom.dataset import FileMetaDataset,FileDataset
from pydicom.uid import SecondaryCaptureImageStorage,ExplicitVRLittleEndian,DeflatedExplicitVRLittleEndian
from pydicom.pixels import pixel_array
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
def meta_end(b):
 assert b[128:132]==b'DICM';p=132
 while p+8<=len(b) and b[p:p+2]==b'\2\0':
  vr=b[p+4:p+6];long=vr in [b'OB',b'OW',b'UN',b'UT',b'SQ',b'OD',b'OF',b'OL',b'OV',b'UC',b'UR',b'SV',b'UV'];n=struct.unpack_from('<I' if long else '<H',b,p+(8 if long else 6))[0];p+= (12 if long else 8)+n
 return p
results=[]
for i,(name,source,repeat) in enumerate([('odd3','SC_rgb_small_odd.dcm',1),('rle16','SC_rgb_rle_16bit.dcm',3),('rle32','SC_rgb_rle_32bit.dcm',16)]):
 d=pydicom.dcmread(root/source);a=pixel_array(root/source,raw=True);w=int(d.BitsAllocated)//8;raw=a.astype('<i'+str(w) if d.PixelRepresentation else '<u'+str(w)).tobytes()*repeat
 if len(raw)%2:raw+=b'\0'
 files={}
 for suffix,ts in [('raw',ExplicitVRLittleEndian),('deflated',DeflatedExplicitVRLittleEndian)]:
  p=out/(name+'-'+suffix+'.dcm');m=FileMetaDataset();m.TransferSyntaxUID=ts;m.MediaStorageSOPClassUID=SecondaryCaptureImageStorage;m.MediaStorageSOPInstanceUID=f'2.25.43030{i}';m.ImplementationClassUID='2.25.430300'
  x=FileDataset(str(p),{},file_meta=m,preamble=bytes(128));x.SOPClassUID=m.MediaStorageSOPClassUID;x.SOPInstanceUID=m.MediaStorageSOPInstanceUID;x.PatientName='FIXTURE^SYNTHETIC';x.PatientID='TEST';x.StudyInstanceUID='2.25.4303';x.SeriesInstanceUID='2.25.43030'
  for k in ['Rows','Columns','SamplesPerPixel','PhotometricInterpretation','BitsAllocated','BitsStored','HighBit','PixelRepresentation','PlanarConfiguration']:
   if k in d:setattr(x,k,d.get(k))
  x.NumberOfFrames=repeat;x.PixelData=raw;x.save_as(p,enforce_file_format=True);b=p.read_bytes();at=meta_end(b);files[suffix]=(p,b,at)
 p0,b0,a0=files['raw'];p1,b1,a1=files['deflated'];wire=b1[a1:];dec=zlib.decompressobj(-15);result=dec.decompress(wire)+dec.flush();assert dec.eof and result==b0[a0:]
 remain=dec.unused_data;assert remain in (b'',b'\0') and (len(wire)-len(remain))%2==len(remain)
 v=pydicom.dcmread(p1);assert v.PixelData==raw
 results.append(dict(file=p1.name,sourceSHA=sha(b1),offset=a1,wireBytes=len(wire),wireSHA=sha(wire),rawBytes=len(result),rawSHA=sha(result),pad=len(remain),rawFile=p0.name,rawFileSHA=sha(b0),rawDatasetOffset=a0,originalFixture=source,originalFixtureSHA=sha((root/source).read_bytes())))
print(json.dumps(results,separators=(',',':')))
