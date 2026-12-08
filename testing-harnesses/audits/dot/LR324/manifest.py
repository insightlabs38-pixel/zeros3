import pathlib,sys,hashlib
src=pathlib.Path(sys.argv[1]).resolve()
dst=pathlib.Path(sys.argv[2])
lines=[]
for line in (src/'corp.tsv').read_text().splitlines():
    rid,name,n,sha=line.split('\t')
    b=(src/'roots'/rid).read_bytes()
    assert len(b)==int(n) and hashlib.sha256(b).hexdigest()==sha
    ver=0
    if name.endswith('@previous'): name=name[:-9]
    elif name.endswith('@new'): name=name[:-4];ver=1
    lines.append('\t'.join([name,str(ver),'native-source-root',n,sha,str(src/'roots'/rid)]))
dst.write_text('\n'.join(lines)+'\n')
