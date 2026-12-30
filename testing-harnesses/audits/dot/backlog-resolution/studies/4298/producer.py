import pathlib,sys,hashlib,json,struct
import pydicom
from pydicom.dataset import Dataset,FileMetaDataset,FileDataset
from pydicom.uid import SecondaryCaptureImageStorage
from pydicom.encaps import generate_frames,encapsulate,encapsulate_extended
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest();src=root/'SC_rgb_jpeg_dcmtk.dcm';b=src.read_bytes();d=pydicom.dcmread(src);raw=d.PixelData;frames=list(generate_frames(raw,number_of_frames=int(d.get('NumberOfFrames',1))));assert len(frames)==1
# Only technical pixel geometry and original public test fixture encoded
# frame are used. Metadata is synthetic and deterministic, not copied.
frames=frames*3;rows=[]
for i,kind in enumerate(('bot-three-fragments','empty-bot-three-fragments','extended-offsets')):
 name=kind+'.dcm';meta=FileMetaDataset();meta.TransferSyntaxUID=d.file_meta.TransferSyntaxUID;meta.MediaStorageSOPClassUID=SecondaryCaptureImageStorage;meta.MediaStorageSOPInstanceUID=f'2.25.429800{i}';meta.ImplementationClassUID='2.25.42980000'
 a=FileDataset(str(out/name),{},file_meta=meta,preamble=bytes(128))
 a.SOPClassUID=meta.MediaStorageSOPClassUID;a.SOPInstanceUID=meta.MediaStorageSOPInstanceUID;a.PatientName='FIXTURE^SYNTHETIC';a.PatientID='TEST';a.StudyInstanceUID='2.25.4298';a.SeriesInstanceUID='2.25.42980'
 for k in ['Rows','Columns','SamplesPerPixel','PhotometricInterpretation','BitsAllocated','BitsStored','HighBit','PixelRepresentation','PlanarConfiguration']:
  if k in d:setattr(a,k,d.get(k))
 a.NumberOfFrames=3
 if kind=='extended-offsets':
  data,ext,lens=encapsulate_extended(frames);a.ExtendedOffsetTable=ext;a.ExtendedOffsetTableLengths=lens
 else:data=encapsulate(frames,fragments_per_frame=3,has_bot=kind.startswith('bot'))
 a.PixelData=data;a['PixelData'].is_undefined_length=True
 a.save_as(out/name,enforce_file_format=True)
 wire=(out/name).read_bytes();v=pydicom.dcmread(out/name);kwargs={}
 if kind=='extended-offsets':kwargs['extended_offsets']=(v.ExtendedOffsetTable,v.ExtendedOffsetTableLengths)
 got=list(generate_frames(v.PixelData,number_of_frames=3,**kwargs));assert [sha(z) for z in got]==[sha(z) for z in frames]
 rows.append(dict(file=name,sha=sha(wire),bytes=len(wire),source=src.name,sourceSHA=sha(b),frameSHA=[sha(z) for z in frames],frameBytes=[len(z) for z in frames],kind=kind))
print(json.dumps(rows,separators=(',',':')))
