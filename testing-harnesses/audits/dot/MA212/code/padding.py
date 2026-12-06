"""Counterfactual geometry only: no V4 bytes or files modified."""
import hashlib, pathlib, sys, json
path=pathlib.Path(sys.argv[1])
B=4096
def layout(p):
    raw=p.read_bytes()
    d={}
    for row in p.with_suffix(".tsv").read_text().splitlines():
        lane,off,n,h=row.split("\t")
        off,n=int(off),int(n)
        assert hashlib.sha256(raw[off:off+n]).hexdigest()==h
        d[lane,n,h]=off
    return raw,d
for trace in sorted(path.iterdir()):
    files=sorted(trace.glob("*.v4"))
    for a,b in zip(files,files[1:]):
        old,p=layout(a);new,q=layout(b)
        runs=[]
        for dst,src,n in sorted((off,p[k],k[1]) for k,off in q.items() if k in p):
            if runs and dst==runs[-1][0]+runs[-1][2] and src==runs[-1][1]+runs[-1][2]:
                d,s,v=runs[-1]
                runs[-1]=(d,s,v+n)
            else:runs.append((dst,src,n))
        pad=aligned=0
        for dst,src,n in runs:
            assert old[src:src+n]==new[dst:dst+n]
            extra=(src-dst-pad)%B
            aligned_bytes=max(0,(n-((-src)%B))//B*B)
            # Explicit decision not to pad tiny remnants with less cloneable data.
            if aligned_bytes<=extra:continue
            pad+=extra
            aligned+=aligned_bytes
        print(json.dumps(dict(trace=trace.name,to=b.stem,raw_B=len(new),simulated_padding_B=pad,
            simulated_aligned_B=aligned,data_runs=len(runs)),sort_keys=True))
