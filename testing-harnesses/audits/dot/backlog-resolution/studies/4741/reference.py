import pathlib,sys,json,hashlib
sys.path.insert(0,str(pathlib.Path('studies/4739').resolve()))
from explore import readmeta,sha
root=pathlib.Path(sys.argv[1]);out=[];cat=json.load(open('studies/4738/out/reference.json'))['rows'];stats=json.load(open('studies/4739/out/reference.json'))
for r,s in zip(cat,stats):
 z=(root/r['profile']).read_bytes();assert sha(z)==r['sourceSHA']; x=next(x for x in r['entries'] if x['kind']==1);points=[x['tablePointer']]+[p for g in s['receipt']['groups'] for p in g['dataPointers']];rows=[]
 for p in points:
  b=readmeta(z,p['pointer'],p['offset']);rows.append(dict(**p,length=len(b),sha=sha(b),prefixSHA=sha(b[:min(64,len(b))])))
 out.append(dict(profile=r['profile'],sourceSHA=r['sourceSHA'],sourceBytes=len(z),rows=rows))
print(json.dumps(out,separators=(',',':')))
