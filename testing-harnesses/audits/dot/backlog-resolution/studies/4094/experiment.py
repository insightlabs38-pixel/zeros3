import pathlib,sys,gzip,json,hashlib,importlib.util,collections
import numpy as np,zstandard as zstd
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def main(root,src):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);p=pathlib.Path(src)/'dm6.fa.gz';assert x.sha(p.read_bytes())=='2fcace3b24c50300d8ced6ad8fb465ac51cb4820cc20ad6ff801aabd7046aa82'
 d={};name=None;buf=bytearray();n=0
 with gzip.open(p,'rb')as f:
  for line in f:
   if line.startswith(b'>'):
    if name is not None:d[name]=bytes(buf)
    if len(d)==3:break
    name=f'part-{len(d)}';buf=bytearray(line);n=0
   elif n<4<<20:
    b,e=x.eol(line);buf.extend(line);n+=len(b)
 assert len(d)==3
 raw=root/'raw';norm=root/'norm';core=root/'core';side=root/'side';[p.mkdir()for p in (raw,norm,core,side)]
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'sha':x.sha(b),'bytes':len(b)}
 z=zstd.ZstdCompressor(level=3);results=[];raws=[];norms=[];sources=[]
 for name,body in d.items():
  r=x.parse(body);assert len(r)==1;h,v,layout=r[0];upper=v.upper();a=np.frombuffer(v,dtype=np.uint8);u=np.frombuffer(upper,dtype=np.uint8);case=a!=u;assert np.array_equal(a,np.where(case,u|32,u))
  bits=np.packbits(case,bitorder='big').tobytes();q=x.stored(upper);assert x.restore(q)==upper
  k=x.sha(upper);cp=core/(k+'.fas');cp.write_bytes(q);norms.append(rec(cp));old=x.stored(v);assert x.restore(old)==v
  for kind,actual,mask in [('softmasked',v,bits),('uppercase-control',upper,b'')]:
   caseid=''
   if mask:caseid=x.sha(mask);s=side/(caseid+'.case');s.write_bytes(mask);norms.append(rec(s))
   got=np.where(np.unpackbits(np.frombuffer(mask,dtype=np.uint8),bitorder='big')[:len(u)].astype(bool),u|32,u).astype(np.uint8).tobytes()if mask else upper
   assert got==actual
   out=bytearray(h);i=0
   for ln,end,count in layout:
    for _ in range(count):out.extend(got[i:i+ln]);i+=ln;out.extend(bytes.fromhex(end))
   assert i==len(got)
   if kind=='softmasked':assert bytes(out)==body
   f=raw/(name+'-'+kind+'.fa');f.write_bytes(out);rr=rec(f);raws.append(rr);m=norm/(name+'-'+kind+'.json');m.write_text(json.dumps({'header':h.hex(),'core':k,'case':caseid,'layout':layout},sort_keys=True,separators=(',',':')));mm=rec(m);norms.append(mm);sources.append({'raw':rr,'map':mm})
  results.append({'part':name,'bytes':len(v),'lowercaseBytes':int(case.sum()),'exceptionUpperBytes':sum(c not in b'ACGT'for c in upper),'oldPackedMode':old[4],'oldPackedBytes':len(old),'canonicalPackedBytes':len(q),'caseBytes':len(bits),'zstdRaw':len(z.compress(v)),'zstdOldPacked':len(z.compress(old)),'zstdCore':len(z.compress(q)),'zstdCase':len(z.compress(bits)),'actualSourceSHA':x.sha(body)})
 print(json.dumps({'sourceGzipSHA':x.sha(p.read_bytes()),'sourceScope':'first complete line-aligned prefix (approximately4MiB) of first three published records; uppercase companion explicitly controlled layout-preserving byte transform','rawFiles':raws,'normalizedFiles':norms,'sources':sources,'results':results,'rawBytes':sum(f['bytes']for f in raws),'normalizedBytes':sum(f['bytes']for f in norms)},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
