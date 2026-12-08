from pathlib import Path
import sys
root=Path(sys.argv[1])
print('cpu\tfamily\tarm\twhole_saving_pct\tcold_logical_share_pct\tactual_store_bytes\tbytes_written\twrites_per_saved_byte\tfull_p95_ratio\trange_p95_ratio\tapply_wall_ns')
for pin in sorted(root.glob('pin-*.log')):
 groups={}
 s=pin.read_text();assert s.strip().endswith('PASS'),pin
 for line in s.splitlines():
  if 'LR306 family=' not in line:continue
  r=dict(z.split('=',1) for z in line.split('LR306 ',1)[1].split())
  assert r.pop('exact')=='true'
  f,a=r.pop('family'),r.pop('arm')
  groups.setdefault(f,{})[a]={k:int(v) for k,v in r.items()}
 for f,arms in sorted(groups.items()):
  assert set(arms)=={'raw','selective-cold','cold-reference'},(pin,f)
  assert len({x['rawB'] for x in arms.values()})==1
  raw=arms['raw']
  for a,d in sorted(arms.items()):
   saved=raw['actualB']-d['actualB']
   total=d['hotLogical']+d['coldLogical']
   cold=100*d['coldLogical']/total if total else 0
   print(pin.stem,f,a,f'{100*saved/raw["actualB"]:.3f}',f'{cold:.3f}',d['actualB'],d['writtenB'],f'{d["writtenB"]/saved:.2f}' if saved>0 else '-',f'{d["fullP95NS"]/raw["fullP95NS"]:.3f}',f'{d["rangeP95NS"]/raw["rangeP95NS"]:.3f}',d['applyNS'],sep='\t')
