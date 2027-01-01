import json,hashlib,pathlib,struct,sys,zlib,math
root=pathlib.Path(sys.argv[1]);manifest=json.loads((root/'manifest.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
width={'u8':1,'f16':2,'bf16':2,'f32':4};tag={x:i for i,x in enumerate(width)}
def eligibility(row):
 n=len(row)//4;stats={x:0 for x in width}
 for i,(bits,) in enumerate(struct.iter_unpack('<I',row)):
  raw=row[i*4:i*4+4];v=struct.unpack('<f',raw)[0];assert math.isfinite(v)
  if 0<=v<=255 and int(v)==v and struct.pack('<f',float(int(v)))==raw:stats['u8']+=1
  try:
   h=struct.pack('<e',v)
   if struct.pack('<f',struct.unpack('<e',h)[0])==raw:stats['f16']+=1
  except OverflowError:pass
  if bits&65535==0:stats['bf16']+=1
  stats['f32']+=1
 return stats,{k for k in stats if stats[k]==n}
def encode(row,m):
 if m=='f32':return row
 if m=='bf16':return b''.join(struct.pack('<H',x>>16) for x, in struct.iter_unpack('<I',row))
 if m=='f16':return b''.join(struct.pack('<e',x) for x, in struct.iter_unpack('<f',row))
 return bytes(int(x) for x, in struct.iter_unpack('<f',row))
def decode(data,m):
 if m=='f32':return data
 if m=='bf16':return b''.join(struct.pack('<I',x<<16) for x, in struct.iter_unpack('<H',data))
 if m=='f16':return b''.join(struct.pack('<f',x) for x, in struct.iter_unpack('<e',data))
 return b''.join(struct.pack('<f',float(x)) for x in data)
def choose(ks):return min(ks,key=lambda x:(width[x],tag[x]))
def report(label,rows,kind,dim):
 assert all(len(r)==dim*4 for r in rows);a=[eligibility(r) for r in rows]
 raw=b''.join(rows);count=len(rows);eligible={m:sum(v[0][m] for v in a) for m in width};rowm={m:sum(m in v[1] for v in a) for m in width}
 output=dict(kind=kind,label=label,rows=count,dim=dim,elements=count*dim,element_exact=eligible,row_exact=rowm,raw_bytes=len(raw),raw_sha=sha(raw),duplicate_vectors=count-len({sha(r) for r in rows}),panels=[])
 row_repr=[];row_codes={m:0 for m in width}
 for r,v in zip(rows,a):
  mode=choose(v[1]);d=encode(r,mode);assert decode(d,mode)==r;row_repr.append(bytes([tag[mode]])+d);row_codes[mode]+=1
 rp=b''.join(row_repr);output.update(row_tag_bytes=len(rp),row_codes=row_codes,raw_zlib=len(zlib.compress(raw)),row_zlib=len(zlib.compress(rp)))
 for g in [8,16,32,count]:
  b=[];codes={m:0 for m in width}
  for i in range(0,count,g):
   rr=rows[i:i+g];m=choose(set.intersection(*(v[1] for v in a[i:i+g])));d=encode(b''.join(rr),m)
   assert decode(d,m)==b''.join(rr);codes[m]+=1;b.append(bytes([tag[m]])+d)
  p=b''.join(b);output['panels'].append(dict(group=g,bytes=len(p),zlib=len(zlib.compress(p)),codes=codes))
 print(json.dumps(output,sort_keys=True))
samples={}
for p in manifest:
 if p['kind']=='acquisition_failure':continue
 b=(root/p['path']).read_bytes();assert sha(b)==p['data_sha']
 d=p['dim'];rows=[b[i:i+d*4] for i in range(0,len(b),d*4)];assert len(rows)==p['rows']
 report(p['path'],rows,p['kind'],d)
 if p['kind']=='embedding':samples.setdefault(p['label'],[]).extend(rows)
 elif p['label']=='smol':samples.setdefault('smol-crop',[]).extend(r[:512*4] for r in rows)
for k,v in samples.items():
 if k=='smol-crop':continue
 report(k+'-all',v,'embedding_windows_aggregate',len(v[0])//4)
if 'smol-crop' in samples and 'wolt' in samples:
 a=samples['smol-crop'];b=samples['wolt'];# explicit synthetic mixture of actual cropped parameter rows and projected vector rows
 mixed=[v for i in range(16) for v in [a[i%len(a)],b[i]]]
 report('synthetic-alternating-real-source',mixed,'synthetic_mixed_control',512)
# Signed zero, low precision subnormal, full precision and huge finite controls.
r=struct.pack('<IIII',0x80000000,0x00000001,0x3f800001,0x7f7fffff)
_,ks=eligibility(r);assert ks=={'f32'}
_,ks=eligibility(struct.pack('<I',0x80000000));assert 'u8' not in ks and {'f16','bf16'}<=ks
print(json.dumps({'kind':'signed_zero_and_finite_controls','exact':True},sort_keys=True))
