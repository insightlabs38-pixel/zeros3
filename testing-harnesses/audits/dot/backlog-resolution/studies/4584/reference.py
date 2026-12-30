"""External file, resource fork, literal link and xattr digests from original HFS+."""
import pathlib,sys,json,hashlib,stat,pyfshfs
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();p=root/'hfsplus.raw';q=json.load(open('studies/4583/out/acquire.txt'))[0];assert sha(p.read_bytes())==q['sha'];v=pyfshfs.volume();v.open(str(p))
rows=[]
def digest_read(f):
 n=f.get_size();h=hashlib.sha256()
 for off in range(0,n,65536):z=f.read_buffer_at_offset(min(65536,n-off),off);assert len(z)==min(65536,n-off);h.update(z)
 return dict(size=n,sha=h.hexdigest())
def walk(e,path):
 mode=e.get_file_mode();row=dict(path=path,inode=e.identifier,parent=e.parent_identifier,mode=mode,size=e.size,extents=([e.get_extent(i) for i in range(e.number_of_extents)] if stat.S_ISREG(mode) else []),xattrs=[])
 if stat.S_ISREG(mode):row.update(digest_read(e))
 if stat.S_ISLNK(mode):
  t=e.get_symbolic_link_target();raw=t.encode('utf-8') if isinstance(t,str) else t;row.update(targetBytes=len(raw),targetSHA=sha(raw))
 if e.has_resource_fork():row['resource']=digest_read(e.get_resource_fork())
 for i in range(e.number_of_extended_attributes):
  a=e.get_extended_attribute(i);row['xattrs'].append(dict(name=a.name,**digest_read(a)))
 rows.append(row)
 if stat.S_ISDIR(mode):
  for i in range(e.number_of_sub_file_entries):
   c=e.get_sub_file_entry(i);walk(c,path.rstrip('/')+'/'+c.name)
walk(v.get_root_directory(),'/');v.close();print(json.dumps(dict(fileSHA=q['sha'],rows=rows),separators=(',',':')))
