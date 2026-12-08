import collections,pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1]);seen=collections.defaultdict(set)
print('pin\tarm\tpacks\tphase\tremote_bytes\tGET\tmedian_allocated\tmedian_allocs\tmedian_ns\tmedian_end_heap')
for f in sorted(root.glob('pin-*/*.log')):
 assert f.read_text().splitlines()[-1]=='PASS',f
 for n in (8,24,64):
  rows=[]
  for r in re.findall(fr'MA654 packs={n} bytes=(\d+) GET=(\d+) reuse=(true|false) allocated=(\d+) objects=(\d+) ns=(\d+) inuse=(\d+) exact=true',f.read_text()):
   traffic,gets,active,*x=r
   assert int(gets)==n and (active=='true')==(f.stem=='reuse')
   rows.append(list(map(int,x)));seen[n].add((traffic,gets))
  assert len(rows)==10 and len(seen[n])==1
  cold=[rows[0],rows[5]]
  warm=rows[1:5]+rows[6:10]
  for phase,rs in [('cold',cold),('rewarm',warm)]:
   print(f.parent.name,f.stem,n,phase,*next(iter(seen[n])),*(int(statistics.median(c)) for c in zip(*rs)),sep='\t')
assert len(seen)==3
