"""Public Simple API snapshots, PEP 691/700. Metadata only, no artifacts downloaded."""
import hashlib,json,pathlib,urllib.request,sys,gzip,datetime
out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
projects=['botocore','django','numpy','scipy','pandas','pyarrow','cryptography','requests']
events=[];inputs=[]
for name in projects:
 u='https://pypi.org/simple/'+name+'/'
 req=urllib.request.Request(u,headers={'Accept':'application/vnd.pypi.simple.v1+json','User-Agent':'ZeroS3 research metadata reference'})
 with urllib.request.urlopen(req,timeout=45) as r:b=r.read();serial=r.headers.get('X-PyPI-Last-Serial')
 data=json.loads(b);(out/(name+'.json.gz')).write_bytes(gzip.compress(b,mtime=0))
 n=0;unknown=0
 for f in data['files']:
  if not all(k in f for k in ('upload-time','size','hashes')) or not f['hashes'].get('sha256'):
   unknown+=1;continue
  ts=datetime.datetime.fromisoformat(f['upload-time'].replace('Z','+00:00'))
  # Exact integer microseconds since epoch; no floating timestamp conversion.
  dt=ts-datetime.datetime(1970,1,1,tzinfo=datetime.timezone.utc);t=(dt.days*86400+dt.seconds)*1000000+dt.microseconds
  key=name+('/wheel' if f['filename'].endswith('.whl') else '/source')
  identity=hashlib.sha256((name+'\0'+f['filename']+'\0'+f['hashes']['sha256']).encode()).hexdigest()
  events.append(dict(key=key,t=t,v=int(f['size']),id=identity,project=name,filename=f['filename'],sha256=f['hashes']['sha256']));n+=1
 inputs.append(dict(project=name,url=u,serial=serial,sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),events=n,missing=unknown))
events.sort(key=lambda x:(x['t'],x['id']))
raw=''.join(json.dumps(x,separators=(',',':'),sort_keys=True)+'\n' for x in events).encode()
(out/'events.jsonl.gz').write_bytes(gzip.compress(raw,mtime=0))
print(json.dumps(dict(inputs=inputs,events=len(events),event_sha256=hashlib.sha256(raw).hexdigest(),compressed_sha256=hashlib.sha256((out/'events.jsonl.gz').read_bytes()).hexdigest()),sort_keys=True))
