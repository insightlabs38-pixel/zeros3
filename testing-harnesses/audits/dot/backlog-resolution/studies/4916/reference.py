import pathlib,sys,json,struct,csv,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();a=next(x for x in json.load(open('studies/4912/out/reference.json')) if x['kind']=='sparsevec');rows={int(x['k']):bytes.fromhex(x['wire']) for x in csv.DictReader(open(root/'sparsevec'/'oracle.csv')) if x['wire']!='-'};out=[]
for q in a['rows']:
 if q.get('mode')!='external-plain':continue
 b=rows[q['key']];dim,n,res=struct.unpack_from('>III',b);assert sha(b)==q['wireSHA'];ranges=[]
 for o,c in [(0,0),(0,1),(n//2,17),(n-7,7),(0,n)]:
  idx=b[12+o*4:12+(o+c)*4];v=b[12+n*4+o*4:12+n*4+(o+c)*4];raw=b''.join(idx[j:j+4][::-1]+v[j:j+4][::-1] for j in range(0,len(idx),4));ranges.append(dict(offset=o,count=c,sha=sha(raw)))
 out.append(dict(ctid=q['ctid'],key=q['key'],dim=dim,nnz=n,rawBytes=q['rawBytes'],rawSHA=q['rawSHA'],baseSHA=a['baseSHA'],toastSHA=a['toastSHA'],toastOID=a['toastOID'],ranges=ranges))
print(json.dumps(out,separators=(',',':')))
