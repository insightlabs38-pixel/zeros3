import pathlib,sys,json,struct,hashlib,csv
p=pathlib.Path('studies/4823/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);crc32c=g['crc32c'];sha=g['sha'];root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4825/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 db=int(next(csv.DictReader(open(d/'database.csv')))['oid']);rows=list(csv.DictReader(open(d/'mapped.csv')));q={x['relisshared']:{} for x in rows}
 for r in rows:
  oid,num=int(r['oid']),int(r['filenode']);assert r['filepath']==(f'global/{num}' if r['relisshared']=='t' else f'base/{db}/{num}');q[r['relisshared']][oid]=num
 for label,isShared in [('global',True),('local',False)]:
  p=(d/(label+'.bin')).read_bytes();assert len(p)==524;magic,count=struct.unpack_from('<II',p);assert magic==0x592717 and 0<=count<=64;crc=struct.unpack_from('<I',p,520)[0];assert crc32c(p[:520])==crc
  entries=[dict(oid=i,filenode=j) for i,j in struct.iter_unpack('<II',p[8:8+count*8])];assert {r['oid']:r['filenode'] for r in entries}==q['t' if isShared else 'f'];out.append(dict(stage=a['stage'],scope=label,database=0 if isShared else db,sourceSHA=sha(p),sourceBytes=len(p),crc=crc,entries=entries))
for i in [0,1]:
 x={q['oid']:q['filenode'] for q in out[i]['entries']};y={q['oid']:q['filenode'] for q in out[i+2]['entries']};z={q['oid']:q['filenode'] for q in out[i+4]['entries']}
 print('',end='')
 if i==1:assert x!=y and y==z
 else:assert x==y and y!=z
print(json.dumps(out,separators=(',',':')))
