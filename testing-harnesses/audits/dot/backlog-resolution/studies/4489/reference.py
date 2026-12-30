"""Exact integer lossless HDF5 scale-offset actual unsigned16 bodies."""
import pathlib,sys,json,hashlib,zlib,struct,math
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for q in json.load(open('studies/4484/out/result.json'))['rows']:
 if 'integer-scale' not in q['file']:continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];params=q['filters'][0]['params'];assert params[0]==2 and params[1]==0 and params[3]==0 and params[4]==2 and params[5]==0 and params[7]==1;chunks=[]
 for c in q['chunks']:
  z=b[c['offset']:c['offset']+c['wireBytes']];assert sha(z)==c['wireSHA'];assert c['mask']==0;w=zlib.decompress(z);nb=int.from_bytes(w[:4],'little');basesize=w[4];base=int.from_bytes(w[5:5+basesize],'little');count=params[2];assert basesize==8 and all(x==0 for x in w[5+basesize:21]) and 0<nb<16 and len(w)==21+(nb*count)//8+1
  stream=int.from_bytes(w[21:],'big');shift=len(w[21:])*8;mask=(1<<nb)-1;vals=[];res=[]
  for i in range(count):shift-=nb;x=(stream>>shift)&mask;res.append(x);vals.append(0 if x==mask else base+x)
  assert stream&((1<<shift)-1)==0
  raw=b''.join(x.to_bytes(2,'little' if params[6]==0 else 'big') for x in vals);assert sha(raw)==c['rawSHA']
  present=[x for x in vals if x!=0];assert min(present)==base
  width=(max(present)-base+1).bit_length();assert width==nb,(q['file'],nb,width,base,max(present))
  value=0
  for x in vals:value=(value<<nb)|(mask if x==0 else x-base)
  data=(value<<shift).to_bytes(len(w[21:]),'big');again=struct.pack('<IB',nb,8)+base.to_bytes(8,'little')+b'\0'*8+data;assert again==w and zlib.compress(again,6)==z
  chunks.append(dict(coordinates=c['coordinates'],bits=nb,base=base,fill=sum(x==0 for x in vals),rawSHA=sha(raw),stageSHA=sha(w),stageBytes=len(w),wireBytes=len(z)))
 rows.append(dict(file=q['file'],chunks=chunks));print(q['file'],len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,chunks=sum(len(r['chunks']) for r in rows),stageBytes=sum(c['stageBytes'] for r in rows for c in r['chunks']),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),fill=sum(c['fill'] for r in rows for c in r['chunks'])),separators=(',',':')))
