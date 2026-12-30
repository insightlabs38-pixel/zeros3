import pathlib,sys,json,hashlib,collections,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('union4066',base/'4066/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);lz=x.lz;sn=x.sn;j=x.j

def main(root,jar):
 root=pathlib.Path(root);a=root/'raw-lz';b=root/'raw-sn';norm=root/'norm';a.mkdir(parents=True,exist_ok=True);b.mkdir(exist_ok=True);norm.mkdir(exist_ok=True);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):lz.x.main(a,pathlib.Path(jar),True,True)
 u=json.loads(buf.getvalue());assert u==json.load(open(base/'4051/out/witness-full.json'))
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):sn.main(b)
 v=json.loads(buf.getvalue());assert v==json.load(open(base/'4065/out/result.json'))
 inputs=[(a/f['file'],f['sha'],4)for f in u['files']]+[(b/f['file'],f['sha'],f['codec'])for f in v['files']];columns={};rawFiles=[];normFiles=[];sources=[]
 def rec(p):return {'path':str(p.relative_to(root)),'bytes':p.stat().st_size,'sha':hashlib.sha256(p.read_bytes()).hexdigest()}
 for path,sha,codec in inputs:
  raw=path.read_bytes();assert j.m.sha(raw)==sha;info=j.inspect(path);assert info['compression']==codec;ranges=[];current=collections.defaultdict(bytearray)
  for st in info['stripes']:
   for k,col,off,n,*_ in st['streams']:
    if k!=1 or col==0 or n==0:continue
    plain,blocks=(lz.parse_blocks(raw[off:off+n],info['compressionBlock'])if codec==4 else sn.blocks(raw[off:off+n],codec,info['compressionBlock']));start=len(current[col]);current[col].extend(plain);desc=(lz.encode_stream if codec==4 else sn.encode)(col,start,blocks);ranges.append((off,n,desc))
  for c,v in current.items():
   if c in columns:assert columns[c]==v
   else:columns[c]=bytes(v)
  out=bytearray(b'ORCNR2\0'+bytes([codec])+lz.varint(len(ranges)));restored=bytearray();p=0
  for off,n,desc in sorted(ranges):
   assert off>=p;gap=raw[p:off];out.extend(lz.varint(len(gap))+gap+lz.varint(len(desc))+desc);restored.extend(gap);q=(lz.decode_stream if codec==4 else sn.stream)(desc,columns);assert q==raw[off:off+n];restored.extend(q);p=off+n
  gap=raw[p:];out.extend(lz.varint(len(gap))+gap);restored.extend(gap);assert bytes(restored)==raw
  mp=norm/(path.parent.name+'-'+path.name+'.nr');mp.write_bytes(out);rr=rec(path);mr=rec(mp);rawFiles.append(rr);normFiles.append(mr);sources.append({'raw':rr,'map':mr,'group':0})
 shared=[]
 for c,v in sorted(columns.items()):p=norm/f'col-{c}.bin';p.write_bytes(v);r=rec(p);normFiles.append(r);shared.append(r)
 print(json.dumps({'rawFiles':rawFiles,'normalizedFiles':normFiles,'sources':sources,'shared':[shared]},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
