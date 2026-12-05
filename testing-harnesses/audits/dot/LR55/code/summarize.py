import collections, csv, statistics,sys
def load(path):
    a={}
    for r in csv.DictReader(open(path),delimiter='\t'):
        a[tuple(r[k] for k in ('file','phase','group','workload','mode'))]=r
    return a
main=load(sys.argv[1])
if len(sys.argv)>2: main.update(load(sys.argv[2]))
opt=load(sys.argv[3]) if len(sys.argv)>3 else {}
def n(r,k):return float(r[k])
def st(r):return int(r['stored_B'])
def fmt(r):return f"{st(r)}/{n(r,'fetched_avg_B'):.0f}/{n(r,'reads_avg'):.2f}/{int(r['directory_B'])}"
def cold(files,g):
    for f in sorted(files):
        get=lambda mode:main.get((f,'full',g,'random-cold',mode))
        if get('zstd9') is None:continue
        p=[get(m) for m in ('paged8','paged32','paged128') if get(m)]
        base=min([get('zstd3'),get('zstd9')],key=st)
        yield f,base,p,get
files={k[0] for k in main}
print('Group64 columns: stored bytes / mean point fetched bytes / mean point ReadAt calls / directory-open bytes')
print('file\tbest-zstd\tshared\tpaged8\tpaged32\tpaged128\tfsst\tfsst-point\traw-point')
for f,z,p,get in cold(files,'64'):
    print(f,fmt(z),*(fmt(r) if r else '' for r in (get(m) for m in ['shared-dict','paged8','paged32','paged128','fsst','fsst-point','raw-point'])),sep='\t')
for g in ('16','64','256','1024'):
    compare=list(cold(files,g)); cells=len(compare)
    point_bytes=0;storage=0;both=0
    for f,z,p,get in compare:
        point_bytes+=bool(p and any(n(x,'fetched_avg_B')<n(z,'fetched_avg_B') for x in p))
        storage+=bool(p and min(map(st,p))<st(z))
        both+=bool(p and any(st(x)<st(z) and n(x,'fetched_avg_B')<n(z,'fetched_avg_B') for x in p))
    print(f'group {g}: {storage}/{cells} smaller, {point_bytes}/{cells} fewer resident-directory cold bytes, {both}/{cells} both (ignore extra calls)')
print('Dataset aggregate per family at group64:')
groups=collections.defaultdict(list)
for f,z,p,get in cold(files,'64'):
    tag=('wide-repeated' if f.startswith('arrow-') else 'long-header' if f.startswith('go-long') else
         'NYC' if f.startswith('nyc-') else 'mixed-native')
    groups[tag].append((z,p,get))
for f,rows in groups.items():
    print(f,len(rows),sum(st(z) for z,p,_ in rows),*[sum(st(p[i]) for z,p,_ in rows) for i in range(3)],sep='\t')
for mode in ('fsst','fsst-point'):
    for group in ('64','256'):
        rr=[(r,main[k]) for k,r in opt.items() if k[1:] == ('full',group,'random-cold',mode) and k in main]
        if not rr: continue
        print('opt vs native',mode,group,len(rr),sum(st(a) for a,b in rr),sum(st(b) for a,b in rr),
              sum(st(a)<st(b) for a,b in rr),sum(st(a)==st(b) for a,b in rr),
              round(statistics.median(n(a,'encode_ms')/max(n(b,'encode_ms'),.001) for a,b in rr),2))
        for a,b in rr:
            if any(s in a['file'] for s in ['256w','long-header','nyc-yellow','bss-2.0-LZ4']):
                print(' ',a['file'],st(b),st(a),b['encode_ms'],a['encode_ms'])
for g in ('64','256'):
    z=[]
    for f in files:
        get=lambda m:main.get((f,'heldout',g,'random-cold',m))
        a,b,c=get('zstd3'),get('zstd9'),get('trained-zstd3')
        if a and b and c: z.append((f,min(a,b,key=st),c))
    if z:
        print('trained',g,len(z),sum(st(c)<st(b)for f,b,c in z))
        for f,b,c in sorted(z):
            print(f,fmt(b),fmt(c),sep='\t')
