import hashlib,pathlib,sys,pyqcow,pyvmdk
root=pathlib.Path(sys.argv[1]);raw=(root/'ext2.raw').read_bytes();h=hashlib.sha256(raw).hexdigest()
print('raw',len(raw),h)
q=pyqcow.file();q.open(str(root/'ext2.qcow2'),'r')
assert q.get_media_size()==len(raw) and q.get_backing_filename() in (None,'')
b=q.read_buffer(len(raw));q.close();print('qcow',pyqcow.get_version(),len(b),hashlib.sha256(b).hexdigest(),b==raw);assert b==raw
v=pyvmdk.handle();v.open(str(root/'ext2.vmdk'),'r')
assert v.get_media_size()==len(raw) and v.get_number_of_extents()==1 and v.get_parent_filename() in (None,'')
with (root/'ext2.vmdk').open('rb') as f:
 v.open_extent_data_files_as_file_objects([f]);b=v.read_buffer(len(raw));v.close()
print('vmdk',pyvmdk.get_version(),len(b),hashlib.sha256(b).hexdigest(),b==raw);assert b==raw
