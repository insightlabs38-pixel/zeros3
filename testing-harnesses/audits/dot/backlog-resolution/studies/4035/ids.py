import pathlib,hashlib,json,sys
root=pathlib.Path(sys.argv[1]);rows=sorted((p.relative_to(root).as_posix().encode()for p in root.rglob('*')if p.is_file()and p.suffix in ('.go','.s')));boundary=hashlib.sha256(b'dots-local-projection-occupancy-v1').digest();ids=[int.from_bytes(hashlib.sha256(b'zeros3/projection/key/v1\x00'+boundary+k).digest()[:2],'big')for k in rows]
phases=[]
for n in (len(ids),4096,1024,128,16,0,128,4096,len(ids)):
 phases.append({'rows':n,'leaves':sorted(set(ids[:n]))})
print(json.dumps(phases,separators=(',',':')))
