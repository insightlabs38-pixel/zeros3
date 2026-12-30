import pathlib,sys,json,zlib,hashlib,pydicom
sha=lambda b:hashlib.sha256(b).hexdigest()
root=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';derived=pathlib.Path(sys.argv[2])
r=next(f for f in json.load(open('studies/4297/out/result.json')) if f['file']=='image_dfl.dcm');b=(root/r['file']).read_bytes();w=b[r['dataOffset']:];d=zlib.decompressobj(-15);raw=d.decompress(w)+d.flush();assert d.eof
v=pydicom.dcmread(root/r['file']);pix=v.get_item(pydicom.tag.Tag(0x7fe00010));assert raw[pix.value_tell:pix.value_tell+pix.length]==pix.value
rows=[dict(file=r['file'],sourceSHA=r['sourceSHA'],offset=r['dataOffset'],wireBytes=len(w),wireSHA=sha(w),rawBytes=len(raw),rawSHA=sha(raw),consumed=len(w)-len(d.unused_data),tailBytes=len(d.unused_data),tailIsZero=all(x==0 for x in d.unused_data),pixelRawSHA=sha(pix.value),status='noncanonical original trailing bytes; not strict lossless syntax')]
for f in json.load(open('studies/4303/out/result.json')):
 b=(derived/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];w=b[f['offset']:];z=zlib.decompressobj(-15);raw=z.decompress(w)+z.flush();assert z.eof and sha(raw)==f['rawSHA'] and sha(w)==f['wireSHA']
 rows.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],offset=f['offset'],wireBytes=len(w),wireSHA=sha(w),rawBytes=len(raw),rawSHA=sha(raw),consumed=len(w)-len(z.unused_data),tailBytes=len(z.unused_data),tailIsZero=all(x==0 for x in z.unused_data),status='strict exact'))
print(json.dumps(rows,separators=(',',':')))
