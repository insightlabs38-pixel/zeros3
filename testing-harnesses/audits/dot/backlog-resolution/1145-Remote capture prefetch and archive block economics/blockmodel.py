"""Offline archive compressed-block cache model, distinct from digest fetch model."""
import collections,re,sys
groups=collections.defaultdict(list)
for l in open(sys.argv[1]):
 m=re.search(r'capture1144 trace=(\S+) order=(\d+) sum=([0-9a-f]{64}) bytes=(\d+) block=(\d+) stored=(\d+) raw=(\d+)',l)
 if m:
  q,i,k,n,b,stored,raw=m.groups()
  groups[q].append((int(i),int(b),int(stored),int(raw)))
assert groups
for q,rows in groups.items():
 rows.sort()
 blocks={}
 for _,b,s,r in rows:
  assert b not in blocks or blocks[b]==(s,r)
  blocks[b]=(s,r)
 unique=sum(s for s,r in blocks.values())
 for cap in (1,4,12,32):
  lru=collections.OrderedDict();stored=miss=peak=resident=0
  for _,b,s,r in rows:
   if b in lru:lru.move_to_end(b);continue
   miss+=1;stored+=s
   if len(lru)>=cap:
    _,old=lru.popitem(last=False);resident-=old
   lru[b]=r;resident+=r;peak=max(peak,resident)
  print(q,'blocks',len(blocks),'unique_stored',unique,'capacity_blocks',cap,'reads',miss,'stored',stored,'peak_raw',peak,'amp',round(stored/unique,4) if unique else 0)
