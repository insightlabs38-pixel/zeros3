#!/usr/bin/env python3
"""Summarize already-completed exact peer comparisons, not qualification."""
import argparse
from collections import defaultdict
from pathlib import Path
import re
from statistics import median

rules={
    "ma4888":dict(marker="MA4888", group="size", arms=(0,1,2), comparators=(0,2),
                 labels={1:"digit count"}, rounds=6, lanes=("owner-focus","owner-race")),
    "ma4890":dict(marker="MA4890", group="n", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"direct envelope",2:"coalesced envelope"}, rounds=4, lanes=("owner-focus","owner-race")),
    "ma4892":dict(marker="MA4884", group="work_clients", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"compact capture",2:"compact presized capture"}, rounds=3, lanes=("owner-focus","owner-race")),
    "ma4902":dict(marker="MA4902", group="n", arms=(0,1,2), comparators=(0,2),
                 labels={1:"typed-header sizing"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4908":dict(marker="MA4908", group="condition", arms=(0,1,2), comparators=(0,2),
                 labels={1:"guarded typed-header sizing"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4912":dict(marker="MA4912", group="scope", arms=(0,1,2,3,4), comparators=(0,4),
                 labels={1:"stream current views",2:"stream history views",3:"both streamed views"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4904":dict(marker="MA4904", group="n", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"IndexAny case check",2:"scalar case check"}, rounds=4, lanes=("owner-focus","owner-race")),
    "ma4914":dict(marker="MA4914", group="scope", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"stream decoded history",2:"count folded values"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4916":dict(marker="MA4916", group="layout", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"two workers",2:"four workers"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4918":dict(marker="MA4918", group="versions", arms=(0,1,2), comparators=(0,2),
                 labels={1:"grouped history"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4920":dict(marker="MA4920", group="condition", arms=(0,1,2), comparators=(0,2),
                 labels={1:"grow only on insertion"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4924":dict(marker="MA4924", group="n", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"signals per submission",2:"signals only for waiters"}, rounds=4, lanes=("owner-focus","owner-race")),
    "ma4926":dict(marker="MA4926", group="count", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"shared typed decoder",2:"shared totals decoder"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4928":dict(marker="MA4928", group="n", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"signals per submission",2:"signals only for waiters"}, rounds=4, lanes=("owner-focus","owner-race")),
    "ma4930":dict(marker="MA4930", group="count", arms=(0,1,2,3,4,5,6), comparators=(0,6),
                 labels={1:"per-entry typed",2:"pointer-loop typed",3:"stack-loop typed",4:"pointer-loop totals",5:"stack-loop totals"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4936":dict(marker="MA4936", group="scope", arms=(0,1,2,3,4), comparators=(0,4),
                 labels={1:"stream decoded history",2:"root reader totals",3:"root reader projected totals"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4938":dict(marker="MA4938", group="count", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"shared root callback",2:"shared totals"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4942":dict(marker="MA4942", group="count", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"shared validator callback",2:"shared totals"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4944":dict(marker="MA4944", group="shape", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"direct sized callback",2:"direct totals callback"}, rounds=5, lanes=("owner-focus","owner-race")),
    "ma4948":dict(marker="MA4948", group="rows", arms=(0,1,2), comparators=(0,2),
                 labels={1:"sized checkpoint validator"}, rounds=6, lanes=("owner-focus","owner-race")),
    "lr1188":dict(marker="LR1188", group="rate", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"raw unknown length",2:"gzip automatic decode"}, rounds=4, lanes=("probe",)),
    "lr1190":dict(marker="LR1190", group="rate", arms=(0,1,2,3), comparators=(0,3),
                 labels={1:"raw unknown length",2:"gzip automatic decode"}, rounds=4, lanes=("probe",)),
    "lr1194":dict(marker="LR1194", group="rate", arms=(0,1,2,3,4), comparators=(0,4),
                 labels={1:"raw unknown length",2:"pooled gzip",3:"retained gzip"}, rounds=4, lanes=("probe",)),
}
p=argparse.ArgumentParser(description=__doc__)
p.add_argument("stage",choices=rules)
p.add_argument("--root",type=Path,default=Path("."))
args=p.parse_args()
cfg=rules[args.stage]
root=args.root/args.stage
assert (root/"run.exit").read_text().strip()=="0"
label="exact scan" if args.stage in {"ma4912","ma4914","ma4916","ma4918","ma4920","ma4926","ma4930","ma4936","ma4938","ma4942","ma4944","ma4948"} else "signed"
print(f"# {args.stage.upper()}: paired {label} measurements")
print()
print("Printed medians are process totals on this fixture. Each win beats both")
print("rotating controls for the same round. The table is not a production SLA.")
print()
print("| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |")
print("|---|---:|---|---:|---:|---:|---:|---:|---:|---|")

def metric_median(xs,n,k):
    if all(k in x for x in xs):
        return f"{median(x[k] for x in xs)/n:,.3f}" if n!=1 else f"{median(x[k] for x in xs):,.0f}"
    assert not any(k in x for x in xs), k
    return "n/a"

for lane in cfg["lanes"]:
    text=(root/"raw"/f"{lane}.log").read_text()
    assert text.count("\nPASS\n")==1
    if args.stage=="ma4892":
        # The checked capture test retained MA4884 as its data-line label.
        assert "--- PASS: TestMA4892CompactNativeCapture" in text
    groups=defaultdict(dict)
    for l in text.splitlines():
        if cfg["marker"]+" "+("work" if cfg["group"]=="work_clients" else cfg["group"])+"=" not in l:
            continue
        v={k:int(x) for k,x in re.findall(r"([a-z][a-z_0-9]*)=(-?\d+)",l)}
        z=10*v["work"]+v["clients"] if cfg["group"]=="work_clients" else v[cfg["group"]]; key=v["r"],v["arm"]
        assert key not in groups[z]
        groups[z][key]=v
    assert len(groups)>=(1 if args.stage in {"ma4902","ma4904","ma4948"} else 2)
    for group,values in sorted(groups.items()):
        count=cfg["rounds"]
        assert set(values)=={(r,a) for r in range(count) for a in cfg["arms"]}
        for arm,label in [(None,"compact + append sizing" if args.stage=="ma4888" else "typed capture controls" if args.stage=="ma4892" else "buffered controls" if args.stage.startswith("lr") else "stock controls"),*cfg["labels"].items()]:
            compare=cfg["comparators"]
            xs=[values[r,a] for r in range(count) for a in (compare if arm is None else (arm,))]
            wins=" / ".join(f"{sum(values[r,arm][k]<min(values[r,a][k] for a in compare) for r in range(count))}/{count}" for k in ("alloc","cpu_ns","ns")) if arm is not None else "controls"
            table=[metric_median(xs,1,"writes"),metric_median(xs,1,"bytes"),
                   metric_median(xs,1e6,"alloc"),metric_median(xs,1e6,"live"),metric_median(xs,1e6,"cpu_ns"),metric_median(xs,1e6,"ns")]
            shown=f"work {group//10}, {group%10} clients" if cfg["group"]=="work_clients" else f"{group:,}"
            print(f"| {lane} | {shown} | {label} | {' | '.join(table)} | {wins} |")
