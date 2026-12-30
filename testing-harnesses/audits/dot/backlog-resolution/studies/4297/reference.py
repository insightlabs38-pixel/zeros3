import pathlib,sys,hashlib,json,struct,warnings
import pydicom
from pydicom.tag import Tag
from pydicom.encaps import generate_fragments,generate_frames
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';sha=lambda b:hashlib.sha256(b).hexdigest()
names=['SC_rgb_rle.dcm','SC_rgb_rle_2frame.dcm','SC_rgb_rle_16bit.dcm','SC_rgb_rle_16bit_2frame.dcm','SC_rgb_rle_32bit.dcm','SC_rgb_rle_32bit_2frame.dcm','SC_rgb_small_odd.dcm','SC_rgb_small_odd_big_endian.dcm','SC_rgb_small_odd_jpeg.dcm','SC_rgb_jpeg.dcm','SC_rgb_jpeg_dcmtk.dcm','SC_rgb_jpeg_gdcm.dcm','SC_rgb_jpeg_lossy_gdcm.dcm','SC_rgb_jpeg_dcmd.dcm','SC_rgb_jpeg_app14_dcmd.dcm','SC_rgb_jls_lossy_line.dcm','SC_rgb_jls_lossy_sample.dcm','SC_ybr_full_422_uncompressed.dcm','MR_small.dcm','MR_small_implicit.dcm','MR_small_bigendian.dcm','MR_small_RLE.dcm','MR_small_jp2klossless.dcm','MR_small_jpeg_ls_lossless.dcm','JPEG2000-embedded-sequence-delimiter.dcm','priv_SQ.dcm','nested_priv_SQ.dcm','UN_sequence.dcm','image_dfl.dcm','meta_missing_tsyntax.dcm','no_meta_group_length.dcm','MR_truncated.dcm']
LONG={'OB','OD','OF','OL','OV','OW','SQ','SV','UC','UN','UR','UT','UV'}
def head(b,p,order,explicit):
 if p+8>len(b):raise ValueError('element header')
 g,e=struct.unpack_from(order+'HH',b,p);tag=(g,e)
 if g==0xfffe or not explicit:return tag,None,struct.unpack_from(order+'I',b,p+4)[0],p+8
 vr=b[p+4:p+6].decode('ascii')
 if not vr.isupper():raise ValueError('explicit VR')
 if vr in LONG:
  if p+12>len(b) or b[p+6:p+8]!=b'\0\0':raise ValueError('long VR header')
  return tag,vr,struct.unpack_from(order+'I',b,p+8)[0],p+12
 return tag,vr,struct.unpack_from(order+'H',b,p+6)[0],p+8
def skip_dataset(b,p,order,explicit,depth):
 if depth>64:raise ValueError('depth')
 while p<len(b):
  tag,vr,n,q=head(b,p,order,explicit)
  if tag==(0xfffe,0xe00d):
   if n!=0:raise ValueError('item delimiter length')
   return q
  if tag[0]==0xfffe:raise ValueError('unexpected item')
  p=skip_element(b,q,vr,n,order,explicit,depth)
 raise ValueError('unterminated item')
def skip_element(b,p,vr,n,order,explicit,depth):
 if n!=0xffffffff:
  if n%2 or p+n>len(b):raise ValueError('element extent')
  return p+n
 if depth>64:raise ValueError('depth')
 inner=explicit if vr!='UN' else False
 while p<len(b):
  tag,_,n,q=head(b,p,order,False)
  if tag==(0xfffe,0xe0dd):
   if n!=0:raise ValueError('sequence delimiter length')
   return q
  if tag!=(0xfffe,0xe000):raise ValueError('sequence item')
  if n==0xffffffff:p=skip_dataset(b,q,order,inner,depth+1)
  else:
   if n%2 or q+n>len(b):raise ValueError('item extent')
   p=q+n
 raise ValueError('unterminated sequence')
