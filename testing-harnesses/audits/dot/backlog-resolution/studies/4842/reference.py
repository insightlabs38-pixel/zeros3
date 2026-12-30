import pathlib,sys,json,struct,hashlib,re
src=pathlib.Path('studies/4823/reference.py').read_text();g={};exec(src[:src.index('\nout=[]')],g);crc32c=g['crc32c'];sha=g['sha'];root=pathlib.Path(sys.argv[1]);m=json.load(open('studies/4839/out/reference.json'));files={}
for a in m:
 p=(root/(a['name']+'.bin')).read_bytes();assert sha(p)==a['sourceSHA'];files[a['start']]=(a,p)
size=m[0]['sourceBytes'];out=[]
lines=pathlib.Path('studies/4841/out/continuous.dump').read_text().splitlines()
for a in m:
 records=[]
 for line in lines:
  v=re.search(r'len \(rec/tot\):\s*(\d+)/\s*(\d+), tx:\s*(\d+), lsn: ([0-9A-F]+)/([0-9A-F]+), prev ([0-9A-F]+)/([0-9A-F]+)',line);assert v
  recLen,total,tx=map(int,v.groups()[:3]);lsn=int(v[4],16)<<32|int(v[5],16);prev=int(v[6],16)<<32|int(v[7],16);at=lsn;parts=[];raw=bytearray();remaining=total
  if not a["start"]<=lsn<a["start"]+size:continue
  while remaining:
   start=at//size*size;assert start in files,(a['name'],lsn,at);h,p=files[start];block,off=divmod(at-start,8192);q=h['pages'][block];assert q['mode']=='current'
   if off==0:
    assert q['flags']&1 and q['remaining']==remaining,(lsn,at,remaining,q);off=40 if q['flags']&2 else 24;at=start+block*8192+off
   take=min(remaining,8192-off);pos=at-start;raw+=p[pos:pos+take];parts.append(dict(segment=start,block=block,offset=off,bytes=take));at+=take;remaining-=take
  n,xid,prior,info,rmid,pad,crc=struct.unpack_from('<IIQBBHI',raw);assert n==total and xid==tx and prior==prev and crc32c(raw[24:]+raw[:20])==crc
  records.append(dict(lsn=lsn,prev=prev,total=total,xid=xid,info=info,rmid=rmid,crc=crc,sha=sha(raw),crossSegment=len({x['segment'] for x in parts})>1,parts=parts))
 out.append(dict(name=a['name'],sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],system=a['system'],timeline=a['timeline'],start=a['start'],records=records))
print(json.dumps(out,separators=(',',':')))
