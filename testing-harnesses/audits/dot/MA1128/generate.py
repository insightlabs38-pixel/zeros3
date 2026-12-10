from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent;r=p.parent
src=r/'recovery-df67/src/zeros3.go'
target=p/'src/zeros3.go';target.write_bytes(src.read_bytes())
chain=['ma1085/typed-parquet-replay.patch','ma1103/compact-cache-after-ma1085.patch',
       'ma1116/projected-cache-after-ma1103.patch','ma1117/parquet-wrapper-charge-after-ma1116.patch',
       'ma1125/mixed-wrapper-and-sst-after-ma1117.patch']
for q in chain:
    raw=(r/q).read_text()
    hunks=re.split(r'(?m)(?=^@@ )',raw)
    keep=[h for h in hunks[1:] if 'rgProducerSource' not in h]
    assert len(keep)+1==len(hunks[1:]), (q,len(keep),len(hunks))
    run(['patch','--batch','--fuzz=0','-p1','-d',str(target.parent)],input=hunks[0]+''.join(keep),text=True,check=True)
s=target.read_text()
for name,cond,guard in [
 ('repSCParquetRangePlan','cache != nil && !c.env.noVerify','ma1128Mode.Load()&1 != 0'),
 ('repSCSSTReadPlan','cache != nil && !c.env.noVerify','ma1128Mode.Load()&1 != 0'),
 ('repCachedObjectCharge','(rep.Kind != repKindParquet && rep.Kind != repKindSST)', 'ma1128Mode.Load()&2 == 0'),
]:
    a=s.index('func '+name+'(');b=s.index('\n}',a)+2
    q=s[a:b]
    assert q.count(cond)==1, (name,q)
    join=f'{guard} || {cond}' if name=='repCachedObjectCharge' else f'{cond} && {guard}'
    s=s[:a]+q.replace(cond,join,1)+s[b:]
for name,guard,counter in [
 ('func repSCParquetRangePlan(', 'if hit, ok := cache.getDerived(c.ID).(*repPQRecipe); ok && hit.projectedRows != nil {', 'ma1128PQHits'),
 ('func repSCSSTReadPlan(', 'if r, ok := cache.getDerived(c.ID).(*repSSRecipe); ok {', 'ma1128SSTHits'),
 ('func (c *repReadCache) getRoot(', 'if e, ok := c.roots[uuid]; ok && e.sig == sig {', 'ma1128RootHits'),
]:
    a=s.index(name);b=s.index('\n}',a)+2;t=s[a:b]
    assert t.count(guard)==1, (name,t[:400])
    s=s[:a]+t.replace(guard,guard+'\n'+counter+'.Add(1)',1)+s[b:]
target.write_text(s)
