import pathlib,sys,json,struct,csv,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for a in json.load(open('studies/4818/out/reference.json')):
 d=root/a['stage'];p=(d/'fsm.bin').read_bytes();assert sha(p)==a['sourceSHA'];vals=[int(x['avail']) for x in csv.DictReader(open(d/'free.csv'))];n=len(vals);slots=4069
 def phys(l):return l+l//slots+l//(slots*slots)+2
 maxima=[]
 for start in range(0,n,slots):
  block=phys(start//slots);v=max(vals[start:start+slots],default=0);maxima.append(dict(logical=start//slots,physical=block,maximum=v,mapped=block<len(p)//8192))
 queries=[]
 for off,count in [(0,n),(min(4060,n),min(64,max(0,n-4060))),(max(0,n-64),min(n,64))]:
  for threshold in [0,32,1024,4096,7009,8160]:
   hits=[(i,vals[i]) for i in range(off,off+count) if vals[i]>=threshold]
   raw=b''.join(struct.pack('<IH',i,v) for i,v in hits)
   pages=set(i//slots for i in range(off,off+count) if maxima[i//slots]['mapped'])
   selected={x for x in pages if maxima[x]['maximum']>=threshold}
   queries.append(dict(offset=off,count=count,minimum=threshold,hits=len(hits),sha=sha(raw),physical=len(selected)*8192,fullPhysical=len(pages)*8192))
 out.append(dict(stage=a['stage'],sourceSHA=sha(p),sourceBytes=len(p),heapPages=n,maxima=maxima,queries=queries))
print(json.dumps(out,separators=(',',':')))
