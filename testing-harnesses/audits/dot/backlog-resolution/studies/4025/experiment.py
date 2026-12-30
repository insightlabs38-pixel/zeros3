import pathlib,sys,json,hashlib,subprocess,importlib.util
import pyorc,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('source3999',base/'3999/experiment.py');s=importlib.util.module_from_spec(spec);spec.loader.exec_module(s)
spec=importlib.util.spec_from_file_location('java4007',base/'4007/experiment.py');j=importlib.util.module_from_spec(spec);spec.loader.exec_module(j);m=j.m

def main(root,jar):
 root=pathlib.Path(root);jar=pathlib.Path(jar);root.mkdir(exist_ok=True);assert hashlib.sha256(jar.read_bytes()).hexdigest()=='3632062a776c261f9c7a523cd9134b1526afdd4c4687ffec5b0ac52f62209c1b'
 t,manifest=s.table();records=t.to_pylist();inputs=[];out=[]
 # Actual source prefixes with controlled UTF-8 extrema crossing the Java 1024-byte statistic boundary.
 for i,(a,b)in enumerate(((0,800),(800,1600),(0,1600))):
  rows=[]
  for k,r in enumerate(records[a:b],a):
   source=(s.root/r['path']).read_bytes()[:2048].decode('utf-8','replace')
   prefix=('A'*1023+'é' if k<800 else 'z'*1023+'🧪')
   if k%5==0:prefix='M'*1023+'λ'
   rows.append({'path':r['path'],'size':r['size'],'text':prefix+source})
  p=root/f'input-{i}.json';p.write_text(''.join(json.dumps(v,ensure_ascii=False,separators=(',',':'))+'\n'for v in rows));f=root/f'output-{i}.orc';cmd=['java','-Xmx256m','-jar',str(jar),'convert','-s','struct<path:string,size:bigint,text:string>','-o',str(f),str(p)]
  q=subprocess.run(cmd,capture_output=True,text=True,timeout=120);assert q.returncode==0,(q.stdout[-1000:],q.stderr[-1000:]);raw=f.read_bytes();ins=j.inspect(f);assert ins['writer']=='ORC_JAVA_WRITER' and ins['rows']==len(rows)
  with f.open('rb')as fd:rr=pyorc.Reader(fd);actual=list(rr);assert actual==[(r['path'],r['size'],r['text'])for r in rows]
  table=orc.ORCFile(f).read();assert table.to_pylist()==rows
  psstart=len(raw)-1-raw[-1];ps=m.fields(raw[psstart:-1]);fs=psstart-m.one(ps,1);ft=m.fields(j.decode(raw[fs:psstart],ins['compression'],ins['compressionBlock'])[0]);st=m.fields(ft[7][3]);ststr=m.fields(m.one(st,4));bounds={str(k):{'bytes':len(m.one(ststr,k)),'hexPrefix':m.one(ststr,k)[:8].hex(),'hexSuffix':m.one(ststr,k)[-8:].hex()}for k in (1,2,4,5)if k in ststr}
  assert 4 in ststr and 5 in ststr and 1 not in ststr and 2 not in ststr
  lower=m.one(ststr,4);upper=m.one(ststr,5);lo=min(r['text'].encode()for r in rows);hi=max(r['text'].encode()for r in rows);assert lower<=lo<=hi<upper and len(lower)<=1024 and len(upper)<=1028;lower.decode('utf-8');upper.decode('utf-8')
  inputs.append((lower,upper,lo,hi));out.append({'rows':len(rows),'inputSHA':hashlib.sha256(p.read_bytes()).hexdigest(),'fileSHA':hashlib.sha256(raw).hexdigest(),'fileBytes':len(raw),'writer':ins['writer'],'codec':ins['compression'],'stripes':len(ins['stripes']),'columnStatIds':sorted(st),'stringStatIds':sorted(ststr),'bounds':bounds,'sum':m.one(ststr,3),'exactMinSHA':hashlib.sha256(lo).hexdigest(),'exactMaxSHA':hashlib.sha256(hi).hexdigest()})
 assert min(inputs[0][0],inputs[1][0])==inputs[2][0] and max(inputs[0][1],inputs[1][1])==inputs[2][1]
 print(json.dumps({'version':'2.1.3','sourceManifest':manifest,'files':out,'sourceBoundsEqualFullOracle':True},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
