"""Actual selected WriteBatch value ranges from authenticated original fragment spans."""
import pathlib,sys,json,hashlib,random,struct,plyvel
root=pathlib.Path(sys.argv[1]);external=pathlib.Path(sys.argv[2]);s=pathlib.Path('studies/4708/reference.py').read_text();ns={};exec(s[:s.index("out=[]\nfor r in src['rows']:")],ns);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for study,profile,proof in [('4707','mixed','4708')]:
 r=next(x for x in json.load(open(f'studies/{proof}/out/reference.json'))['rows'] if x['profile']==profile);p=root/profile
 db=plyvel.DB(str(external/profile),create_if_missing=False);values={}
 for w in r['wal']:
  b=(p/f"{w['number']:06}.log").read_bytes();records,fr=ns['logs'](b);groups=[];cur=[]
  for f in fr:
   cur.append(f)
   if f['type'] in (1,4):groups.append(cur);cur=[]
  assert not cur and len(groups)==len(records)
  for rec,group in zip(records,groups):
   seq,count=struct.unpack_from('<QI',rec);i=12;logical=0;spans=[]
   for f in group:spans.append((logical,logical+f['bytes'],f));logical+=f['bytes']
   assert logical==len(rec)
   for j in range(count):
    t=rec[i];i+=1;k,i=ns['field'](rec,i);start=i;n=0
    if t==1:n,i=ns['var'](rec,i);start=i;i+=n
    v=rec[start:start+n];values[k]=dict(seq=seq+j,type=t,value=v,start=start,spans=spans,source=b,recordBytes=sum(f['bytes']+7 for f in group))
   assert i==len(rec)
 rows=[];total=dict(queries=0,outputBytes=0,fullRecordInput=0,selectedFragmentInput=0,wholeWALInput=0)
 for k,v in sorted(values.items()):
  if v['type']!=1:continue
  external_value=db.get(k);assert external_value==v['value'];n=len(external_value)
  for at,nn in [(0,min(73,n)),(n//2,min(4096,n-n//2)),(max(0,n-73),min(73,n)),(n,0)]:
   a,b=v['start']+at,v['start']+at+nn;parts=[];physical=0
   for lo,hi,f in v['spans']:
    x,y=max(a,lo),min(b,hi)
    if x>=y:continue
    raw=v['source'][f['offset']:f['offset']+7+f['bytes']];assert sha(raw[7:])==f['sha'];c,decl,t=struct.unpack_from('<IHB',raw);assert c==ns['mask'](ns['crc'](bytes([t])+raw[7:])) and decl==f['bytes'];parts.append(raw[7+x-lo:7+y-lo]);physical+=len(raw)
   result=b''.join(parts);assert result==external_value[at:at+nn]
   total['queries']+=1;total['outputBytes']+=nn;total['fullRecordInput']+=v['recordBytes'];total['selectedFragmentInput']+=physical;total['wholeWALInput']+=len(v['source']);rows.append(dict(key=k.hex(),offset=at,bytes=nn,sha=sha(result),sequence=v['seq'],valueBytes=n,selectedFragmentInput=physical,fullRecordInput=v['recordBytes']))
 db.close();out.append(dict(study=study,profile=profile,**total,rows=rows))
print(json.dumps(dict(rows=out),separators=(',',':')))
