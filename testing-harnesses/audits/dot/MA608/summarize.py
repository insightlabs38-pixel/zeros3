import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1])
keys=['cpuNS','wallNS','allocB','allocs']
arms=('base','alias','direct','batch')
print('pin\tobjects\tchecks_per_mark\tmarks_per_arm\tmetric\tbase\talias\tdirect\tbatch\talias/base\tdirect/base\tdirect/alias\tbatch/base\tbatch/alias')
for pin in sorted(root.glob('pin-*')):
 raw={}
 for arm in arms:
  lines=(pin/(arm+'.log')).read_text()
  assert lines.count('\nPASS\n')==2
  raw[arm]=[{k:int(v) for k,v in re.findall(r'(\w+)=(\d+)',line)} for line in lines.splitlines() if 'MA599 objects=' in line]
 for n in (128,2048):
  rows={a:[v for v in vs if v['objects']==n] for a,vs in raw.items()}
  assert all(len(v)==16 and all(x['exactChecks']==n for x in v) for v in rows.values())
  for k in keys:
   b,a,d,c=(statistics.median(row[k] for row in rows[arm]) for arm in arms)
   print(f'{pin.name}\t{n}\t{n}\t16\t{k}\t{b:g}\t{a:g}\t{d:g}\t{c:g}\t{a/b:.4f}\t{d/b:.4f}\t{d/a:.4f}\t{c/b:.4f}\t{c/a:.4f}')
