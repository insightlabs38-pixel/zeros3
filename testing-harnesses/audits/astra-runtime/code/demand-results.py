"""Within-process matched disjoint clients. Ignore only the declared warmup.
Every other adjacent pair flips order across the first and second halves.
The dormant readers never issue a fetch. Neither arm reads duplicate bytes."""
import sys
from pathlib import Path
print("source index first MBsNatural MBsForced rateRatio cpuRatio allocDelta bytesDelta packBopN packBopF p99Ratio")
for f in sys.argv[1:]:
    rows=[]
    for line in Path(f).read_text().splitlines():
        if line.startswith('probe='):
            a=dict(p.split('=') for p in line.split())
            assert a["buckets"]=='3'
        if line.startswith('case='):
            r=dict(p.split('=') for p in line.split())
            if a["probe"]!="warm":
                rows.append((a["probe"],r))
    assert len(rows)==8 and Path(f).read_text().splitlines().count('PASS')==1
    for i in range(0,8,2):
        pair=dict(rows[i:i+2])
        x,y=pair['natural'],pair['forced']
        assert x['case']==y['case'] and x['packBop']==y['packBop']
        ratio=lambda k: round(float(y[k])/float(x[k]),3)
        diff=lambda k:int(y[k])-int(x[k])
        print(Path(f).stem,i//2+1,rows[i][0],x['MBs'],y['MBs'],ratio('MBs'),ratio('cpuUSop'),diff('allocOp'),diff('heapBop'),x['packBop'],y['packBop'],ratio('p99'))
