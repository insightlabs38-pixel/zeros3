import pathlib,struct,sys,json,hashlib
p=pathlib.Path(sys.argv[1])/'theap-gap.fits';b=p.read_bytes()
assert hashlib.sha256(b).hexdigest()==next(q.split()[0] for q in pathlib.Path('studies/4178/out/source.sha256').read_text().splitlines() if q.endswith('theap-gap.fits'))
rows=[];heap=5760+8640
for i in range(500):
 n,off=struct.unpack_from('>ii',b,5760+i*12+4)
 assert n>=0 and off>=0 and off+4*n<=4984
 rows.append((n,off,hashlib.sha256(b[heap+off:heap+off+4*n]).hexdigest()))
assert max(off+4*n for n,off,h in rows)==4984
print(json.dumps(dict(rows=len(rows),gap=2640,heapOffset=8640,heapBytes=4984,logical=13624,paddedEnd=len(b),maxDescriptorEnd=4984,descriptorSHA=hashlib.sha256(json.dumps(rows,separators=(',',':')).encode()).hexdigest()),indent=2))
