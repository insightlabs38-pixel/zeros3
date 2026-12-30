import pathlib,sys,json,struct,hashlib,re,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();src=json.load(open('studies/4831/out/source.json'));m={x['file']:x for x in src['files']}
for f,x in m.items():assert sha((root/f).read_bytes())==x['sourceSHA']
p=(root/'control.bin').read_bytes();system=struct.unpack_from('<Q',p)[0];segmentBytes=struct.unpack_from('<I',p,228)[0];assert segmentBytes==1048576;out=[]
for a in src['segments']:
 name=a['segment'];p=(root/(name+'.bin')).read_bytes();timeline=int(name[:8],16);start=(int(name[8:16],16)*(2**32//segmentBytes)+int(name[16:],16))*segmentBytes;pages=[]
 for i in range(0,len(p),8192):
  b=p[i:i+8192];magic,flags,tli,addr,rem=struct.unpack_from('<HHIQI',b)
  if not any(b):mode='zero'
  elif magic==0xd116 and flags&~15==0 and tli==timeline and addr==start+i:
   mode='current';assert bool(flags&2)==(i==0);assert bool(flags&1 or flags&8)==bool(rem)
   if i==0:assert struct.unpack_from('<QII',b,24)==(system,segmentBytes,8192)
  else:mode='nonmatching'
  pages.append(dict(block=i//8192,mode=mode,magic=magic,flags=flags,timeline=tli,address=addr,remaining=rem,sha=sha(b)))
 records=[]
 for line in (root/(name+'.dump')).read_text().splitlines():
  v=re.search(r'lsn: ([0-9A-F]+)/([0-9A-F]+)',line);assert v;lsn=int(v[1],16)<<32|int(v[2],16);assert start<=lsn<start+segmentBytes and pages[(lsn-start)//8192]['mode']=='current';records.append(lsn)
 q=[dict(block=i,sha=pages[i]['sha']) for i in (0,1,16,32,64,127) if pages[i]['mode']=='current'];counts=collections.Counter(x['mode'] for x in pages)
 out.append(dict(name=name,sourceSHA=sha(p),sourceBytes=len(p),system=system,timeline=timeline,start=start,pages=pages,counts=dict(counts),externalRecords=len(records),firstRecord=records[0],lastRecord=records[-1],dumpExit=a['dumpExit'],selected=q))
print(json.dumps(out,separators=(',',':')))
