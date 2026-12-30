import pathlib,json,struct,hashlib,csv,math,os
out=[]
for label,ref,root in [('small','studies/4879/out/ivf.json',os.getenv('ZS4878_ROOT','/workspace/scratch/59970b1bf780/zs-pg4878')),('lifecycle','studies/4882/out/ivf.json',os.getenv('ZS4881_ROOT','/workspace/scratch/59970b1bf780/zs-pg4881')),('wide','studies/4888/out/reference.json',os.getenv('ZS4887_ROOT','/workspace/scratch/59970b1bf780/zs-pg4887'))]:
 for a in json.load(open(ref)):
  d=pathlib.Path(root)/a['stage'];p=(d/'ivf.bin').read_bytes();assert hashlib.sha256(p).hexdigest()==a['sourceSHA'];rows={}
  for r in csv.DictReader(open(d/'visible.csv')):b,l=map(int,r['ctid'][1:-1].split(','));rows[b,l]=int(r['k'])
  truth=list(csv.DictReader(open(d/'query.csv')));expected=[int(x['k']) for x in truth];values=[]
  for x in a['records']:
   page=p[x['block']*8192:(x['block']+1)*8192];v=struct.unpack_from('<I',page,24+4*(x['lp']-1))[0];off=v&32767;n=v>>17;q=page[off:off+n];size=struct.unpack_from('<I',q,8)[0]>>2;dim=struct.unpack_from('<H',q,12)[0];f=struct.unpack_from('<'+'f'*dim,q,16);wire=struct.pack('>HH',dim,0)+struct.pack('>'+'f'*dim,*f);assert hashlib.sha256(wire).hexdigest()==x['wireSHA'];distance=sum((v-1.0)**2 for v in f);values.append((x,distance))
  lists=sorted([(dist,x['block'],x['lp']) for x,dist in values if x['kind']=='list']);entries=[(dist,rows[tuple(x['heap'])],tuple(x['owner']),x['block']) for x,dist in values if x['kind']=='entry'];full=sorted(entries)[:32];assert [x[1] for x in full]==expected,(label,a['stage'],[x[1] for x in full],expected)
  for x,q in zip(full,truth):assert abs(math.sqrt(x[0])-float(q['distance']))<1e-4
  panels=[]
  for probes in sorted(set([1,2,4,8,len(lists)])):
   owners={(x[1],x[2]) for x in lists[:probes]};cand=[x for x in entries if x[2] in owners];top=sorted(cand)[:32];keys=[x[1] for x in top];panels.append(dict(probes=probes,entries=len(cand),physical=8192*len(set(x[3] for x in cand)),recall=len(set(keys)&set(expected)),keys=keys))
  out.append(dict(label=label,stage=a['stage'],sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],exactKeys=expected,panels=panels))
print(json.dumps(out,separators=(',',':')))
