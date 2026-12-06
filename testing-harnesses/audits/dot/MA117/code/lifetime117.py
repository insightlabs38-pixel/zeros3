"""Compare production lifetime traces and restore receipts across variants."""
import csv
from pathlib import Path
import sys

w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("lane","fixture","groups","peak_row_indexes","peak_row_arrays_B",
            "post_eviction_indexes","post_eviction_arrays_B","meta_sha256","components_sha256"))
base=None
for f in map(Path,sys.argv[1:]):
    text=f.read_text()
    assert text.splitlines()[-1]=="PASS",f
    proof={}
    for l in text.splitlines():
        if ": life117" not in l: continue
        a=l.split(": life117",1)[1].replace(chr(92)+"t","\t").strip().split("\t")
        assert len(a)==8 and a[0] not in proof
        proof[a[0]]=tuple(a[1:2]+a[-2:])
        if f.stem == "one-life":
            assert int(a[2]) <= 1 and int(a[4]) <= 1,(f,a[:6])
        elif f.stem != "stock-life":
            assert a[4:6]==["0","0"],(f,a[:6])
        w.writerow((f.stem,*a))
    if base is None:
        base=proof
    else:
        assert proof==base,(f,proof,base)
