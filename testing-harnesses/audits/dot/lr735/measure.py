import csv, hashlib, pathlib, struct, sys
def rounded(n):return (n+4095)//4096*4096
def read(p):
    b=pathlib.Path(p).read_bytes()
    assert len(b)%36==0
    return [b[i:i+36] for i in range(0,len(b),36)]
def leaves(rows,mode):
    if mode!="anchor":
        n=int(mode)
        return [rows[i:i+n] for i in range(0,len(rows),n)]
    a=[]
    k=0
    for i,r in enumerate(rows):
        n=i-k+1
        if n==1024 or (n>=128 and r[0]==0):
            a.append(rows[k:i+1]);k=i+1
    if k<len(rows):a.append(rows[k:])
    return a
def add(rows,mode,objects):
    a=leaves(rows,mode)
    idx=[]
    for z in a:
        b=struct.pack("<4sI",b"ZPTL",len(z))+b"".join(z)
        h=hashlib.sha256(b).digest()
        objects[h]=b;idx.append(h)
    root=struct.pack("<4sI",b"ZPTI",len(rows))+b"".join(idx)
    objects[hashlib.sha256(root).digest()]=root
    assert b"".join(objects[h][8:] for h in idx)==b"".join(rows)
w=csv.writer(sys.stdout,lineterminator="\n")
w.writerow(("family","mode","scheme","prior_rows","next_rows","distinct_shared","first_extent","pair_extent","pair_files"))
for family,files in (("curl",("curl-8.23.0","curl-8.24.0")),("cmake",("cmake-4.3.5","cmake-4.3.6"))):
    for mode in ("plain","gzip"):
        p,q=[read(f"tmp/{x}-{mode}.refs") for x in files]
        for scheme in ("1024","256","anchor"):
            objects={}
            add(p,scheme,objects)
            first=sum(rounded(len(v)) for v in objects.values())
            add(q,scheme,objects)
            w.writerow((family,mode,scheme,len(p),len(q),len(set(p)&set(q)),first,sum(rounded(len(v)) for v in objects.values()),len(objects)))
