import json,hashlib,pathlib,urllib.request,sys
dest=pathlib.Path(sys.argv[1]);dest.mkdir(exist_ok=True)
repo='owid/covid-19-data';path='public/data/owid-covid-data.csv'
commit='f0d53320b19703cf565940d8269181a8423d7032' # original checked source revision
url='https://raw.githubusercontent.com/'+repo+'/'+commit+'/'+path
p=dest/'owid.csv';h=hashlib.sha256()
with urllib.request.urlopen(url,timeout=90) as src,p.open('wb') as out:
 while b:=src.read(1<<20):out.write(b);h.update(b)
assert h.hexdigest()=='8473d0f0fdf962e1ffbd5b85b18726fc96a49bab109e271186c339725a12b10c'
print(json.dumps(dict(project=repo,commit=commit,path=path,url=url,sha256=h.hexdigest(),bytes=p.stat().st_size,license_source='https://github.com/owid/covid-19-data'),sort_keys=True))
