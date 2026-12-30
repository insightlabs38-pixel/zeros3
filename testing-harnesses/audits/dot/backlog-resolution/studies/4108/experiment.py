import pathlib,sys,json,hashlib,contextlib,io,importlib.util,collections,random
import pysam
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('csi4106',base/'4106/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def geom(k,shift,depth):
 for l in range(depth,-1,-1):
  base=((1<<(3*l))-1)//7
  if k>=base:
   width=1<<(shift+3*(depth-l));a=(k-base)*width;return a,a+width
 raise ValueError('bin')
def count(a,z,shift,depth):
 return sum(((z-1)>>s)-(a>>s)+1 for s in [shift+3*(depth-l)for l in range(depth+1)])
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(src))
 rec=json.loads(buf.getvalue());assert rec==json.load(open(base/'4106/out/result.json'))
 p=root/'intervals.bed.gz';raw=p.read_bytes();data,blocks=x.bgzf(raw);ib,_=x.bgzf((root/'intervals.bed.gz.csi').read_bytes());index,shift,depth=x.csi(ib);maxCoord=1<<(shift+3*depth)
 directory={p:(l,h)for p,z,l,h in blocks};directory[len(raw)]=(len(data),len(data))
 def vo(v):l,h=directory[v>>16];z=v&65535;assert z<=h-l;return l+z
 byRef=collections.defaultdict(list)
 for l in data.splitlines():
  c,a,z,_=l.split(b'\t');byRef[c].append((int(a),int(z),l))
 cases=[];names=sorted(byRef,key=lambda k:(-len(byRef[k]),k))[:6]
 with pysam.TabixFile(str(p),index=str(root/'intervals.bed.gz.csi'))as reader:
  for name in names:
   c,indexRef=name,index[name][0];rows=byRef[c];queries=[(0,maxCoord),(0,1<<36),((1<<36),(1<<37)),((1<<36)+1,(1<<36)+(1<<26))]
   queries += [(q['start'],q['end'])for q in rec['cases']if q['reference']==name.decode()]
   for a,z in queries:
    narrow=count(a,z,shift,depth);bins=[]
    for k in indexRef:
     lo,hi=geom(k,shift,depth)
     if lo<z and hi>a:bins.append(k)
    if narrow<=100000:assert set(bins)==set(x.overlapping_bins(a,z,shift,depth))&set(indexRef)
    ranges=sorted((vo(lo),vo(hi))for k in bins for lo,hi in indexRef[k]);merged=[]
    for lo,hi in ranges:
     if merged and lo<=merged[-1][1]:merged[-1][1]=max(merged[-1][1],hi)
     else:merged.append([lo,hi])
    found=[];hits=set()
    for lo,hi in merged:
     for l in data[lo:hi].splitlines():
      label,aa,zz,_=l.split(b'\t');aa=int(aa);zz=int(zz)
      if label==c and aa<z and zz>a:found.append(l)
     hits.update(i for i,(p,q,l,h)in enumerate(blocks)if l<hi and h>lo)
    wanted=[l for aa,zz,l in rows if aa<z and zz>a];actual=[r.encode()for r in reader.fetch(c.decode(),a,z)];assert found==wanted==actual
    cases.append({'reference':c.decode(),'start':a,'end':z,'theoreticalBinEnumeration':narrow,'existingBins':len(indexRef),'overlappingExistingBins':len(bins),'rows':len(found),'sha':x.sha(b'\n'.join(found)+(b'\n'if found else b'')),'compressedBytes':sum(blocks[i][1]-blocks[i][0]for i in hits)})
 print(json.dumps({'sourceSHA':rec['bgzfSHA'],'indexSHA':rec['indexSHA'],'minShift':shift,'depth':depth,'coordinateCapacity':maxCoord,'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
