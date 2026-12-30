import pathlib,sys,json,hashlib,contextlib,io,collections,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('compact4058',base/'4058/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);j=m.j

def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);rawroot=root/'raw';rawroot.mkdir(exist_ok=True);norm=root/'norm';norm.mkdir(exist_ok=True);colsdir=norm/'cols';colsdir.mkdir(exist_ok=True);mapsdir=norm/'maps';mapsdir.mkdir(exist_ok=True)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):m.x.main(rawroot,pathlib.Path(jar),True,True)
 witness=json.loads(buf.getvalue());assert witness==json.load(open(base/'4051/out/witness-full.json'));columns={};sources=[];normFiles=[]
 def receipt(path):return {'path':str(path.relative_to(root)),'bytes':path.stat().st_size,'sha':hashlib.sha256(path.read_bytes()).hexdigest()}
 for expected in sorted(witness['files'],key=lambda f:f['file']):
  path=rawroot/expected['file'];b=path.read_bytes();assert m.j.m.sha(b)==expected['sha'];info=j.inspect(path);ranges=[];current=collections.defaultdict(bytearray)
  for st in info['stripes']:
   for k,col,off,n,*_ in st['streams']:
    if k!=1 or col==0 or n==0:continue
    plain,blocks=m.parse_blocks(b[off:off+n],info['compressionBlock']);start=len(current[col]);current[col].extend(plain);desc=m.encode_stream(col,start,blocks);ranges.append((off,n,desc))
  for c,v in current.items():
   if c in columns:assert columns[c]==v
   else:columns[c]=bytes(v)
  out=bytearray(b'ORCNR1\0');out.extend(m.varint(len(ranges)));reconstructed=bytearray();pos=0
  for off,n,desc in sorted(ranges):
   assert off>=pos;gap=b[pos:off];out.extend(m.varint(len(gap))+gap+m.varint(len(desc))+desc);reconstructed.extend(gap);stream=m.decode_stream(desc,columns);assert stream==b[off:off+n];reconstructed.extend(stream);pos=off+n
  gap=b[pos:];out.extend(m.varint(len(gap))+gap);reconstructed.extend(gap);assert bytes(reconstructed)==b
  mp=mapsdir/(path.name+'.nr');mp.write_bytes(out);sources.append({'original':receipt(path),'map':receipt(mp)});normFiles.append(receipt(mp))
 for c,v in sorted(columns.items()):
  p=colsdir/f'{c}.bin';p.write_bytes(v);normFiles.append(receipt(p))
 print(json.dumps({'sources':sources,'normalizedFiles':normFiles,'rawBytes':sum(q['original']['bytes']for q in sources),'normalizedBytes':sum(q['bytes']for q in normFiles)},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
