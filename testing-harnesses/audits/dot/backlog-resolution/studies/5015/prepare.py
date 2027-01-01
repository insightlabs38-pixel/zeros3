import pathlib,sys,hashlib,json,struct,gzip
root=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True)
allrows=[]
for p in sorted(root.rglob('*')):
 if p.is_file() and not p.is_symlink():
  k=p.relative_to(root).as_posix().encode()+b'\0';b=p.read_bytes();v=json.dumps(dict(size=len(b),sha256=hashlib.sha256(b).hexdigest()),sort_keys=True,separators=(',',':')).encode()
  allrows.append((k,v))
h=hashlib.sha256()
for k,v in allrows:h.update(struct.pack('<I',len(k))+k+v)
assert h.hexdigest()=='df743cf5227fda6e73dbaaf62c55703f285a0bcd6392b69bc9ef3448934cfc40'
base=dict(allrows[:8000]);rows=base.copy()
def dump(label,ops):
 wire=b''.join(json.dumps(dict(key=k.hex(),value=hashlib.sha256(v).hexdigest() if v is not None else None),sort_keys=True,separators=(',',':')).encode()+b'\n' for k,v in ops)
 (dest/(label+'.jsonl.gz')).write_bytes(gzip.compress(wire,mtime=0))
dump('base',sorted(base.items()))
for label in ('scatter32','dense32','mixed512','revert'):
 old=rows.copy()
 if label=='revert':rows=base.copy()
 else:
  count=512 if label=='mixed512' else 32
  for i in range(count):
   j=(i*7919+211)%8000 if label!='dense32' else 2000+i;k,_=allrows[j]
   if i%7==0:rows.pop(k,None)
   else:rows[k]=allrows[8000+(i*17)%(len(allrows)-8000)][1]
   if label=='mixed512' and i%8==0:
    k,v=allrows[8000+i%(len(allrows)-8000)];rows[k]=v
 dump(label,[(k,rows.get(k)) for k in sorted(set(rows)|set(old)) if rows.get(k)!=old.get(k)])
