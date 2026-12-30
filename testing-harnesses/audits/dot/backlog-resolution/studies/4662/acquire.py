import pathlib,urllib.request,hashlib,bz2,sys,json
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);fixture=pathlib.Path(__file__).with_name('fixtures');rows=[]
for name,gitsha in [('dedup.zsend.bz2','585e14852662476fab6d4f1ccaab5d5c1b18f37c'),('dedup_encrypted_zvol.zsend.bz2','04a6cb53f040f2d605b644e76e24c9d66ee6b926')]:
 url='https://raw.githubusercontent.com/openzfs/zfs/zfs-2.4.0/tests/zfs-tests/tests/functional/rsend/'+name;p=fixture/name
 parts=sorted(fixture.glob(name+'.part-*'))
 if parts:z=b''.join(x.read_bytes() for x in parts)
 elif p.exists():z=p.read_bytes()
 else:z=urllib.request.urlopen(url,timeout=30).read();p.write_bytes(z)
 assert hashlib.sha1(b'blob '+str(len(z)).encode()+b'\0'+z).hexdigest()==gitsha;raw=bz2.decompress(z);(root/(name[:-4])).write_bytes(raw);rows.append(dict(url=url,treeSHA='743334913e5a5f60baf287bcc6d8a23515b02ac5',blobSHA=gitsha,compressedBytes=len(z),compressedSHA=hashlib.sha256(z).hexdigest(),sourceBytes=len(raw),sourceSHA=hashlib.sha256(raw).hexdigest(),file=name[:-4]))
print(json.dumps(rows,separators=(',',':')))
