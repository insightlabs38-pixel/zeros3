"""External original DMG and sparseimage virtual byte reference."""
import pathlib,sys,json,hashlib,pymodi
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda z:hashlib.sha256(z).hexdigest();pins={x['file']:x for x in json.load(open('studies/4583/out/acquire.txt'))};rows=[]
for name in ('hfsplus_zlib.dmg','hfsplus.sparseimage'):
 p=root/name;assert sha(p.read_bytes())==pins[name]['sha'];v=pymodi.handle();v.open(str(p));n=v.get_media_size();b=bytearray()
 for at in range(0,n,65536):
  z=v.read_buffer_at_offset(min(65536,n-at),at);assert len(z)==min(65536,n-at);b.extend(z)
 checks=[]
 for j in range(48):
  at=(j*13817+j*j*103)%n;k=min(17+j*113,n-at);z=v.read_buffer_at_offset(k,at);assert z==b[at:at+k];checks.append(dict(offset=at,bytes=k,sha=sha(z)))
 v.close();(out/(name+'.raw')).write_bytes(b);rows.append(dict(file=name,sourceSHA=pins[name]['sha'],virtualBytes=n,virtualSHA=sha(b),selected=checks))
print(json.dumps(dict(rows=rows),separators=(',',':')))
