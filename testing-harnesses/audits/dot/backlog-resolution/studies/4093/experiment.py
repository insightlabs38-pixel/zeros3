import pathlib,sys,tarfile,hashlib,json,importlib.util,collections
import numpy as np,zstandard as zstd
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def load(p):
 d={}
 with tarfile.open(p,'r:gz')as t:
  for m in t:
   if m.isfile():
    b=t.extractfile(m).read();r=x.parse(b);assert len(r)==1;h,v,l=r[0];d[pathlib.Path(m.name).name.split('.fa')[0]]=(b,h,v,l)
 return d
def main(root,src):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);src=pathlib.Path(src);un=load(src/'chromFa.tar.gz');mask=load(src/'chromFaMasked.tar.gz');assert set(un)==set(mask) and len(un)==17
 raw=root/'raw';maps=root/'maps';cores=root/'cores';case=root/'case';[p.mkdir()for p in (raw,maps,cores,case)]
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'bytes':len(b),'sha':x.sha(b)}
 originals=[];normalized=[];sources=[];stats=[];unique={};sideSet={};z=zstd.ZstdCompressor(level=3)
 for name in sorted(un):
  upper=un[name][2].upper();masked=mask[name][2];assert masked.upper()==upper
  key=x.sha(upper);packed=x.stored(upper);assert x.restore(packed)==upper
  if key not in unique:p=cores/(key+'.fas');p.write_bytes(packed);unique[key]=rec(p)
  per=[]
  for kind,item in [('plain',un[name]),('masked',mask[name])]:
   b,h,v,layout=item;orig=raw/(name+'-'+kind+'.fa');orig.write_bytes(b);o=rec(orig);originals.append(o);a=np.frombuffer(v,dtype=np.uint8);u=np.frombuffer(upper,dtype=np.uint8);lower=a!=u
   assert np.array_equal(a,np.where(lower,u|32,u)), 'outside lower-case byte plane'
   bits=np.packbits(lower,bitorder='big').tobytes();side=bits if lower.any()else b'';sideid=x.sha(side)
   if sideid not in sideSet and side:p=case/(sideid+'.case');p.write_bytes(side);sideSet[sideid]=rec(p)
   got=(np.where(np.unpackbits(np.frombuffer(side,dtype=np.uint8),bitorder='big')[:len(u)].astype(bool),u|32,u).astype(np.uint8).tobytes()if side else upper);assert got==v
   result=bytearray(h);start=0
   for n,eol,count in layout:
    for _ in range(count):result.extend(got[start:start+n]);start+=n;result.extend(bytes.fromhex(eol))
   assert bytes(result)==b and start==len(v)
   p=maps/(name+'-'+kind+'.json');p.write_text(json.dumps({'header':h.hex(),'core':key,'case':sideid if side else '', 'layout':layout},sort_keys=True,separators=(',',':')));m=rec(p);normalized.append(m);sources.append({'raw':o,'map':m})
   old=x.stored(v);assert x.restore(old)==v
   per.append({'kind':kind,'bytes':len(v),'caseBytes':len(side),'caseCompressed':len(z.compress(side))if side else 0,'oldPackedMode':old[4],'oldPackedBytes':len(old),'oldPackedCompressed':len(z.compress(old)),'rawCompressed':len(z.compress(v))})
  stats.append({'name':name,'coreBytes':len(packed),'coreCompressed':len(z.compress(packed)),'views':per})
 normalized+=list(unique.values())+list(sideSet.values());print(json.dumps({'rawFiles':originals,'normalizedFiles':normalized,'sources':sources,'stats':stats,'uniqueCores':len(unique),'uniqueCasePlanes':len(sideSet),'rawBytes':sum(r['bytes']for r in originals),'normalizedBytes':sum(r['bytes']for r in normalized)},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
