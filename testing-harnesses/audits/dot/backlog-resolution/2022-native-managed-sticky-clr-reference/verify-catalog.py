import pathlib,json,subprocess,base64,hashlib
d=pathlib.Path(__file__).parent;a=json.loads((d/'data/manifest.json').read_text());out=[]
def fetch(url):
 return json.loads(subprocess.check_output(['curl','--max-time','25','--retry','1','-sSfL',url]))
for x in a:
 p=x['group'];v=x['version'];url=f'https://api.nuget.org/v3/registration5-semver1/{p}/{v}.json';r=fetch(url);u=r['catalogEntry'];c=fetch(u) if isinstance(u,str)else u
 if 'packageHash'not in c:
  u=c.get('@id',u);c=fetch(u)
 assert c['packageHashAlgorithm'].lower().replace('-','')=='sha512';b=(d/'data'/(x['name']+'.nupkg')).read_bytes()
 assert base64.b64decode(c['packageHash'])==hashlib.sha512(b).digest(),x['name']
 out.append(dict(name=x['name'],registration=url,catalog=u,sha512=c['packageHash'],verified=True));print(x['name'],u,flush=True)
(d/'catalog-receipts.json').write_text(json.dumps(out,indent=2)+'\n')
