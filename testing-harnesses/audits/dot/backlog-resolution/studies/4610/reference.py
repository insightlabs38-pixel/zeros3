"""Actual XFS prototype external data and directory-format reference."""
import pathlib,sys,json,hashlib,stat,pyfsxfs,struct
root=pathlib.Path(sys.argv[1]);q=json.load(open('studies/4609/out/result.json'));p=root/q['file'];sha=lambda b:hashlib.sha256(b).hexdigest();h=hashlib.sha256()
with p.open('rb') as f:
 for b in iter(lambda:f.read(1<<20),b''):h.update(b)
assert h.hexdigest()==q['sourceSHA'];v=pyfsxfs.volume();v.open(str(p));entries=[]
f=p.open('rb');s=f.read(512);u32=lambda z,p:struct.unpack_from('>I',z,p)[0];u16=lambda z,p:struct.unpack_from('>H',z,p)[0];u64=lambda z,p:struct.unpack_from('>Q',z,p)[0];bs=u32(s,4);agblocks=u32(s,84);isz=u16(s,104);inop=u16(s,106)
def record(n):
 fsb=n>>s[123];ag=fsb>>s[124];agb=fsb&((1<<s[124])-1);off=(ag*agblocks+agb)*bs+(n&(inop-1))*isz;f.seek(off);z=f.read(isz);assert z[:2]==b'IN' and u64(z,152)==n;return z,off
def walk(e,path,parent):
 mode=e.get_file_mode();z,off=record(e.inode_number);row=dict(path=path,inode=e.inode_number,parent=parent,mode=mode,size=e.size,inodeSize=u64(z,56),format=z[5],inodeOffset=off,recordSHA=sha(z),extents=[],uid=e.owner_identifier,gid=e.group_identifier,mtime=e.get_modification_time_as_integer(),xattrs=[])
 if stat.S_ISREG(mode):
  size=e.get_size();h=hashlib.sha256()
  for at in range(0,size,65536):raw=e.read_buffer_at_offset(min(65536,size-at),at);assert len(raw)==min(65536,size-at);h.update(raw)
  row.update(sha=h.hexdigest(),extents=[e.get_extent(i) for i in range(e.number_of_extents)])
 if stat.S_ISLNK(mode):r=e.get_symbolic_link_target();r=r.encode() if isinstance(r,str) else r;row.update(targetSHA=sha(r),targetBytes=len(r))
 for i in range(e.number_of_extended_attributes):
  a=e.get_extended_attribute(i);n=a.get_size();z=a.read_buffer_at_offset(n,0);assert len(z)==n;row['xattrs'].append(dict(name=a.name,size=n,sha=sha(z)))
 entries.append(row)
 if stat.S_ISDIR(mode):
  row['children']=e.number_of_sub_file_entries
  for i in range(e.number_of_sub_file_entries):
   c=e.get_sub_file_entry(i);walk(c,path.rstrip('/')+'/'+c.name,e.inode_number)
r=v.get_root_directory();walk(r,'/',r.inode_number);v.close();f.close()
want={x['path']:x for x in q['files']};got={x['path']:x for x in entries if stat.S_ISREG(x['mode'])};assert set(got)==set(want)
for k,w in want.items():assert got[k]['sha']==w['sha'] and got[k]['size']==w['bytes']
assert next(x for x in entries if x['path']=='/link')['targetSHA']==q['linkSHA']
print(json.dumps(dict(fileSHA=q['sourceSHA'],rows=entries),separators=(',',':')))
