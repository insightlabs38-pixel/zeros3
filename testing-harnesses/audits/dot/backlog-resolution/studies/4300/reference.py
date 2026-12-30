import pathlib,sys,json,hashlib,struct,collections
import numpy as np,pydicom
from pydicom.encaps import generate_frames
from pydicom.pixels import pixel_array
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';sha=lambda b:hashlib.sha256(b).hexdigest()
names=['MR_small_RLE.dcm','SC_rgb_rle.dcm','SC_rgb_rle_2frame.dcm','SC_rgb_rle_16bit.dcm','SC_rgb_rle_16bit_2frame.dcm','SC_rgb_rle_32bit.dcm','SC_rgb_rle_32bit_2frame.dcm','rtdose_rle.dcm','rtdose_rle_1frame.dcm']
def decode(wire,rows,cols,samples,width):
 h=struct.unpack_from('<16I',wire);n=h[0];assert n==samples*width and 1<=n<=15 and h[1]==64 and not any(h[n+1:]);offsets=list(h[1:1+n])+[len(wire)];assert offsets==sorted(set(offsets))
 pixels=rows*cols;raw=np.zeros((pixels,samples*width),dtype='u1');stats=collections.Counter();stats['oddSegmentOffset']=sum(x%2 for x in offsets[1:-1]);segments=[]
 for i,(at,end) in enumerate(zip(offsets,offsets[1:])):
  segment=wire[at:end];q=0;decoded=bytearray();cross=0
  while len(decoded)<pixels:
   assert q<len(segment);control=segment[q];q+=1
   if control==128:stats['noop']+=1;continue
   if control<128:
    k=control+1;assert q+k<=len(segment);sample=segment[q:q+k];q+=k;stats['literal']+=1
   else:
    k=257-control;assert q<len(segment);sample=bytes([segment[q]])*k;q+=1;stats['repeat']+=1
   assert len(decoded)+k<=pixels
   if len(decoded)//cols != (len(decoded)+k-1)//cols:cross+=1
   decoded.extend(sample)
  tail=segment[q:];assert tail in (b'',b'\0'),(i,tail.hex(),len(segment),q)
  stats['crossRow']+=cross;stats['pad']+=len(tail);channel=i//width;lane=width-1-i%width
  raw[:,channel*width+lane]=np.frombuffer(decoded,dtype='u1')
  segments.append(dict(segment=i,offset=at,size=end-at,consumed=q,sha=sha(segment),decodedSHA=sha(decoded),crossRow=cross,pad=len(tail)))
 return raw.tobytes(),segments,stats
result=[]
for name in names:
 p=root/name;b=p.read_bytes();d=pydicom.dcmread(p);assert str(d.file_meta.TransferSyntaxUID)=='1.2.840.10008.1.2.5'
 rows,cols,samples,width=int(d.Rows),int(d.Columns),int(d.SamplesPerPixel),int(d.BitsAllocated)//8;assert d.BitsAllocated==d.BitsStored and width in (1,2,4)
 count=int(d.get('NumberOfFrames',1));pixel=d.get_item(pydicom.tag.Tag(0x7fe00010));span=pixel.value;at=8+struct.unpack_from('<I',span,4)[0];locations=[]
 while at<len(span):
  tag1,tag2,n=struct.unpack_from('<HHI',span,at);assert (tag1,tag2)==(0xfffe,0xe000) and at+8+n<=len(span);locations.append((pixel.value_tell+at+8,span[at+8:at+8+n]));at+=8+n
 assert len(locations)==count
 ref=pixel_array(p,raw=True);dtype='<i'+str(width) if d.PixelRepresentation else '<u'+str(width);ref=ref.astype(dtype).reshape(count,rows,cols,samples)
 frames=[]
 for i,w in enumerate(generate_frames(d.PixelData,number_of_frames=count)):
  assert w==locations[i][1];raw,segments,stats=decode(w,rows,cols,samples,width);assert raw==ref[i].tobytes(),(name,i)
  frames.append(dict(frame=i,wireOffset=locations[i][0],wireBytes=len(w),wireSHA=sha(w),rawSHA=sha(raw),rawBytes=len(raw),segments=segments,stats=dict(stats)))
 assert len(frames)==count;result.append(dict(file=name,sourceSHA=sha(b),rows=rows,cols=cols,samples=samples,width=width,frames=frames))
print(json.dumps(result,separators=(',',':')))
