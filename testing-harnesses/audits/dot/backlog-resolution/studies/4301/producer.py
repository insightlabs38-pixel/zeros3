import pathlib,sys,json,struct,hashlib
import numpy as np,pydicom
from pydicom.dataset import FileMetaDataset,FileDataset
from pydicom.uid import SecondaryCaptureImageStorage,RLELossless
from pydicom.encaps import encapsulate,generate_frames
from pydicom.pixels import pixel_array
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
m=FileMetaDataset();m.TransferSyntaxUID=RLELossless;m.MediaStorageSOPClassUID=SecondaryCaptureImageStorage;m.MediaStorageSOPInstanceUID='2.25.430101';m.ImplementationClassUID='2.25.430100'
name='rle-controlled.dcm';d=FileDataset(str(out/name),{},file_meta=m,preamble=bytes(128));d.SOPClassUID=m.MediaStorageSOPClassUID;d.SOPInstanceUID=m.MediaStorageSOPInstanceUID;d.PatientName='FIXTURE^SYNTHETIC';d.PatientID='TEST';d.StudyInstanceUID='2.25.4301';d.SeriesInstanceUID='2.25.43010'
d.Rows=3;d.Columns=4;d.SamplesPerPixel=1;d.PhotometricInterpretation='MONOCHROME2';d.BitsAllocated=8;d.BitsStored=8;d.HighBit=7;d.PixelRepresentation=0;d.NumberOfFrames=3
h=struct.pack('<16I',1,64,*([0]*14));encoded=[h+bytes([253,7])*3,h+bytes([245,7]),h+bytes([128])+bytes([253,7])*3+bytes([0])]
d.PixelData=encapsulate(encoded);d['PixelData'].is_undefined_length=True;d.save_as(out/name,enforce_file_format=True)
b=(out/name).read_bytes();v=pydicom.dcmread(out/name);raw=pixel_array(out/name,raw=True);assert raw.shape==(3,3,4) and np.all(raw==7)
r=v.get_item(pydicom.tag.Tag(0x7fe00010));p=r.value;at=8+struct.unpack_from('<I',p,4)[0];rows=[]
for i,w in enumerate(generate_frames(p,number_of_frames=3)):
 tag1,tag2,n=struct.unpack_from('<HHI',p,at);assert (tag1,tag2)==(0xfffe,0xe000) and p[at+8:at+8+n]==w
 rows.append(dict(frame=i,wireOffset=r.value_tell+at+8,wireBytes=n,wireSHA=sha(w),rawSHA=sha(raw[i].tobytes()),rawBytes=12));at+=n+8
print(json.dumps([dict(file=name,sourceSHA=sha(b),rows=3,cols=4,samples=1,width=1,frames=rows)],separators=(',',':')))
