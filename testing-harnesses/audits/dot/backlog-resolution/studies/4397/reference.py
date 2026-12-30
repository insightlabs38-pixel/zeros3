"""Authenticated page-group read geometry and exact field values on actual complex wave."""
import pathlib,sys,json,hashlib,struct,math,collections,bisect,random,zlib,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();w=json.load(open('studies/4380/out/result.json'))
b=(root/w['file']).read_bytes();assert sha(b)==w['sourceSHA'];wire=b[w['wireOffset']:w['wireOffset']+w['wireBytes']];assert sha(wire)==w['wireSHA']
bits=np.unpackbits(np.frombuffer(wire,dtype=np.uint8));pos=0;ng=w['groups']
def take(n,width):
 global pos
 k=n*width;assert pos+k<=len(bits)
 if width==0:x=np.zeros(n,dtype=np.uint64)
 else:x=bits[pos:pos+k].reshape(n,width).astype(np.uint64)@(np.uint64(1)<<np.arange(width-1,-1,-1,dtype=np.uint64))
 pos+=k;return x
def align():
 global pos
 k=(-pos)%8;assert not np.any(bits[pos:pos+k]);pos+=k
refs=take(ng,w['refBits']);align();widths=take(ng,w['widthBits'])+w['widthRef'];align();lengths=take(ng,w['lengthBits'])*w['lengthInc']+w['lengthRef'];lengths[-1]=w['lastLength'];align()
assert pos//8==w['descriptorBytes']
starts=np.concatenate(([0],np.cumsum(lengths,dtype=np.int64)));offsets=pos+np.concatenate(([0],np.cumsum(lengths*widths,dtype=np.int64)));assert int(starts[-1])==w['points']
with (root/w['file']).open('rb') as fd:
 g=e.codes_grib_new_from_file(fd)
 try:truth=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');missingValue=e.codes_get(g,'missingValue');assert sha(truth.tobytes())==w['valueSHA']
 finally:e.codes_release(g)
rng=random.Random(4397);ranges=[]
for n in (1,4,64,4096,65536):
 for k in range(24):
  a=rng.randrange(w['points']-n+1);ranges.append((a,a+n))
ranges += [(0,1),(w['points']-1,w['points']),(0,w['points'])]
arms=[]
for pageGroups in (1,8,32,64,128,256,1024):
 pages=[];encoded=bytearray(b'GCP1'+bytes.fromhex(w['wireSHA'])+struct.pack('>QQ',ng,pageGroups))
 for at in range(0,ng,pageGroups):
  end=min(ng,at+pageGroups);lo=int(offsets[at])//8;hi=(int(offsets[end])+7)//8;z=wire[lo:hi]
  p=(at,end,int(starts[at]),int(starts[end]),lo,hi,sha(z));pages.append(p)
  encoded.extend(struct.pack('>IIQQQQ',at,end,p[2],p[3],lo,hi)+bytes.fromhex(p[6]))
 # Verify page directory is exact serialized metadata with source commitment.
 assert len(encoded)==52+72*len(pages)
 results=[]
 for lo,hi in ranges:
  ga=bisect.bisect_right(starts,lo)-1;gz=bisect.bisect_left(starts,hi)-1
  chosen=range(ga//pageGroups,gz//pageGroups+1);out=np.empty(hi-lo,dtype='>f8');cover=np.zeros(hi-lo,dtype=np.uint8);reads=0;decodedGroups=0
  for pidx in chosen:
   a,end,_,_,off,stop,dig=pages[pidx]
   with (root/w['file']).open('rb') as fd:fd.seek(w['wireOffset']+off);z=fd.read(stop-off)
   assert sha(z)==dig;reads+=len(z);pbits=np.unpackbits(np.frombuffer(z,dtype=np.uint8))
   for j in range(max(a,ga),min(end,gz+1)):
    start=int(starts[j]);finish=int(starts[j+1]);width=int(widths[j]);gr=int(refs[j]);x,y=max(start,lo),min(finish,hi);n=y-x
    if width==0:values=np.full(n,missingValue if gr==(1<<w['refBits'])-1 else gr*0.1,dtype=np.float64)
    else:
     bit=int(offsets[j])-off*8+(x-start)*width;sub=pbits[bit:bit+n*width];assert len(sub)==n*width
     c=sub.reshape(n,width).astype(np.uint64)@(np.uint64(1)<<np.arange(width-1,-1,-1,dtype=np.uint64));values=np.where(c==(1<<width)-1,missingValue,(c+gr)*0.1)
    out[x-lo:y-lo]=values;cover[x-lo:y-lo]+=1;decodedGroups+=1
  assert np.all(cover==1) and out.tobytes()==truth[lo:hi].tobytes()
  results.append(dict(lo=lo,hi=hi,pages=len(chosen),wireRead=reads,groups=decodedGroups,sha=sha(out.tobytes())))
 arms.append(dict(pageGroups=pageGroups,pages=len(pages),directoryBytes=len(encoded),directoryZlib=len(zlib.compress(encoded,9)),directorySHA=sha(encoded),results=results));print(pageGroups,len(pages),len(encoded),sum(q['wireRead'] for q in results[:-1]),file=sys.stderr,flush=True)
print(json.dumps({'source':w['file'],'sourceSHA':w['sourceSHA'],'wireBytes':len(wire),'descriptorBytes':w['descriptorBytes'],'queries':len(ranges),'arms':arms},separators=(',',':')))
