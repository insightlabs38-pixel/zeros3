import collections,re,pathlib,statistics,sys
root=pathlib.Path(sys.argv[1]); proof=collections.defaultdict(set)
print('pin\tarm\tcase\tpack_bytes\trecords\tcompressed\tmedian_ns\tmedian_bytes\tmedian_allocs')
for p in sorted(root.glob('pin-*/*.log')):
 assert p.read_text().splitlines()[-1]=='PASS',p
 cases=collections.defaultdict(list)
 for m in re.finditer(r'MA653 case=([a-z-]+) option=(\d+) packBytes=(\d+) records=(\d+) coded=(\d+) digest=([0-9a-f]+) ns=(\d+) bytes=(\d+) allocs=(\d+) exact=true',p.read_text()):
  k,mode,bytes_,n,c,d,*row=m.groups()
  proof[k].add((bytes_,n,c,d));cases[(k,bytes_,n,c)].append(tuple(map(int,row)))
  assert int(mode)=={'base':0,'alias':0,'reader':1,'records':2,'both':3}[p.stem]
 assert len(cases)==5
 for k,x in sorted(cases.items()):
  assert len(x)==14
  print(p.parent.name,p.stem,*k,*(int(statistics.median(c)) for c in zip(*x)),sep='\t')
assert len(proof)==5 and all(len(v)==1 for v in proof.values())
