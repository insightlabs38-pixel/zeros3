from pathlib import Path
import hashlib,json,struct,tarfile,time,collections,zstandard
d=Path(__file__).parent
root=Path('/tmp/zs-resume/oci-fixtures')
manifest_path=root/'e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6.json'
z_path=root/'0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst'
tar_path=z_path.with_suffix('.tar')
sha=lambda b:'sha256:'+hashlib.sha256(b).hexdigest()
m=manifest_path.read_bytes();assert sha(m)=='sha256:'+manifest_path.stem
desc=json.loads(m)['layers'][0];ann=desc['annotations'];assert desc['size']==z_path.stat().st_size
# Whole-object offline baseline, not part of selective pass.
assert sha(z_path.read_bytes())==desc['digest']
with tarfile.open(tar_path) as t:
 ref={x.name.rstrip('/'):t.extractfile(x).read() for x in t if x.isfile()}
class R:
 def __init__(self):self.f=z_path.open('rb');self.n=0;self.calls=0
 def at(self,off,n):
  assert off>=0 and n>=0 and off+n<=desc['size']
  self.f.seek(off);b=self.f.read(n);assert len(b)==n
  self.n+=len(b);self.calls+=1;return b
 def close(self):self.f.close()
r=R();footer=r.at(desc['size']-48,48)
assert struct.unpack('<II',footer[:8])==(0x184d2a50,40)
off,n,raw,typ,magic=struct.unpack('<4Q8s',footer[8:])
assert magic==b'GnUlInUx' and typ==1 and off+n==desc['size']-48 and str(off)==ann['io.containers.zstd-chunked.manifest-position']
assert struct.unpack('<II',r.at(off-8,8))==(0x184d2a50,n)
toc=zstandard.ZstdDecompressor().decompress(r.at(off,n),max_output_size=raw)
assert len(toc)==raw and sha(toc)==ann['io.containers.zstd-chunked.manifest-checksum']==ann['containerd.io/snapshot/stargz/toc.digest']
meta_bytes=r.n;toc_obj=json.loads(toc);assert toc_obj['version']==1
entries=[x for x in toc_obj['entries'] if x['type']=='reg'];offsets=sorted(x['offset'] for x in entries if x.get('size',0))
assert len(offsets)==len(set(offsets))==70
by_name={x['name']:x for x in entries};assert set(by_name)==set(ref)
def get(entry):
 start=r.n;calls=r.calls;size=entry.get('size',0);out=bytearray();frames=0
 if size:
  pos=entry['offset'];limit=next((x for x in offsets if x>pos),off-8)
  while len(out)<size:
   dec=zstandard.ZstdDecompressor().decompressobj()
   while not dec.eof:
    k=min(16384,limit-pos);assert k>0
    buf=r.at(pos,k);out.extend(dec.decompress(buf));pos+=k
    if dec.eof:pos-=len(dec.unused_data)
   frames+=1
  assert len(out)>=size
 data=bytes(out[:size])
 assert sha(data)==entry['digest']
 if size:assert sha(data)==entry['chunkDigest']
 assert data==ref[entry['name']]
 return {'name':entry['name'],'useful':len(data),'read':r.n-start,'calls':r.calls-calls,'frames':frames,'decoded':len(out)}
rows=[get(x) for x in entries]
largest=sorted(rows,key=lambda x:-x['useful'])[:5];small=sorted([x for x in rows if x['useful']>0],key=lambda x:x['useful'])[:10]
result={'manifest_sha':sha(m),'layer_sha':desc['digest'],'toc_sha':sha(toc),'toc_compressed_sha':sha(z_path.read_bytes()[off:off+n]),'footer':{'offset':off,'compressed':n,'raw':raw,'type':typ},'metadata_read':meta_bytes,'regular':len(rows),'all_read':sum(x['read']for x in rows),'useful':sum(x['useful']for x in rows),'largest5':largest,'smallest10':small,'rows':rows}
(d/'result.json').write_text(json.dumps(result,indent=1)+'\n')
print('actual legacy toc',len(toc_obj['entries']),len(rows),'metadata bytes',meta_bytes,'all selected read',result['all_read'],'useful',result['useful'],'full wire',desc['size'])
print('largest5',[(x['name'],x['useful'],x['read'],x['frames']) for x in largest]);print('smallest10',[(x['useful'],x['read'])for x in small]);r.close()
