import pathlib,sys,json,gzip,hashlib,collections
src=pathlib.Path('studies/4198/model.py').read_text();exec(src[src.index('def u('):src.index('results=[];tokens={')])
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True);mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text());sha=lambda b:hashlib.sha256(b).hexdigest()
result=[];pos=0
with (out/'pages.bin').open('wb') as target:
 for f in mf:
  d=long if f['name'].startswith(('chicken-','insect-')) else root;p=(d/f['name']).read_bytes();assert sha(p)==f['wireSHA'];raw=gzip.decompress(p) if f['name'].endswith('.gz') else p
  lines=raw.splitlines(keepends=True);i=0;ordinal=0;keys=collections.defaultdict(list)
  while i<len(lines):
   h=lines[i].rstrip(b'\r\n');i+=1;keys[h[1:]].append(ordinal);ordinal+=1;n=0
   while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
   i+=1;m=0;ql=0
   while m<n or ql==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;ql+=1
   assert m==n
  assert ordinal==f['records'];pages=[];payload=bytearray();items=[];last=b''
  for k in sorted(keys):
   r=row(k,keys[k],last)
   if payload and len(payload)+len(r)>16384:
    pages.append(items);payload=bytearray();items=[];last=b'';r=row(k,keys[k],last)
   payload+=r;items.append((k,keys[k]));last=k
  if payload:pages.append(items)
  for j,items in enumerate(pages):
   body=b''.join(u(len(k))+k+u(len(ords))+b''.join(u(o) for o in ords) for k,ords in items)
   target.write(body);result.append(dict(file=f['name'],page=j,offset=pos,size=len(body),keys=len(items),postings=sum(len(o) for k,o in items),contentSHA=sha(body)));pos+=len(body)
 # Explicit bounds and duplicate/leading-zero/long-digit controls.
 items=[(b'', [0,9]),(b'0001 x', [1]),(b'0001 y', [3,7]),(b'999999999999999999999999', [2]),(b'a 000000000000000001', [5]),(b'a 999999999999999999', [4]),(b'\xffraw 42',[6])]
 body=b''.join(u(len(k))+k+u(len(ords))+b''.join(u(o) for o in ords) for k,ords in items)
 target.write(body);result.append(dict(file='controlled duplicate postings and digit widths',page=0,offset=pos,size=len(body),keys=len(items),postings=sum(len(o) for k,o in items),contentSHA=sha(body)))
print(json.dumps(result,separators=(',',':')))
