import pathlib,sys,json,hashlib,pyfsfat,pytsk3
p=pathlib.Path(sys.argv[1]);expected=json.load(open(sys.argv[2]));name='Long café 漢字 ★.bin'
v=pyfsfat.volume();v.open(str(p));f=next(x for x in v.root_directory.sub_file_entries if x.name==name)
a=f.read_buffer_at_offset(expected['logical'],0)
ts=pytsk3.FS_Info(pytsk3.Img_Info(str(p)));f=ts.open('/'+name);b=f.read_random(0,expected['logical'])
sha=lambda x:hashlib.sha256(x).hexdigest()
assert len(a)==expected['valid'] and a==b[:len(a)] and len(b)==expected['logical'] and sha(b)==expected['physical_sha']
logical=a+bytes(expected['logical']-len(a));assert sha(logical)==expected['expected_sha']
print(json.dumps(dict(libfsfat='valid prefix only',libfsfat_bytes=len(a),sleuthkit='raw allocated extent including undefined tail',sleuthkit_bytes=len(b),physical_nonzero_tail=sum(x!=0 for x in b[len(a):]),spec_logical_zero_tail=len(b)-len(a),logical_sha=sha(logical),physical_sha=sha(b)),indent=2))
