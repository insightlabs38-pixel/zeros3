import base64,bisect,calendar,datetime,gzip,hashlib,json,pathlib,random,sys
import numpy as np
P=pathlib.Path(__file__).resolve().parents[2];ns={'__file__':str(P/'studies/5398/study.py')};exec((P/'studies/5398/study.py').read_text().split('results=[];source=[]')[0],ns)
runemit,bitemit,allruns,from_positions=[ns[x] for x in ('runemit','bitemit','allruns','from_positions')]
archive=P/'studies/5399/out/validity-masks.json.gz'
if '--replay' not in sys.argv:
 sources=[];records=[]
 for f in sorted(pathlib.Path('/tmp/zs-ghcn5399').glob('*.dly')):
  raw=f.read_bytes();source=dict(station=f.stem,sha256=hashlib.sha256(raw).hexdigest(),bytes=len(raw));sources.append(source)
  elementset={'TMAX','TMIN','PRCP','SNOW','SNWD','AWND','WT01','WT03','ACMC','ACMH','TAVG','WDF2','WSF2'}
  eligible=[];seen=set();minyear=9999
  for line in raw.splitlines():
   assert len(line)==269 and line[:11].decode()==f.stem
   y=int(line[11:15]);m=int(line[15:17]);el=line[17:21].decode()
   if y>2025 or el not in elementset:continue
   key=(y,m,el);assert key not in seen;seen.add(key);minyear=min(y,minyear);eligible.append((y,m,el,line))
  begin=datetime.date(minyear,1,1);end=datetime.date(2025,12,31);n=(end-begin).days+1
  masks={}
  for y,m,el,line in eligible:
   present,qc=masks.setdefault(el,(np.zeros(n,dtype=bool),np.zeros(n,dtype=bool)))
   start=(datetime.date(y,m,1)-begin).days
   for day in range(calendar.monthrange(y,m)[1]):
    b=21+8*day;v=int(line[b:b+5]);q=line[b+6:b+7]
    present[start+day]=v!=-9999;qc[start+day]=v!=-9999 and q==b' '
  unique={}
  for el,mm in masks.items():
   for mode,a in zip(('present','quality-pass'),mm):
    b=np.packbits(a,bitorder='little').tobytes();h=hashlib.sha256(b).hexdigest()
    z=unique.setdefault(h,dict(station=f.stem,begin=begin.isoformat(),n=n,valid=int(a.sum()),sha256=h,packed=base64.b64encode(b).decode(),names=[]));z['names'].append(el+':'+mode)
   assert not np.any(mm[1]&~mm[0])
  records.extend(unique.values())
 with archive.open('wb') as out:
  with gzip.GzipFile(filename='',fileobj=out,mode='wb',mtime=0) as g:g.write((json.dumps(dict(sources=sources,records=records),sort_keys=True,separators=(',',':'))+'\n').encode())
z=json.load(gzip.open(archive,'rt'));results=[]
for m in z['records']:
 packed=base64.b64decode(m['packed'],validate=True);assert hashlib.sha256(packed).hexdigest()==m['sha256']
 a=np.unpackbits(np.frombuffer(packed,dtype=np.uint8),bitorder='little')[:m['n']].astype(bool);pos=np.flatnonzero(a);assert len(pos)==m['valid']
 nvalid=len(pos);runs=allruns(a);prefix=np.cumsum([b-a for a,b in runs]).tolist();ws=[int.from_bytes(packed[i:i+8],'little') for i in range(0,len(packed),8)];bp=np.cumsum([w.bit_count() for w in ws]).tolist()
 assert (prefix[-1] if prefix else 0)==(bp[-1] if bp else 0)==nvalid
 qs=[(0,nvalid),(0,0),(nvalid,nvalid)];rng=random.Random(5399)
 for _ in range(100):
  i=rng.randrange(nvalid+1);j=min(nvalid,i+rng.choice([1,4,64,1024,nvalid//2+1]));qs.append((i,j))
 h=hashlib.sha256();qrows=rr=br=outs=0
 for lo,hi in qs:
  expected=from_positions(pos[lo:hi]);r,rv=runemit(lo,hi,runs,prefix);b,bv=bitemit(lo,hi,ws,bp)
  assert r==b==expected,(m['station'],m['names'],lo,hi)
  h.update(json.dumps(expected,separators=(',',':')).encode()+b'\n');qrows+=hi-lo;rr+=rv;br+=bv;outs+=len(expected)
 rb=16*len(runs);bb=len(packed)+4*len(bp)
 results.append(dict(station=m['station'],names=m['names'],n=m['n'],valid=nvalid,mask_sha=m['sha256'],rank_windows=len(qs),output_sha=h.hexdigest(),per_rank=qrows,run_visits=rr,bitmap_words=br,output_intervals=outs,run_bytes=rb,bitmap_rank_bytes=bb,choice='run' if rb<=bb else 'bitmap'))
out=dict(sources=z['sources'],archive_sha256=hashlib.sha256(archive.read_bytes()).hexdigest(),results=results)
(P/'studies/5399/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('masks',len(results),'queries',sum(x['rank_windows'] for x in results),'logical days',sum(x['n'] for x in results),'intervals',sum(x['output_intervals'] for x in results))
for x in results:print(x['station'],x['names'][:2],x['valid'],'run/bitmap bytes',x['run_bytes'],x['bitmap_rank_bytes'],'visits',x['per_rank'],x['run_visits'],x['bitmap_words'])
