"""Original public unencrypted APFS external logical and physical extent proof."""
import json,pathlib,sys,hashlib,stat,io,struct
import pyfsapfs
root=pathlib.Path(sys.argv[1]);p=root/'apfs.raw';b=p.read_bytes();sha=lambda z:hashlib.sha256(z).hexdigest();q=next(x for x in json.load(open('studies/4553/out/acquire.txt')) if x['file']==p.name);assert sha(b)==q['sha'] and pyfsapfs.check_container_signature(str(p))
target=int(sys.argv[2]);source=json.load(open('studies/4560/out/result.json'));chosen=next(x for x in source['candidates'] if x['xid']==target);bs=source['blockBytes'];view=bytearray(b)
# Explicit test-only historical checkpoint selection. Use the original
# checksum-valid selected descriptor as the bootstrap and hide only newer
# descriptor-ring blocks from this external reader. No original data changes.
view[:bs]=b[chosen['block']*bs:(chosen['block']+1)*bs]
for x in source['candidates']:
 if x['xid']>target:
  for j in x['descActive']:view[j*bs:(j+1)*bs]=b'\0'*bs
f=io.BytesIO(view);c=pyfsapfs.open_file_object(f);assert not c.is_locked();rows=[]
def content(f):
 size=f.get_size();raw=f.read_buffer_at_offset(size,0) if size else b'';assert len(raw)==size;ext=[];at=0
 for i in range(f.get_number_of_extents()):
  off,n,flags=f.get_extent(i);take=min(n,size-at);assert off>=0 and off+n<=len(b) and take>=0
  if take:assert raw[at:at+take]==b[off:off+take]
  ext.append(dict(offset=off,allocated=n,logical=at,bytes=take,flags=flags,sha=sha(b[off:off+take])));at+=take
 assert at==size or not ext
 return dict(size=size,sha=sha(raw),extents=ext,physicalStatus="extent-exact" if at==size else "inline-logical")
def walk(f,path):
 mode=f.get_file_mode();row=dict(path=path,inode=f.get_identifier(),parent=f.get_parent_identifier(),mode=mode,links=f.get_number_of_links(),xattrs=[])
 if stat.S_ISREG(mode):row.update(content(f))
 if stat.S_ISLNK(mode):
  target=f.get_symbolic_link_target();row['linkTargetSHA']=sha(target.encode() if isinstance(target,str) else target)
 for i in range(f.get_number_of_extended_attributes()):
  a=f.get_extended_attribute(i);row['xattrs'].append(dict(name=a.get_name(),**content(a)))
 rows.append(row)
 if stat.S_ISDIR(mode):
  for i in range(f.get_number_of_sub_file_entries()):
   a=f.get_sub_file_entry(i);walk(a,path.rstrip('/')+'/'+a.get_name())
for i in range(c.get_number_of_volumes()):
 v=c.get_volume(i);assert not v.is_locked();walk(v.get_root_directory(),'/')
print(json.dumps(dict(file=p.name,fileSHA=q['sha'],targetXID=target,controlSHA=sha(view),containerBytes=c.get_size(),containerID=c.get_identifier(),volumeCount=c.get_number_of_volumes(),rows=rows),separators=(',',':')))
