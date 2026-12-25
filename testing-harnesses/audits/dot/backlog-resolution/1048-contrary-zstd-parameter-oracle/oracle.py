# Local research oracle, no store/protocol changes or external dependency proposal.
import pathlib,subprocess,tempfile,time,hashlib,json,sys
w=pathlib.Path(sys.argv[1]); out=[]
cases=[('go','wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt'),('elf','elf116-corpus/rg-15.0.0.elf'),('dex','dex111-corpus/loop-20302.dex'),('hdfs','f49-measure/data/HDFS_2k.log'),('linux','f49-measure/hold-data/Linux_2k.log')]
def comp(body,path,level,check,stream,args=()):
 cmd=['zstd','-q','-T1','-c',f'-{level}','--check' if check else '--no-check',*args,'-' if stream else str(path)]
 start=time.perf_counter_ns(); p=subprocess.run(cmd,input=body if stream else None,capture_output=True,check=True);return p.stdout,time.perf_counter_ns()-start
def frame(b):
 # standard first frame descriptor only; no unknown external headers accepted here
 if b[:4]!=b'\x28\xb5\x2f\xfd' or len(b)<5:raise ValueError('standard frame expected')
 f=b[4];return [bool(f&4),bool(f&32),f>>6,f&3]
with tempfile.TemporaryDirectory() as d:
 p=pathlib.Path(d)/'plain'
 for name,path in cases:
  whole=(w/path).read_bytes();body=whole[:524288];p.write_bytes(body)
  candidates=[]
  for l in (3,1,6,9,15):
   for c in (True,False):
    for stream in (False,True):
     raw,ns=comp(body,p,l,c,stream)
     candidates.append((f'{l}/{c}/{stream}',raw,ns))
  observations=[]
  controls=[('known-L3',3,True,False,()),('known-L9-stream-no-check',9,False,True,()),('unknown-L5',5,True,False,()),('unknown-L19',19,True,False,()),('unknown-long-L3',3,True,False,('--long=27',)),('unknown-explicit-hash-L3',3,True,False,('--zstd=hashLog=15',))]
  for label,l,c,stream,args in controls:
   raw,ns=comp(body,p,l,c,stream,args)
   plain=subprocess.run(['zstd','-q','-d','-c','-'],input=raw,capture_output=True,check=True).stdout
   assert plain==body
   hit=next((i for i,q in enumerate(candidates) if q[1]==raw),None)
   filtered=[q for q in candidates if frame(q[1])==frame(raw)]
   filteredhit=next((i for i,q in enumerate(filtered) if q[1]==raw),None)
   assert (hit is None)==(filteredhit is None)
   observations.append(dict(control=label,bytes=len(raw),sha=hashlib.sha256(raw).hexdigest(),flags=frame(raw),match=None if hit is None else candidates[hit][0],full_tries=len(candidates) if hit is None else hit+1,header_tries=len(filtered) if filteredhit is None else filteredhit+1,full_ns=sum(q[2] for q in candidates[:None if hit is None else hit+1]),header_ns=sum(q[2] for q in filtered[:None if filteredhit is None else filteredhit+1])))
  out.append(dict(name=name,source=path,full_sha=hashlib.sha256(whole).hexdigest(),plain_sha=hashlib.sha256(body).hexdigest(),observations=observations))
print(json.dumps(out,indent=2))
