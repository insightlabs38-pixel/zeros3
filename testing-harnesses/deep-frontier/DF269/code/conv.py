import sys,json,re,zipfile,lzma,gzip
what,src,out=sys.argv[1:4]
def w(rows):
    with open(out,'w') as f:
        for k,d in rows: f.write(json.dumps({"k":k,"v":d},ensure_ascii=False,separators=(',',':'))+'\n')
if what=='osv':
    z=zipfile.ZipFile(src); w(sorted((n[:-5],json.loads(z.read(n))) for n in z.namelist() if n.endswith('.json')))
elif what=='gh':
    seen={}
    for i,l in enumerate(gzip.open(src,'rt')):
        if i>=60000: break
        d=json.loads(l); seen[d['id']]=d
    w(sorted(seen.items()))
elif what=='deb':
    rx=re.compile(r'^([^\s:(\[]+)(?::(\w+))?\s*(?:\(\s*([<>=]+)\s*([^)]+?)\s*\))?')
    def rel(s):
        r=[]
        for g in s.split(','):
            alt=[]
            for a in g.split('|'):
                m=rx.match(a.strip())
                if not m: continue
                e={"name":m[1]}
                if m[2]: e["arch"]=m[2]
                if m[3]: e["op"]=m[3]; e["version"]=m[4]
                alt.append(e)
            if alt: r.append({"any":alt})
        return r
    rows={}
    for p in lzma.open(src,'rt').read().split('\n\n'):
        f={}
        for l in p.split('\n'):
            if l and l[0]!=' ' and ':' in l:
                a,b=l.split(':',1); f[a]=b.strip()
        if 'Package' not in f: continue
        d={"package":f['Package'],"version":f['Version'],"section":f.get('Section'),"maintainer":f.get('Maintainer'),"size":int(f['Size']),"sha256":f['SHA256'],"filename":f['Filename']}
        if 'Installed-Size' in f: d['installed']=int(f['Installed-Size'])
        for a,b in (('Depends','depends'),('Recommends','recommends'),('Provides','provides'),('Breaks','breaks')):
            if a in f: d[b]=rel(f[a])
        if 'Tag' in f: d['tags']=[t.strip() for t in f['Tag'].split(',') if t.strip()]
        rows[f['Package']]=d
    w(sorted(rows.items()))
