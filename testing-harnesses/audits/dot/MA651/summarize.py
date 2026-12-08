import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1]); groups={}
print('pin\tarm\tcold\thot\trefs\tpending\tvisits\tpacks\tgets_last\tbytes_last\tschedule_ns\twhole_ns')
for p in sorted(root.glob('pin-*/*.log')):
 assert p.read_text().splitlines()[-1]=='PASS',p
 for l in p.read_text().splitlines():
  m=re.search(r'MA651 cold=(\d+) hot=(\d+) refs=(\d+) pending=(\d+) visits=(\d+) packs=(\d+) GETs=(\d+) remoteBytes=(\d+) scheduleNS=\[([\d ]+)\] checkNS=\[([\d ]+)\] exact=true',l)
  if not m:continue
  cold,hot,refs,pending,visits,packs,gets,rem=map(int,m.groups()[:8])
  assert visits==(pending if p.stem=='filtered' else refs)
  groups.setdefault((cold,hot),[]).append((refs,pending,packs))
  med=lambda v:int(statistics.median(map(int,v.split())))
  print(p.parent.name,p.stem,cold,hot,refs,pending,visits,packs,gets,rem,*(med(v) for v in m.groups()[8:]),sep='\t')
assert len(groups)==6 and all(len(g)==6 and len(set(g))==1 for g in groups.values()),groups
