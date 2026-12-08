import re,sys,pathlib,collections,statistics as st
root=pathlib.Path(sys.argv[1]); rows=collections.defaultdict(list)
print('pin\tarm\tfamily\tshape\tpacks\tns\tbytes\tobjects')
for p in sorted(root.glob('pin-*/*.log')):
 for l in p.read_text().splitlines():
  m=re.search(r'MA646 family=(\w+) shape=(\w+) packs=(\d+) cohort=([0-9a-f]+) report=([0-9a-f]+) ns=\[([\d ]+)\] bytes=\[([\d ]+)\] objects=\[([\d ]+)\] exact=true',l)
  if m is None: continue
  fam,shape,n,c,r,*rest=m.groups(); times,by,alloc=[int(st.median(map(int,x.split()))) for x in rest]
  rows[(fam,shape)].append((p.parent.name,p.stem,n,c,r,times,by,alloc))
for (fam,shape),vals in sorted(rows.items()):
 assert len(vals)==8,(fam,shape)
 # Across native shared seeds; receipts must be independent of process.
 assert len({(n,c,r) for _,_,n,c,r,*_ in vals})==1,(fam,shape)
 for pin,arm,n,c,r,*out in vals:
  print(pin,arm,fam,shape,n,*out,sep='\t')
assert len(rows)==6
