import pathlib,json,hashlib,struct,os
out=[]
for label,ref,root in [('small','studies/4879/out/ivf.json',os.getenv('ZS4878_ROOT','/workspace/scratch/59970b1bf780/zs-pg4878')),('lifecycle','studies/4882/out/ivf.json',os.getenv('ZS4881_ROOT','/workspace/scratch/59970b1bf780/zs-pg4881')),('wide','studies/4888/out/reference.json',os.getenv('ZS4887_ROOT','/workspace/scratch/59970b1bf780/zs-pg4887'))]:
 for a in json.load(open(ref)):
  p=(pathlib.Path(root)/a['stage']/'ivf.bin').read_bytes();assert hashlib.sha256(p).hexdigest()==a['sourceSHA'];lists=[x for x in a['records'] if x['kind']=='list'];entries=[x for x in a['records'] if x['kind']=='entry'];queries=[]
  for select in [[],[lists[0]],[lists[len(lists)//2]],[lists[-1]],[lists[0],lists[-1]],lists]:
   owners={(x['block'],x['lp']) for x in select};chosen=[x for x in entries if tuple(x['owner']) in owners];hash=hashlib.sha256()
   for x in chosen:
    page=p[x['block']*8192:(x['block']+1)*8192];v=struct.unpack_from('<I',page,24+4*(x['lp']-1))[0];off=v&32767;n=v>>17;q=page[off:off+n];size=struct.unpack_from('<I',q,8)[0]>>2;dim=struct.unpack_from('<H',q,12)[0];raw=q[16:8+size];wire=struct.pack('>HH',dim,0)+b''.join(raw[i:i+4][::-1] for i in range(0,len(raw),4));assert hashlib.sha256(wire).hexdigest()==x['wireSHA'];hash.update(struct.pack('<IH',*x['heap'])+wire)
   queries.append(dict(owners=[list(x) for x in sorted(owners)],entries=len(chosen),physical=8192*len({x['block'] for x in chosen}),sha=hash.hexdigest()))
  out.append(dict(label=label,stage=a['stage'],sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],queries=queries))
print(json.dumps(out,separators=(',',':')))
