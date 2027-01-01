"""Distinguish advisory success from actual guest page residency."""
from pathlib import Path
import sys
print("file mode n presentBeforeMinMax presentAfterMinMax pages diskRnonzero minMaxBytes hitBytesMinMax")
for p in sys.argv[1:]:
    a={}
    lines=Path(p).read_text().splitlines()
    assert lines.count("PASS")==1 and lines[-1].startswith("probe=after")
    for line in lines:
        v=dict(x.split("=",1) for x in line.split() if "=" in x)
        if line.startswith("pages="):
            k=int(v["mode"]),int(v["order"])
            r=a.setdefault(k,{})
            assert v["pages"] not in r
            r[v["pages"]]=int(v["present"])
            assert r.setdefault("pages",int(v["total"]))==int(v["total"])
        if line.startswith("order="):
            k=int(v["mode"]),int(v["order"])
            first=int(v["step"])==0
        if line.startswith("mechanism "):
            assert int(v["keptGap"])==0
            if first:
                assert int(v["streams"])==int(k[0]!=0)
                assert (int(v["hitB"])>0)==(k[0]==2)
                a[k]["hits"]=int(v["hitB"])
        if line.startswith("case=") and first:
            a[k]["reads"]=int(v["diskR"])
    assert len(a)==32
    for m in range(4):
        def vals(col):
            return [a[m,i][col] for i in range(8)]
        def span(col):
            return f"{min(vals(col))}-{max(vals(col))}"
        assert len(set(vals("pages")))==1
        print(Path(p).stem,m,8,span("before"),span("after"),vals("pages")[0],sum(x>0 for x in vals("reads")),span("reads"),span("hits"))
