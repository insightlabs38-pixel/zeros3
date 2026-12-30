import pathlib,sys,json,struct,hashlib,re,collections
src=pathlib.Path('studies/4823/reference.py').read_text();g={};exec(src[:src.index('\nout=[]')],g);crc32c=g['crc32c'];sha=g['sha'];root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4832/out/reference.json')):
 name=a['name'];p=(root/(name+'.bin')).read_bytes();assert sha(p)==a['sourceSHA'];records=[]
 for line in (root/(name+'.dump')).read_text().splitlines():
  m=re.search(r'len \(rec/tot\):\s*(\d+)/\s*(\d+), tx:\s*(\d+), lsn: ([0-9A-F]+)/([0-9A-F]+), prev ([0-9A-F]+)/([0-9A-F]+)',line);assert m,line
  recLen,total,tx=map(int,m.groups()[:3]);lsn=int(m[4],16)<<32|int(m[5],16);prev=int(m[6],16)<<32|int(m[7],16);at=lsn-a['start'];parts=[];raw=bytearray();remaining=total
  while remaining:
   block,off=divmod(at,8192);q=a['pages'][block];assert q['mode']=='current'
   if off==0:
    assert q['flags']&1 and q['remaining']==remaining,(name,lsn,block,remaining,q);off=40 if q['flags']&2 else 24;at=block*8192+off
   take=min(remaining,8192-off);raw+=p[at:at+take];parts.append(dict(block=block,offset=off,bytes=take));at+=take;remaining-=take
  size,xid,prior,info,rmid,pad,crc=struct.unpack_from('<IIQBBHI',raw);assert size==total and xid==tx and prior==prev and len(raw)==size
  assert crc32c(raw[24:]+raw[:20])==crc,(name,lsn,crc,crc32c(raw[24:]+raw[:20]))
  records.append(dict(lsn=lsn,prev=prev,total=total,xid=xid,info=info,rmid=rmid,crc=crc,sha=sha(raw),parts=parts))
 out.append(dict(name=name,sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],system=a['system'],timeline=a['timeline'],start=a['start'],records=records))
print(json.dumps(out,separators=(',',':')))
