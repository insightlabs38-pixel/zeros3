import pathlib,sys,json,struct,hashlib,csv
p=pathlib.Path('studies/4823/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);crc32c=g['crc32c'];sha=g['sha'];Ctrl=g['Ctrl'];p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\ndef items')],g);header=g['header'];root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4828/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 p=(d/'control.bin').read_bytes();c=Ctrl.from_buffer_copy(p);assert crc32c(p[:288])==c.crc and c.checksums==1 and c.state==1
 db=int(next(csv.DictReader(open(d/'database.csv')))['oid']);rows=list(csv.DictReader(open(d/'mapped.csv')));maps={};mapSHAs={}
 for scope in ('global','local'):
  p=(d/(scope+'.bin')).read_bytes();magic,count=struct.unpack_from('<II',p);assert magic==0x592717 and crc32c(p[:520])==struct.unpack_from('<I',p,520)[0];maps[scope]=dict(struct.iter_unpack('<II',p[8:8+count*8]));mapSHAs[scope]=sha(p)
 catalog=[]
 for x in rows:
  name=x['relname']
  if name not in ('pg_class','pg_class_oid_index','pg_database','pg_database_oid_index'):continue
  oid,filenode=int(x['oid']),int(x['filenode']);scope='global' if x['relisshared']=='t' else 'local';assert maps[scope][oid]==filenode and x['filepath']==(f'global/{filenode}' if scope=='global' else f'base/{db}/{filenode}')
  p=(d/(name+'.bin')).read_bytes();assert len(p)%8192==0;pages=[dict(block=i,sha=sha(p[i*8192:(i+1)*8192]),zero=header(p[i*8192:(i+1)*8192],i) is None) for i in range(len(p)//8192)]
  catalog.append(dict(name=name,scope=scope,oid=oid,filenode=filenode,sha=sha(p),bytes=len(p),pages=pages))
 out.append(dict(stage=a['stage'],system=c.system,checkpoint=c.checkpoint,controlSHA=sha((d/'control.bin').read_bytes()),database=db,globalSHA=mapSHAs['global'],localSHA=mapSHAs['local'],catalog=catalog))
assert len(set(x['system'] for x in out))==1 and [x['checkpoint'] for x in out]==sorted(set(x['checkpoint'] for x in out))
assert out[0]['localSHA']!=out[1]['localSHA']==out[2]['localSHA'] and out[0]['globalSHA']==out[1]['globalSHA']!=out[2]['globalSHA']
print(json.dumps(out,separators=(',',':')))
