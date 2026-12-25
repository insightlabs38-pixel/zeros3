"""Controlled official-writer holdout from Prometheus's own public 20k series label benchmark."""
import json,sys,hashlib
from pathlib import Path
src=Path(sys.argv[1]);out=Path(sys.argv[2])
original=src.read_bytes();assert hashlib.sha256(original).hexdigest()=="87d2636962fe2b4de398ef920f737151876502cca8110be788d642560cbbd7c4"
rows=[json.loads(b) for b in original.splitlines()];assert len(rows)==20000
with out.open("w",encoding="utf-8",newline="\n") as f:
    for i,row in enumerate(rows):
        name=row["__name__"]
        labels=",".join(k+"="+json.dumps(v,ensure_ascii=False) for k,v in sorted(row.items()) if k!="__name__")
        # Controlled values/times, original benchmark label sets unchanged.
        for step in range(2):
            f.write(f"{name}{{{labels}}} {(i%997)+step/2} {1700000000+step*30}\n")
    f.write("# EOF\n")
print("series",len(rows),"samples",2*len(rows),"openmetrics_bytes",out.stat().st_size,"sha",hashlib.sha256(out.read_bytes()).hexdigest())
