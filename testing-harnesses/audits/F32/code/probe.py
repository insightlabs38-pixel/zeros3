import json,urllib.request,sys
def get(u): return json.load(urllib.request.urlopen(u,timeout=60))
for p in sys.argv[1:]:
    kind,name=p.split(':',1)
    if kind=='pypi':
        d=get(f'https://pypi.org/pypi/{name}/json')
        vs=list(d['releases'].keys())[-8:]
        for v in vs:
            fs=[(f['filename'],f['size']) for f in d['releases'][v] if f['packagetype']=='sdist' or 'manylinux' in f['filename'] and 'x86_64' in f['filename']][:3]
            print(name,v,fs)
    else:
        d=get(f'https://registry.npmjs.org/{name}')
        vs=list(d['versions'].keys())[-6:]
        for v in vs: print(name,v,d['versions'][v]['dist'].get('unpackedSize'))