def parse(b):
 if len(b)<132 or b[128:132]!=b'DICM':raise ValueError('Part10 marker')
 p=132;meta=[];ts=None;claim=None
 while p+8<=len(b) and b[p:p+2]==b'\x02\0':
  tag,vr,n,q=head(b,p,'<',True)
  if n==0xffffffff or n%2 or q+n>len(b):raise ValueError('meta extent')
  if tag==(2,0):claim=q+n+struct.unpack_from('<I',b,q)[0]
  if tag==(2,0x10):ts=b[q:q+n].rstrip(b'\0 ').decode('ascii')
  meta.append(dict(tag=f'{tag[0]:04x}{tag[1]:04x}',offset=p,value=q,size=n,sha=sha(b[p:q+n])));p=q+n
 if claim!=p:raise ValueError('meta group length')
 if not ts:raise ValueError('missing transfer syntax')
 if ts=='1.2.840.10008.1.2.1.99':return dict(status='deflated dataset opaque',syntax=ts,dataOffset=p,meta=meta)
 if ts=='1.2.840.10008.1.2':order,explicit='<',False
 elif ts=='1.2.840.10008.1.2.2':order,explicit='>',True
 elif ts=='1.2.840.10008.1.2.1' or ts.startswith('1.2.840.10008.1.2.4.') or ts=='1.2.840.10008.1.2.5':order,explicit='<',True
 else:return dict(status='unknown transfer syntax opaque',syntax=ts,dataOffset=p,meta=meta)
 start=p;elements=[];pixel=None;frames=1;ext=None;extlen=None
 while p<len(b):
  tag,vr,n,q=head(b,p,order,explicit)
  if tag[0]==0xfffe:raise ValueError('unexpected top-level item')
  end=skip_element(b,q,vr,n,order,explicit,0)
  elements.append(dict(tag=f'{tag[0]:04x}{tag[1]:04x}',offset=p,value=q,declared=n,end=end,sha=sha(b[p:end])))
  if tag==(0x28,8) and n!=0xffffffff:frames=int(b[q:q+n].strip(b' \0'))
  if tag==(0x7fe0,1) and n!=0xffffffff:ext=list(struct.unpack(order+'Q'*(n//8),b[q:q+n]))
  if tag==(0x7fe0,2) and n!=0xffffffff:extlen=list(struct.unpack(order+'Q'*(n//8),b[q:q+n]))
  if tag==(0x7fe0,0x10):
   if pixel is not None:raise ValueError('duplicate pixels')
   pixel=dict(offset=q,declared=n,end=end,rawSHA=sha(b[q:end-(8 if n==0xffffffff else 0)]))
   if n==0xffffffff:
    at=q;items=[]
    while at<end-8:
     t,_,l,v=head(b,at,'<',False)
     if t!=(0xfffe,0xe000) or l==0xffffffff or l%2 or v+l>end-8:raise ValueError('pixel item extent')
     items.append((at,v,l));at=v+l
    if not items or at!=end-8:raise ValueError('pixel fragments')
    _,v,l=items[0]
    if l%4:raise ValueError('BOT width')
    bot=list(struct.unpack('<'+'I'*(l//4),b[v:v+l]));fr=items[1:]
    if not fr:raise ValueError('no fragments')
    offsets=[x[0]-fr[0][0] for x in fr];frag=[dict(item=a,offset=v,size=l,sha=sha(b[v:v+l])) for a,v,l in fr]
    if bot and (bot[0]!=0 or sorted(set(bot))!=bot or any(x not in offsets for x in bot)):raise ValueError('BOT boundaries')
    pixel.update(bot=bot,fragments=frag)
  p=end
 if p!=len(b):raise ValueError('dataset end')
 if pixel and pixel['declared']==0xffffffff:
  fr=pixel['fragments'];starts=pixel['bot'];first=fr[0]['item'];offsets=[x['item']-first for x in fr]
  if ext is not None:
   if starts or extlen is None or len(ext)!=len(extlen) or len(ext)!=frames or ext[0]!=0 or sorted(set(ext))!=ext or any(x not in offsets for x in ext):raise ValueError('extended offsets')
   starts=ext;pixel['extended']=ext;pixel['extendedLength']=extlen
  if not starts and frames==1:starts=[0]
  if starts:
   if len(starts)!=frames:raise ValueError('frame count')
   idx=[offsets.index(x) for x in starts]+[len(fr)];frameRows=[]
   for j in range(frames):
    f=fr[idx[j]:idx[j+1]];assert f;payload=b''.join(b[x['offset']:x['offset']+x['size']] for x in f)
    if ext is not None and (len(f)!=1 or not extlen[j]<=len(payload)<=extlen[j]+1):raise ValueError('extended frame extent')
    frameRows.append(dict(frame=j,fragmentStart=idx[j],fragmentCount=len(f),bytes=len(payload),sha=sha(payload)))
   pixel['frames']=frameRows
  else:pixel['frameLayout']='unproved without offsets'
 return dict(status='verified physical',syntax=ts,dataOffset=start,meta=meta,elements=elements,pixel=pixel,numberOfFrames=frames)
result=[]
for name in names:
 b=(root/name).read_bytes();q=dict(file=name,sourceSHA=sha(b),bytes=len(b))
 try:x=parse(b)
 except (ValueError,UnicodeError,struct.error) as e:x=dict(status='opaque/refused physical interpretation',reason=str(e))
 if x['status']=='verified physical':
  with warnings.catch_warnings():warnings.simplefilter('ignore');d=pydicom.dcmread(root/name)
  assert str(d.file_meta.TransferSyntaxUID)==x['syntax'];pix=x['pixel']
  if pix:
   r=d.get_item(Tag(0x7fe00010));assert r.value_tell==pix['offset'] and r.length==pix['declared'] and sha(r.value)==pix['rawSHA'],name
   if pix['declared']==0xffffffff:
    refs=list(generate_fragments(r.value));assert len(refs)==len(pix['fragments'])+1
    assert [sha(z) for z in refs[1:]]==[z['sha'] for z in pix['fragments']],name
    if 'frames' in pix:
     got=list(generate_frames(r.value,number_of_frames=x['numberOfFrames']))
     assert [sha(z) for z in got]==[z['sha'] for z in pix['frames']],name
 result.append(dict(**q,**x))
print(json.dumps(result,separators=(',',':')))
