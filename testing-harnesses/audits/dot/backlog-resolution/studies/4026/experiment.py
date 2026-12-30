import pathlib,sys,json,hashlib,subprocess,importlib.util,contextlib,io
import pyorc,pyarrow as pa,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('java4025',base/'4025/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m;j=x.j

def tail(p):
 b=p.read_bytes();psstart=len(b)-1-b[-1];ps=m.fields(b[psstart:-1]);fs=psstart-m.one(ps,1);meta=fs-m.one(ps,5,0);kind=m.one(ps,2,0);block=m.one(ps,3,256<<10);ft=m.fields(j.decode(b[fs:psstart],kind,block)[0]);return b,ft,meta,kind,block

def stripe_hash(b,f):
 a=[]
 for z in f[3]:
  s=m.fields(z);off=m.one(s,1);ln=sum(m.one(s,i,0)for i in (2,3,4));a.append(hashlib.sha256(b[off:off+ln]).hexdigest())
 return a

def main(root,jar):
 root=pathlib.Path(root);jar=pathlib.Path(jar)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,jar)
 assert json.loads(buf.getvalue())==json.load(open(base/'4025/out/result.json'))
 source=[root/'output-0.orc',root/'output-1.orc'];out=root/'merged-java.orc';cmd=['java','-Xmx256m','-jar',str(jar),'merge','-o',str(out),*map(str,source)];q=subprocess.run(cmd,capture_output=True,text=True,timeout=120);assert q.returncode==0,(q.stdout[-1000:],q.stderr[-1000:]);assert out.is_file()
 a,b=[tail(p)for p in source];c=tail(out);original=stripe_hash(a[0],a[1])+stripe_hash(b[0],b[1]);merged=stripe_hash(c[0],c[1]);assert merged==original
 expected=pa.concat_tables([orc.ORCFile(p).read()for p in source]);assert orc.ORCFile(out).read().equals(expected);assert orc.ORCFile(root/'output-2.orc').read().equals(expected)
 with out.open('rb')as fd:assert len(pyorc.Reader(fd))==len(expected)
 stat=[]
 for i,(u,v,w)in enumerate(zip(a[1][7],b[1][7],c[1][7])):
  u,v,w=[m.fields(raw)for raw in (u,v,w)];assert m.one(u,1)+m.one(v,1)==m.one(w,1)
  actual=[m.one(p,11,None)for p in (u,v,w)];check=None
  if all(z is not None for z in actual):check=actual[0]+actual[1]==actual[2]
  stat.append({'column':i,'sourceCounts':[m.one(u,1),m.one(v,1)],'mergedCount':m.one(w,1),'bytesOnDisk':actual,'bytesAddExactly':check,'statIds':sorted(w)})
 # Java merge semantics for bounded text extrema can be compared without borrowing full-writer stats.
 fields=[m.fields(m.one(m.fields(f[7][3]),4))for _,f,*_ in (a,b,c)];assert min(m.one(p,4)for p in fields[:2])==m.one(fields[2],4);assert max(m.one(p,5)for p in fields[:2])==m.one(fields[2],5)
 print(json.dumps({'rows':len(expected),'sourceSHA':[hashlib.sha256(a[0]).hexdigest(),hashlib.sha256(b[0]).hexdigest()],'mergedSHA':hashlib.sha256(c[0]).hexdigest(),'mergedBytes':len(c[0]),'stripeHashes':merged,'exactStripeReused':True,'exactBoundMerge':True,'statistics':stat},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
