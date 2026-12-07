import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1])
keys=['cpuNS','wallNS','allocB','allocs']
print('pin\tobjects\tchecks_each\tmarks_arm\tmetric\tbase_median\talias_median\tnative_median\talias_over_base\tnative_over_base\tnative_over_alias')
for pin in sorted(root.glob('pin-*')):
 raw={}
 for arm in ('base','alias','native'):
  lines=(pin/(arm+'.log')).read_text()
  assert lines.count('\nPASS\n')==2
  raw[arm]=[{k:int(v) for k,v in re.findall(r'(\w+)=(\d+)',line)} for line in lines.splitlines() if 'MA599 objects=' in line]
 for n in (128,2048):
  rows={a:[v for v in vs if v['objects']==n] for a,vs in raw.items()}
  assert all(len(v)==16 and all(x['exactChecks']==n for x in v) for v in rows.values())
  for k in keys:
   b,a,c=(statistics.median(rows[arm][j][k] for j in range(16)) for arm in ('base','alias','native'))
   print(f'{pin.name}\t{n}\t{n}\t{n*16}\t{k}\t{b:g}\t{a:g}\t{c:g}\t{a/b:.4f}\t{c/b:.4f}\t{c/a:.4f}')
