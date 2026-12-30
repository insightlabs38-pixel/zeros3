import pathlib,sys,json,struct,csv,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for a in json.load(open('studies/4912/out/reference.json')):
 if a['kind']=='sparsevec':continue
 width=4 if a['kind']=='vector' else 2;rows={int(x['k']):bytes.fromhex(x['wire']) for x in csv.DictReader(open(root/a['kind']/'oracle.csv')) if x['wire']!='-'}
 for q in a['rows']:
  if q.get('mode')!='external-plain':continue
  dim=q['dimension'];wire=rows[q['key']];assert sha(wire)==q['wireSHA'];r=[]
  for i,n in [(0,0),(0,1),(dim//2,17),(dim-7,7),(0,dim)]:
   p=wire[4+i*width:4+(i+n)*width];raw=b''.join(p[j:j+width][::-1] for j in range(0,len(p),width));r.append(dict(offset=i,count=n,sha=sha(raw)))
  out.append(dict(kind=a['kind'],ctid=q['ctid'],key=q['key'],dim=dim,width=width,rawSHA=q['rawSHA'],rawBytes=q['rawBytes'],baseSHA=a['baseSHA'],toastSHA=a['toastSHA'],toastOID=a['toastOID'],ranges=r))
print(json.dumps(out,separators=(',',':')))
