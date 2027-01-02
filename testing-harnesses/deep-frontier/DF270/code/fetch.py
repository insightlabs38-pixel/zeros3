import json,sys,subprocess,tarfile,io,urllib.request,concurrent.futures as cf,os
root=sys.argv[1]
def get(job):
    url,member,out=job
    if os.path.exists(out): return out,os.path.getsize(out)
    b=urllib.request.urlopen(url,timeout=300).read()
    with tarfile.open(fileobj=io.BytesIO(b),mode='r:gz') as t:
        for m in t:
            if m.name.endswith(member):
                open(out,'wb').write(t.extractfile(m).read()); return out,os.path.getsize(out)
    return out,-1
jobs=[]
d=json.load(open(root+'/dl/octokitopenapi.json')); vs=sorted((d['time'][v],v) for v in d['versions'] if '-' not in v)
for i,(t,v) in enumerate(vs[-30:]): jobs.append((d['versions'][v]['dist']['tarball'],'generated/api.github.com.json',f'{root}/rev/gh/{i:03}.json'))
d=json.load(open(root+'/dl/mdnbrowser-compat-data.json')); vs=sorted((d['time'][v],v) for v in d['versions'] if v.startswith('5.'))
print(len(vs),vs[0],vs[-1])
for i,(t,v) in enumerate(vs[:60]): jobs.append((d['versions'][v]['dist']['tarball'],'data.json',f'{root}/rev/bcd/{i:03}.json'))
with cf.ThreadPoolExecutor(6) as p:
    for r in p.map(get,jobs): print(*r)
