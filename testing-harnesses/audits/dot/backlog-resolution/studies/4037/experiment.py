import pathlib,hashlib,struct,json,zlib,sys,collections,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('projection4033',base/'4033/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)

def build(rows,boundary):
 leaves=collections.defaultdict(list)
 for key,value in rows:
  idx=int.from_bytes(m.sha(b'zeros3/projection/key/v1\x00'+boundary+key)[:2],'big');leaves[idx].append((key,value))
 bottom={i:m.sha(b'zeros3/projection/leaf/v1\x00'+b''.join(m.vi(len(k))+k+v for k,v in sorted(a)))for i,a in leaves.items()}
 levels=[{}for _ in range(5)];levels[4]=bottom
 for level in reversed(range(4)):
  values=levels[level+1];levels[level]={p:m.branch(level,[values.get(p*16+j,m.ZERO)for j in range(16)])for p in {i//16 for i in values}}
 return levels

def packets(src,dst):
 ids=[0];out=[]
 for level in range(4):
  rows=[];nextids=[]
  for i in ids:
   a=[src[level+1].get(i*16+j,m.ZERO)for j in range(16)];b=[dst[level+1].get(i*16+j,m.ZERO)for j in range(16)];rows.append(a);nextids.extend(i*16+j for j in range(16)if a[j]!=b[j])
  raw=b''.join(b''.join(row)for row in rows);enc=bytearray();mixed=bytearray()
  for row in rows:
   mask=sum(1<<i for i,x in enumerate(row)if x!=m.ZERO);payload=struct.pack('<H',mask)+b''.join(x for x in row if x!=m.ZERO);enc.extend(payload);mixed.extend(b'\0'+b''.join(row)if len(payload)>=512 else b'\1'+payload)
  def decode(blob,tagged):
   p=0;decoded=[]
   for _ in rows:
    mode=blob[p]if tagged else 1;p+=int(tagged)
    if mode==0:decoded.append(blob[p:p+512]);p+=512;continue
    assert mode==1;mask=struct.unpack_from('<H',blob,p)[0];p+=2;parts=[]
    for j in range(16):
     if mask>>j&1:parts.append(blob[p:p+32]);p+=32
     else:parts.append(m.ZERO)
    decoded.append(b''.join(parts))
   assert p==len(blob);return b''.join(decoded)
  assert decode(enc,False)==raw and decode(mixed,True)==raw;assert zlib.decompress(zlib.compress(raw,6))==raw
  out.append({'level':level,'queries':len(rows),'fullBytes':len(raw),'bitmapBytes':len(enc),'taggedBytes':len(mixed),'zlibBytes':len(zlib.compress(raw,6)),'bitmapZlibBytes':len(zlib.compress(enc,6)),'differentChildren':len(nextids),'zeroSlots':sum(v==m.ZERO for row in rows for v in row)})
  ids=nextids
  if not ids:break
 return out

def main(root):
 root=pathlib.Path(root);rows=[]
 for p in sorted(root.rglob('*')):
  if p.is_file()and p.suffix in('.go','.s'):rows.append((p.relative_to(root).as_posix().encode(),m.sha(p.read_bytes())))
 boundary=m.sha(b'dots-local-projection-occupancy-v1');result=[]
 for label,cohort in [('all',rows),('runtime',[r for r in rows if r[0].startswith(b'runtime/')]),('archive',[r for r in rows if r[0].startswith(b'archive/')])]:
  a=build(cohort,boundary)
  for n in sorted({1,min(16,len(cohort)),min(128,len(cohort)),min(1024,len(cohort))}):
   # Controlled deterministic update/replacement of actual source keys; source SHA input is real, mutation is synthetic.
   keys={k for k,v in cohort[::max(1,len(cohort)//n)][:n]};b=build([(k,m.sha(v+b'\x01')if k in keys else v)for k,v in cohort],boundary);assert a[0][0]!=b[0][0];p=packets(a,b)
   result.append({'scope':label,'rows':len(cohort),'changed':len(keys),'sourceRoot':a[0][0].hex(),'targetRoot':b[0][0].hex(),'levels':p,'total':{k:sum(q[k]for q in p)for k in ('queries','fullBytes','bitmapBytes','taggedBytes','zlibBytes','bitmapZlibBytes')}})
 print(json.dumps({'cases':result,'note':'full 32-byte digests only, no wire change or signed transport benchmark'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
