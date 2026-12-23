import gzip, zipfile, json, sys
b=sys.argv[1]; src=b+'/src/'; cap=2<<20
def data(n):
    if n=='climate':
        z=zipfile.ZipFile(src+'climate.zip'); return z.open(z.namelist()[0]).read(cap+1)
    return gzip.open(src+n+'.gz').read(cap+1)
spec=[]
for n in ('events','auth','climate','ghcn'):
    try: d=data(n)
    except Exception as e: print(n,'missing:',e); continue
    if len(d)>cap: d=d[:d.rindex(b'\n',0,cap)+1]
    p=b+'/derived/'+n+'.txt'; open(p,'wb').write(d); spec.append({'name':n,'file':p}); print(n,len(d),d.count(b'\n'),'lines')
json.dump(spec,open(sys.argv[2],'w'))
