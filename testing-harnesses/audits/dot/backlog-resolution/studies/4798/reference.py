"""Original external uncompressed PostgreSQL TOAST value and selected chunk proof."""
import pathlib,sys,json,struct,csv,re,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];sha=g['sha']
def scan(z):
 for j in range(len(z)//8192):
  p=z[j*8192:(j+1)*8192];h=header(p,j)
  if h is None:continue
  for v in items(p,h):
   if v['lp_flags']==1:
    th,q,n=tuplehead(p,v['lp_off'],v['lp_len']);yield j,v['lp'],th,q,n,v['lp_off']
def varlena(q,at):
 if q[at]&1:
  n=q[at]>>1;assert n>0 and at+n<=len(q);return q[at+1:at+n],at+1
 at=(at+3)//4*4;v=struct.unpack_from('<I',q,at)[0];n=v>>2;assert v&3==0 and 4<=n<=len(q)-at;return q[at+4:at+n],at+4
root=pathlib.Path(sys.argv[1]);identity=next(csv.DictReader(open('studies/4798/out/toast-identity.csv')));toastoid=int(identity['reltoastrelid']);out=[]
for a in json.load(open('studies/4792/out/source.json')):
 s=root/a['stage'];base=(s/'toast_base.bin').read_bytes();toast=(s/'toast_heap.bin').read_bytes();known={x['file']:x for x in a['files']};assert sha(base)==known['toast_base.bin']['sourceSHA'] and sha(toast)==known['toast_heap.bin']['sourceSHA'];rows={};chunks=collections.defaultdict(dict)
 for b,lp,th,q,n,off in scan(base):
  assert n==2;at=th['t_hoff'];key=struct.unpack_from('<q',q,at)[0];at+=8;null=th['t_bits'] is not None and th['t_bits'][1]=='0';p=None
  if not null:
   assert q[at:at+2]==bytes((1,18)) and at+18==len(q);raw,ext,value,rel=struct.unpack_from('<iIII',q,at+2);assert rel==toastoid and raw>=4 and raw-4==ext&0x3fffffff and ext>>30==0;p=dict(raw=raw,external=ext,valueID=value,toastOID=rel)
  rows[f'({b},{lp})']=(key,p)
 for b,lp,th,q,n,off in scan(toast):
  assert n==3;at=th['t_hoff'];vid,seq=struct.unpack_from('<Ii',q,at);raw,st=varlena(q,at+8);assert seq>=0 and len(raw)>0;entry=dict(sequence=seq,block=b,lp=lp,offset=off+st,bytes=len(raw),sha=sha(raw));chunks[vid].setdefault(seq,[]).append((raw,entry))
 res=[]
 for q in csv.DictReader(open(s/'toast-visible.csv')):
  key,p=rows[q['ctid']];assert key==int(q['k']);
  if p is None:assert q['octet_length']=='' and q['md5']=='';res.append(dict(ctid=q['ctid'],key=key,null=True));continue
  c=chunks[p['valueID']];assert sorted(c)==list(range(len(c))) and all(len(v)==1 for v in c.values());actual=b''.join(c[i][0][0] for i in range(len(c)));assert len(actual)==p['external']==int(q['octet_length']) and hashlib.md5(actual).hexdigest()==q['md5'];entry=[c[i][0][1] for i in range(len(c))];qs=[];n=len(actual)
  for off,k in [(0,min(17,n)),(max(0,min(n,1996)-8),min(41,n-max(0,min(n,1996)-8))),(n//2,min(37,n-n//2)),(max(0,n-17),min(17,n)),(n,0)]:
   pos=0;blocks=set()
   for v in entry:
    if pos<off+k and pos+v['bytes']>off:blocks.add(v['block'])
    pos+=v['bytes']
   qs.append(dict(offset=off,count=k,sha=sha(actual[off:off+k]),physicalBytes=8192*len(blocks) if k else 0))
  res.append(dict(ctid=q['ctid'],key=key,null=False,pointer=p,chunks=entry,sha=sha(actual),ranges=qs))
 out.append(dict(stage=a['stage'],baseSHA=sha(base),toastSHA=sha(toast),toastOID=toastoid,physicalValueIDs=len(chunks),values=res))
print(json.dumps(out,separators=(',',':')))
