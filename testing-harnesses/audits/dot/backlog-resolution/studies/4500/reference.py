"""Independent actual atomic Nbit offsets, precision, byte order, stored padding."""
import pathlib,sys,json,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for q in json.load(open('studies/4499/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];p=q['params'];assert len(p)==8 and p[0]==8 and p[3]==1;cs=[]
 for c in q['chunks']:
  z=b[c['offset']:c['offset']+c['wireBytes']];assert sha(z)==c['wireSHA'];count,elem,order,prec,off=p[2],p[4],p[5],p[6],p[7];assert 0<prec<=elem*8 and off+prec<=elem*8
  if p[1] or c['mask']&1:raw=z;again=z
  else:
   assert len(z)==count*prec//8+1;stream=int.from_bytes(z,'big');shift=len(z)*8;mask=(1<<prec)-1;values=[]
   for _ in range(count):shift-=prec;values.append((stream>>shift&mask)<<off)
   assert stream&((1<<shift)-1)==0;raw=b''.join(x.to_bytes(elem,'little' if order==0 else 'big') for x in values);v=0
   for x in values:v=v<<prec|(x>>off&mask)
   again=(v<<shift).to_bytes(len(z),'big')
  assert again==z and sha(raw)==c['rawSHA'],(q['file'],prec,off,q['padding'],raw.hex(),c['rawHex'])
  cs.append(dict(coordinates=c['coordinates'],rawSHA=sha(raw),wireSHA=sha(z),wireBytes=len(z),precision=prec,offset=off,noOp=bool(p[1] or c['mask']&1)))
 rows.append(dict(file=q['file'],chunks=cs));print(q['file'],len(cs),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),noOp=sum(c['noOp'] for r in rows for c in r['chunks'])),separators=(',',':')))
