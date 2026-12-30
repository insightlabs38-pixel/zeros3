"""Exact JPEG2000 physical packet boundaries when SOP/EPH are declared."""
import pathlib,sys,json,hashlib,collections
roots={4426:pathlib.Path(sys.argv[1]),4428:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda x:int.from_bytes(x,'big')
docs=json.load(open('studies/4427/out/result.json'))['rows']+json.load(open('studies/4430/out/result.json'))['rows'];rows=[]
def packet_dir(b,part):
 start,end=part['bodyOffset'],part['bodyOffset']+part['bodyBytes'];z=b[start:end];assert sha(z)==part['bodySHA'];at=start;out=[];seq=0
 while at<end:
  assert b[at:at+2]==b'\xff\x91' and at+6<=end and b[at+2:at+4]==b'\0\4' and u(b[at+4:at+6])==seq%65536,(at,seq)
  base=at;head=at+6;j=head
  while j+1<end and b[j:j+2]!=b'\xff\x92':
   if b[j]==255:assert b[j+1]<0x90,(j,b[j+1]);j+=2
   else:j+=1
  assert j+2<=end and b[j:j+2]==b'\xff\x92'
  data=j+2;j=data
  while j+1<end and b[j:j+2]!=b'\xff\x91':
   if b[j]==255:assert b[j+1]<0x90,(j,b[j+1]);j+=2
   else:j+=1
  stop=j if j+1<end else end
  assert stop>=data
  out.append(dict(seq=seq%65536,offset=base,length=stop-base,headerOffset=head,headerBytes=data-head-2,bodyOffset=data,bodyBytes=stop-data,sha=sha(b[base:stop]),headerSHA=sha(b[head:data-2]),bodySHA=sha(b[data:stop])));at=stop;seq+=1
 assert at==end and b''.join(b[p['offset']:p['offset']+p['length']] for p in out)==z
 return out
for q in docs:
 if q['study'] not in roots:continue
 b=(roots[q['study']]/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];s=q['stream'];assert s['coding']['style']&6==6 and not any(m['marker'] in (0x60,0x61) for m in s['main'])
 rows.append(dict(file=q['file'],study=q['study'],sourceSHA=q['sourceSHA'],tiles=[dict(tile=p['tile'],part=p['part'],bodySHA=p['bodySHA'],packets=packet_dir(b,p)) for p in s['parts']]));print(q['file'],sum(len(x['packets']) for x in rows[-1]['tiles']),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'files':len(rows),'packets':sum(len(t['packets']) for r in rows for t in r['tiles']),'packetBytes':sum(p['length'] for r in rows for t in r['tiles'] for p in t['packets'])},separators=(',',':')))
