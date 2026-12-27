import pathlib,subprocess,hashlib,base64,json,zipfile
d=pathlib.Path(__file__).parent/'data';out=[]
for package,title,vers in [('newtonsoft.json','Newtonsoft.Json',['13.0.1','13.0.2','13.0.3']),('system.text.json','System.Text.Json',['9.0.0','9.0.1','9.0.2'])]:
 for v in vers:
  name=package+'-'+v;url=f'https://api.nuget.org/v3-flatcontainer/{package}/{v}/{package}.{v}.nupkg';p=d/(name+'.nupkg');q=d/(name+'.sha512')
  subprocess.run(['curl','--max-time','35','--retry','1','-sSfL',url,'-o',str(p)],check=True)
  r=subprocess.run(['curl','--max-time','20','-sSfL',url+'.sha512','-o',str(q)],capture_output=True)
  b=p.read_bytes();h=hashlib.sha512(b).digest();official=False
  if r.returncode==0:
   raw=q.read_text().strip();assert base64.b64decode(raw)==h;official=True
  else:
   print('sidecar unavailable',name,r.returncode,flush=True)
  with zipfile.ZipFile(p) as z:
   member='lib/netstandard2.0/'+title+'.dll';x=z.read(member)
  f=d/(name+'.dll');f.write_bytes(x);r=dict(name=name,group=package,version=v,url=url,member=member,archive_bytes=len(b),archive_sha256=hashlib.sha256(b).hexdigest(),archive_sha512=base64.b64encode(h).decode(),official_sha512_verified=official,bytes=len(x),sha256=hashlib.sha256(x).hexdigest());out.append(r);print(r,flush=True)
(d/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
