"""Independent external XFS original namespace, payload and timestamp values."""
import pathlib,sys,json,hashlib,stat,pyfsxfs
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
def digest_read(f):
 n=f.get_size();h=hashlib.sha256()
 for off in range(0,n,65536):z=f.read_buffer_at_offset(min(65536,n-off),off);assert len(z)==min(65536,n-off);h.update(z)
 return dict(size=n,sha=h.hexdigest())
for q in json.load(open('studies/4600/out/acquire.txt'))[:2]:
 p=root/q['file'];assert sha(p.read_bytes())==q['sha'];v=pyfsxfs.volume();v.open(str(p));entries=[]
 def walk(e,path,parent):
  mode=e.get_file_mode();row=dict(path=path,inode=e.inode_number,parent=parent,mode=mode,size=e.size,uid=e.owner_identifier,gid=e.group_identifier,links=e.number_of_links,extents=[],xattrs=[])
  row['times']={name:(getattr(e,'get_'+name+'_as_integer')()) for name in ('access_time','modification_time','inode_change_time','creation_time')}
  if stat.S_ISREG(mode):row.update(digest_read(e));row['extents']=[e.get_extent(i) for i in range(e.number_of_extents)]
  if stat.S_ISLNK(mode):
   t=e.get_symbolic_link_target();z=t.encode() if isinstance(t,str) else t;row.update(targetBytes=len(z),targetSHA=sha(z))
  for i in range(e.number_of_extended_attributes):
   a=e.get_extended_attribute(i);row['xattrs'].append(dict(name=a.name,**digest_read(a)))
  entries.append(row)
  if stat.S_ISDIR(mode):
   for i in range(e.number_of_sub_file_entries):
    c=e.get_sub_file_entry(i);walk(c,path.rstrip('/')+'/'+c.name,e.inode_number)
 r=v.get_root_directory();walk(r,'/',r.inode_number);v.close();rows.append(dict(file=q['file'],fileSHA=q['sha'],rows=entries))
print(json.dumps(dict(rows=rows),separators=(',',':')))
