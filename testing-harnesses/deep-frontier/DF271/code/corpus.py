# Makes NDJSON of the downloads: a line is the document's own bytes, with the line breaks between its tokens left out (a JSON text has none inside).
import sys,json,zipfile,gzip,collections
src,out=sys.argv[1:3]
n=b=ml=0; seen=set(); dup=0; lens=[]; kinds=collections.Counter(); aff=collections.Counter(); ver=collections.Counter()
def docs():
    if src.endswith('.zip'):
        z=zipfile.ZipFile(src)
        for i in sorted(z.infolist(),key=lambda i:i.filename):
            if not i.is_dir() and '/' not in i.filename and i.filename.endswith('.json'): yield z.read(i)
    else:
        with gzip.open(src) as f:
            for l in f: yield l
with open(out,'wb') as o:
    for raw in docs():
        l=b''.join(x.strip() for x in raw.split(b'\n'))
        d=json.loads(l)
        assert d==json.loads(raw)
        if d['id'] in seen: dup+=1; continue
        seen.add(d['id']); o.write(l+b'\n'); n+=1; b+=len(l); lens.append(len(l)); ml=max(ml,len(l))
        if 'affected' in d:
            aff[len(d['affected'])]+=1
            for a in d['affected'] or []: ver[min(len(a.get('versions') or []),1000)//50*50]+=1
        kinds[d.get('type') or d['id'].split('-')[0]]+=1
lens.sort()
print(src.split('/')[-1],'docs',n,'bytes',b,'max',ml,'p50',lens[n//2],'p99',lens[n*99//100],'dup',dup)
print(kinds.most_common(12)); print('affected/doc',aff.most_common(8),max(aff) if aff else ''); print('versions/affected',sorted(ver.items())[:25])
