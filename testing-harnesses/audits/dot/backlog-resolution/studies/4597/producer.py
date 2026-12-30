"""Source-derived UDIF checksum-control variant, distinct from original image."""
import pathlib,sys,struct,zlib,hashlib,plistlib,json,pymodi
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();q=json.load(open('studies/4589/out/result.json'))['rows'][0];b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];f=bytearray(b[-512:]);off,n=struct.unpack_from('>QQ',f,216);p=plistlib.loads(b[off:off+n]);checks=[];changed=[]
for i,(x,r) in enumerate(zip(p['resource-fork']['blkx'],q['parts'])):
 z=bytearray(x['Data']);assert sha(z)==r['tableSHA'];before=struct.unpack_from('>I',z,72)[0]
 if r['crcStatus']=='mismatch':struct.pack_into('>I',z,72,r['crcVirtual']);changed.append(dict(part=i,before=before,after=r['crcVirtual']))
 x['Data']=bytes(z);checks.append(z[72:76])
 assert changed or i<4
xml=plistlib.dumps(p,fmt=plistlib.FMT_XML,sort_keys=False);struct.pack_into('>Q',f,224,len(xml));struct.pack_into('>I',f,360,zlib.crc32(b''.join(checks)));d=b[:off]+xml+f;path=out/'crc-control.dmg';path.write_bytes(d)
h=pymodi.handle();h.open(str(path));n=h.get_media_size();raw=h.read_buffer_at_offset(n,0);assert sha(raw)==q['virtualSHA'] and n==q['virtualBytes']
sel=[]
for part in q['parts']:
 for run in part['runs']:
  if run['stored']!=0:continue
  for off in (max(0,run['logical']-19),run['logical'],run['logical']+run['bytes']//2,max(0,run['logical']+run['bytes']-19)):
   length=min(257,n-off);z=h.read_buffer_at_offset(length,off);assert z==raw[off:off+length];sel.append(dict(offset=off,bytes=length,sha=sha(z)))
h.close()

print(json.dumps(dict(file=path.name,sourceSHA=sha(d),sourceBytes=len(d),virtualSHA=sha(raw),virtualBytes=n,changed=changed,masterCRC=struct.unpack_from('>I',f,360)[0],footerSHA=sha(f),xmlSHA=sha(xml),selected=sel),separators=(',',':')))
