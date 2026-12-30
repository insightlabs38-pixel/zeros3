import pathlib,sys,json,hashlib,contextlib,io,importlib.util,bisect,random,statistics
import numpy as np
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('mask4094',base/'4094/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);fa=x.x
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(src))
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4094/out/result.json'));out=[]
 for q in receipt['sources']:
  if 'softmasked' not in q['raw']['path']:continue
  body=(root/q['raw']['path']).read_bytes();maskMeta=json.loads((root/q['map']['path']).read_bytes());record=fa.parse(body)[0][1];b=(root/'core'/(maskMeta['core']+'.fas')).read_bytes();case=(root/'side'/(maskMeta['case']+'.case')).read_bytes()
  assert b[4]==1;n,start=fa.readuv(b,5);assert n==len(record);packedEnd=start+(n+3)//4;ne,p=fa.readuv(b,packedEnd);first=p;prev=0;index=[]
  for i in range(ne):
   d,q0=fa.readuv(b,p);at=prev+d
   if i%32==0:index.append((at,prev,p,i))
   prev=at;p=q0+1
  assert p==len(b);points=[a[0]for a in index];rng=random.Random(4096);results=[]
  for sz in (4096,65536):
   vals=[]
   for i in range(128):
    lo=rng.randrange(n-sz+1)if i>1 else (0 if i==0 else n-sz);hi=lo+sz;l0=lo//4;h0=(hi+3)//4
    packed=np.frombuffer(b[start+l0:start+h0],dtype=np.uint8);decoded=np.empty(len(packed)*4,dtype=np.uint8);lut=np.frombuffer(b'ACGT',dtype=np.uint8)
    for j in range(4):decoded[j::4]=lut[(packed>>(6-2*j))&3]
    got=bytearray(decoded[lo-l0*4:hi-l0*4].tobytes());prev=0;p0=first;j=0
    if index:
     _,prev,p0,j=index[max(0,bisect.bisect_right(points,lo)-1)]
    p=p0
    while j<ne:
     d,q0=fa.readuv(b,p);at=prev+d;v=b[q0];p=q0+1;prev=at;j+=1
     if at>=hi:break
     if at>=lo:got[at-lo]=v
    c0=lo//8;c1=(hi+7)//8;bits=np.unpackbits(np.frombuffer(case[c0:c1],dtype=np.uint8),bitorder='big')[lo-c0*8:hi-c0*8]
    u=np.frombuffer(got,dtype=np.uint8);got=np.where(bits,u|32,u).astype(np.uint8).tobytes()
    assert got==record[lo:hi];vals.append((h0-l0+c1-c0+p-p0,p-p0))
   results.append({'request':sz,'samples':len(vals),'meanLogical':round(statistics.mean(a for a,b in vals),2),'p95Logical':sorted(a for a,b in vals)[120],'maxLogical':max(a for a,b in vals),'meanException':round(statistics.mean(b for a,b in vals),2)})
  out.append({'file':q['raw']['path'],'sourceSHA':q['raw']['sha'],'exceptions':ne,'residentIndexBytes':len(index)*24,'caseBytes':len(case),'results':results})
 print(json.dumps({'files':out,'note':'actual exact raw record byte selections; logical encoded spans and resident sparse exception index only, not physical I/O or FASTA line layout ranges'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
