"""Same-process adjacent triples. CPU includes HTTP, copying and contention.
The cost residual is total CPU divided by successful pack expansions, not
a measured codec rate. The decomposition is multiplicative per block.
Report raw extrema, directional counts and block-deletion sensitivity.
Neither six blocks nor a process-wide guest counter identifies host effects."""
from collections import defaultdict
from statistics import median
from pathlib import Path
import sys

for path in sys.argv[1:]:
    cells=defaultdict(list)
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('turn='):r=v
        if line.startswith(('work ','periods=','cohort=')):r.update(v)
        if line.startswith('case='):
            assert v['case']==r['spec']==r['cohort']
            n=int(v['case'].split('/')[-1])
            cpu=float(v['cpuUSop'])*n
            wall=float(v['wallMS'])*1000
            decoded=int(r['expanded'])
            assert decoded>0 and cpu>0 and wall>0
            rows=cells[r['spec']]
            assert int(r['turn'])==len(rows)
            rows.append((int(r['mode']),dict(cpu=cpu,wall=wall,p99=float(v['p99']),calls=float(v['preads']),
                packed=float(v['packBop']),expanded=decoded,cpuPerMiB=cpu*2**20/decoded,
                cores=cpu/wall,throttleUS=int(r['throttledUS']),charged=int(r['charged']))))
    print(group,'spec modes metric median min max below1 deleteOneMin deleteOneMax all')
    for spec,rows in cells.items():
        assert len(rows)==21
        blocks=[dict(rows[j:j+3]) for j in range(3,21,3)]
        assert all(sorted(b)==[0,1,2] for b in blocks)
        for a,b in [(1,0),(2,1),(2,0)]:
            for metric in blocks[0][0]:
                if not all(t[b][metric] for t in blocks):continue
                ratios=[t[a][metric]/t[b][metric] for t in blocks]
                loo=[median(ratios[:i]+ratios[i+1:]) for i in range(len(ratios))]
                print(group,spec,f'{a}/{b}',metric,*(round(x,3) for x in
                  [median(ratios),min(ratios),max(ratios),sum(x<1 for x in ratios),min(loo),max(loo),*ratios]))
