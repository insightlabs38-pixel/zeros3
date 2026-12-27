import hashlib,json,pathlib,struct,blosc2
d=pathlib.Path(__file__).parent;p=d.parent/'2106'
prior=json.loads((p/'results.json').read_text()); rows=[]
def sha(x):return hashlib.sha256(x).hexdigest()
def split(a):
 b=(p/a['file']).read_bytes(); assert sha(b)==a['frame_sha256']
 h=struct.unpack_from('>i',b,11)[0]; n=struct.unpack_from('>q',b,39)[0]; i=h+n
 assert b[2:10]==b'b2frame\0' and b[10]==0xd2 and b[15]==0xcf and b[38]==0xd3 and 24<=h<i<len(b)
 tr=struct.unpack_from('>I',b,len(b)-22)[0];c=struct.unpack_from('<I',b,i+12)[0];assert i+c==len(b)-tr
 offraw=blosc2.decompress2(b[i:i+c]); assert len(offraw)==8*len(a['chunks'])
 offsets=struct.unpack('<'+'Q'*len(a['chunks']),offraw)
 parts=[(0,h,'header'),(i,len(b)-i,'index+trailer')]
 for j,off in enumerate(offsets):
  assert off<n and off<2**63
  loc=h+off
  sz=struct.unpack_from('<I',b,loc+12)[0]
  assert 16<=sz<=i-loc and sz==a['chunks'][j]['bytes']
  assert sha(b[loc:loc+sz])==a['chunks'][j]['sha256'] and loc==a['chunks'][j]['located_at']
  parts.append((loc,sz,f'physical-chunk-{j}'))
 parts.sort()
 pos=0
 for off,n,name in parts:
  assert off==pos;pos+=n
 assert pos==len(b)
 return b,parts
for r in prior['results']:
 a,pa=split(r['before']);b,pb=split(r['after']);table={sha(a[o:o+n]):a[o:o+n] for o,n,_ in pa};found=set();missing=0;out=[]
 for o,n,name in pb:
  q=b[o:o+n];h=sha(q)
  if h in table:found.add(h);out.append(table[h])
  else: missing+=n;out.append(q)
 assert b''.join(out)==b
 rows.append({'name':r['layout'],'old_file':str(p/r['before']['file']),'new_file':str(p/r['after']['file']),'old_parts':pa,'new_parts':pb,'new_missing_bytes':missing,'unique_reused_parts':len(found),'new_sha':sha(b)})
 print(r['layout'],'physical pieces',len(pa),len(pb),'known',len(found),'missing',missing,'whole reconstruction exact')
(d/'geometry.json').write_text(json.dumps(rows,indent=2)+'\n')
