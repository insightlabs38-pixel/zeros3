import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1]); results={}
print('pin\tarm\tdisk_bytes\tverify_ns\tverify_gets\tverify_remote_bytes\tdisk_writes\tdisk_evicts\twarm_ns\twarm_gets\twarm_remote_bytes\twarm_disk_hits')
for p in sorted(root.glob('pin-*/*.log')):
 assert p.read_text().splitlines()[-1]=='PASS',p
 rows={}
 for l in p.read_text().splitlines():
  m=re.search(r'LR318 disk=(\d+) bypass=(true|false) proofNS=(\d+) proofGET=(\d+) proofBytes=(\d+) writes=(\d+) evicts=(\d+) warmNS=(\d+) warmGET=(\d+) warmBytes=(\d+) hits=(\d+) exact=true',l)
  if not m:continue
  k,b,*measure=m.groups()
  assert (b=='true')==(p.stem=='bypass')
  rows.setdefault(int(k),[]).append(tuple(map(int,measure)))
 assert sorted(rows)==[4<<20,16<<20,96<<20]
 for n,rs in sorted(rows.items()):
  assert len(rs)==2
  print(p.parent.name,p.stem,n,*(int(statistics.median(c)) for c in zip(*rs)),sep='\t')
