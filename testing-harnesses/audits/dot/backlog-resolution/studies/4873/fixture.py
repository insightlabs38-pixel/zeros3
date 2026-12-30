import pathlib,sys,json,struct,hashlib,csv
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);dst=pathlib.Path(sys.argv[2]);dst.mkdir(parents=True,exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4871/out/reference.json'));p=(root/'heap.bin').read_bytes();assert sha(p)==m['sourceSHA'];oracle={x[0]:x[2:] for x in list(csv.reader(open(root/'oracle.csv')))[1:]};out=[]
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==4;at=th['t_hoff']+4;ctid=f"({b},{x['lp']})"
  for j in range(1,4):
   if th['t_bits'] and th['t_bits'][j]=='0':assert m['payloads'][ctid][j-1] is None;continue
   if q[at]&1:z=q[at]>>1;raw=q[at+1:at+z];at+=z
   else:align=8 if j==2 else 4;at=(at+align-1)//align*align;z=struct.unpack_from('<I',q,at)[0];assert z&3==0;z>>=2;raw=q[at+4:at+z];at+=z
   a=m['payloads'][ctid][j-1];assert len(raw)==a['bytes'] and sha(raw)==a['sha'];name=f'{b}-{x["lp"]}-{j}.bin';(dst/name).write_bytes(raw);wire=bytes.fromhex(oracle[ctid][j-1]);out.append(dict(file=name,sha=sha(raw),bytes=len(raw),wireSHA=sha(wire),wireBytes=len(wire),oid=struct.unpack_from('>I',wire,8)[0]))
  assert at==len(q)
print(json.dumps(out,separators=(',',':')))
