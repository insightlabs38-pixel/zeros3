"""Aggregate healthy native scan/cache policy receipts; no policy admission by single run."""
import re,sys,collections
groups=collections.defaultdict(dict)
for line in open(sys.argv[1]):
 if 'remoteseed1161 kind=' not in line:continue
 row=dict(re.findall(r'(\w+)=(\S+)',line));key=(row.pop('kind'),int(row.pop('limit')));mode=int(row.pop('mode'))
 groups[key][mode]={k:int(v) for k,v in row.items()}
for (kind,limit),arms in sorted(groups.items()):
 if 0 not in arms:
  print(kind,limit,'missing baseline');continue
 base=arms[0]
 for mode,row in sorted(arms.items()):
  assert row['physical']==base['physical'] or abs(row['physical']-base['physical'])<=2048
  pressure=row['physical']/limit
  # Neither absence of a GET nor a hit count alone proves persistence; report both.
  total=row['verify_bytes']+row['hot_post_bytes']
  baseline=base['verify_bytes']+base['hot_post_bytes']
  print(kind,'limit',limit,'mode',mode,'pressure',round(pressure,3),
   'warm_gets',row['hot_warm_gets'],'warm_diskhits',row['hot_warm_diskhits'],
   'verify_gets',row['verify_gets'],'verify_bytes',row['verify_bytes'],
   'verify_disk_writes',row['verify_diskwrites'],'verify_evictions',row['verify_evictions'],
   'post_gets',row['hot_post_gets'],'post_bytes',row['hot_post_bytes'],'post_disk_hits',row['hot_post_diskhits'],
   'total_remote_bytes',total,'delta_total',total-baseline)
