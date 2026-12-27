import hashlib,pathlib,json,struct
import numpy as np,blosc2
p=pathlib.Path(__file__).parent
rows=[]
def h(x):return hashlib.sha256(x).hexdigest()
for producer in ['asarray','full']:
 for base,dtype,fill in [('zeros','<i2',0),('nan','<f4',np.nan),('repeated','<i2',17)]:
  label=producer+'-'+base
  a=np.full((12,8,8),fill,dtype=dtype);cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1)
  f=p/(label+'.b2nd');kwargs=dict(chunks=(4,4,4),blocks=(2,2,2),cparams=cparams,storage=blosc2.Storage(urlpath=str(f),mode='w',contiguous=True))
  x=blosc2.asarray(a,**kwargs) if producer=='asarray' else blosc2.full(a.shape,fill,dtype=dtype,**kwargs)
  for stage in [0,1,2]:
   if stage==1:
    x[0:2,0:2,0:2]=3;a[0:2,0:2,0:2]=3
   if stage==2:
    x[0:2,0:2,0:2]=fill;a[0:2,0:2,0:2]=fill
   b=f.read_bytes();v=x[...];assert np.array_equal(v,a,equal_nan=True)
   y=blosc2.open(str(f),mode='r');assert np.array_equal(y[...],a,equal_nan=True);del y
   head=struct.unpack_from('>i',b,11)[0];csize=struct.unpack_from('>q',b,39)[0];i=head+csize;tr=struct.unpack_from('>I',b,len(b)-22)[0]
   indexlen=struct.unpack_from('<I',b,i+12)[0] if i<len(b)-tr else 0
   if indexlen:
    assert i+indexlen==len(b)-tr
    data=blosc2.decompress2(b[i:i+indexlen]);offsets=struct.unpack('<'+'Q'*(len(data)//8),data)
   else:offsets=()
   special=[o>>56 for o in offsets if o>=2**63];regular=[o for o in offsets if o<2**63]
   physical=set()
   for o in regular:
    at=head+o;assert at+16<=i;size=struct.unpack_from('<I',b,at+12)[0];assert 16<=size<=i-at;physical.add((at,size))
   sortedparts=sorted(physical);pos=head
   for off,n in sortedparts:assert off==pos;pos+=n
   # Actual old unreachable bytes may remain when a chunk is replaced by a special offset; report this rather than claiming complete coverage.
   row={'label':label,'stage':stage,'frame_bytes':len(b),'data_bytes':csize,'offsets':len(offsets),'special_codes':special,'regular_offsets':regular,'unique_regular':len(physical),'physical_referenced_bytes':sum(n for _,n in physical),'physical_contiguous_end':pos,'data_end':i,'index_bytes':indexlen,'frame_sha':h(b),'logical_sha':h(v.tobytes())}
   rows.append(row); print(label,stage,'frame',len(b),'data',csize,'offsets',len(offsets),'special',len(special),set(special),'unique regular',len(physical),'reachable',sum(n for _,n in physical),'end',pos,i)
  del x
(p/'results.json').write_text(json.dumps(rows,indent=2)+'\n')
