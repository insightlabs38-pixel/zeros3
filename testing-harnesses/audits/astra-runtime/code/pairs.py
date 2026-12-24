"""Compare each occurrence to the same occurrence of the control in a mirrored order.
Do not remove outliers. Counts are descriptive, not independent significance tests."""
from collections import defaultdict
import sys

control=sys.argv[1]
cells=defaultdict(lambda:defaultdict(list))
for file in sys.argv[2:]:
    with open(file) as stream:
        arm=None
        for line in stream:
            if line.startswith("arm="):
                assert arm is None,(file,arm)
                arm=dict(k.split("=",1) for k in line.split())
                pending=[]
            if line.startswith("case="):
                assert arm is not None,file
                row=dict(k.split("=",1) for k in line.split())
                pending.append(row)
            if line.strip()=="PASS":
                assert arm is not None and pending,file
                for r in pending:
                    cells[arm["set"],r["case"]][arm["arm"]].append(r)
                arm=None
        assert arm is None,file

print("set case control trial n ctlMBs trialMBs rates cpuRatio first95Ratio p99Ratio allocRatio")
for k,byarm in sorted(cells.items()):
    ref=byarm[control]
    assert len(ref)>1,k
    for name,trial in sorted(byarm.items()):
        if name==control:continue
        assert len(ref)==len(trial),k
        def both(name):
            return ",".join(r["MBs"] for r in name)
        def ratio(field):
            return ",".join(f"{float(y[field])/float(x[field]):.3f}" for x,y in zip(ref,trial))
        print(*k,control,name,len(ref),both(ref),both(trial),*(ratio(field) for field in ("MBs","cpuUSop","first95","p99","heapBop")))
