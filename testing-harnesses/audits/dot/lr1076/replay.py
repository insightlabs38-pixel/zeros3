"""Exact segmentation cost model with genuine metadata coordinates, no I/O timing."""
import json,sys,tempfile
from pathlib import Path
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/"ma4468"))
from materialize import main as build

def optimise(intervals):
    zero=intervals[0][0]
    iv=[(lo-zero,hi-zero) for lo,hi in intervals]
    assert all(x[1]==y[0] for x,y in zip(iv,iv[1:])), "metadata regions not contiguous in this fixture"
    total=iv[-1][1]
    probes={
        "filter":iv,
        "header":[(x,min(x+64,y)) for x,y in iv],
        "mixed":[*iv,*[(x,min(x+64,y)) for x,y in iv]],
    }
    points=sorted({0,total,*[v for r in iv for v in r],*[min(x+64,y) for x,y in iv]})
    assert len(points)<=128
    def fetch(parts,w):
        return sum(y-x for lo,hi in w for x,y in parts if x<hi and lo<y)
    rows=[]
    for width in (0,32768):
        cuts=([0,total] if width==0 else [*range(0,total,width),total])
        parts=list(zip(cuts,cuts[1:]))
        rows.append(dict(mode=f"fixed-{width}",parts=len(parts),results={k:fetch(parts,w) for k,w in probes.items()}))
    rows.append(dict(mode="filter-boundary",parts=len(iv),results={k:fetch(iv,w) for k,w in probes.items()}))
    for objective,w in probes.items():
        n=len(points)
        cost=[[0]*n for _ in range(n)]
        for i,x in enumerate(points):
            for j in range(i+1,n):
                y=points[j];cost[i][j]=(y-x)*sum(x<b and y>a for a,b in w)
        upper=min(64,n-1)
        best=[[float("inf")]*n for _ in range(upper+1)];prev=[[None]*n for _ in range(upper+1)]
        best[0][0]=0
        for p in range(1,upper+1):
            for j in range(p,n):
                score,hidden=min((best[p-1][i]+cost[i][j],i) for i in range(p-1,j))
                best[p][j]=score;prev[p][j]=hidden
        for b in (1,4,8,16,32,64):
            p=min(range(1,min(b,upper)+1),key=lambda p:best[p][n-1])
            k=n-1;segments=[]
            while p:
                i=prev[p][k]
                segments.append((points[i],points[k]));k=i;p-=1
            segments.reverse()
            assert k==0 and segments[0][0]==0 and segments[-1][1]==total
            encoded={z:fetch(segments,d) for z,d in probes.items()}
            assert encoded[objective]==min(best[p][-1] for p in range(1,min(b,upper)+1))
            rows.append(dict(mode="optimal",objective=objective,budget=b,parts=len(segments),results=encoded))
    return dict(gap=total,filters=len(iv),programs=rows)

def main(d):
    build(d)
    import duckdb
    db=duckdb.connect()
    for p in sorted(d.glob("*.parquet")):
        r=db.execute("SELECT bloom_filter_offset,bloom_filter_length FROM parquet_metadata(?) WHERE bloom_filter_length>0 ORDER BY bloom_filter_offset",[str(p)]).fetchall()
        assert len(r)==40
        print(json.dumps(dict(fixture=p.name,**optimise([(lo,lo+n) for lo,n in r]))))
    db.close()

if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="lr1076-metadata-") as d:main(Path(d))
