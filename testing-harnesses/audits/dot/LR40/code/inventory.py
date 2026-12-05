import csv,hashlib,sys,collections
from pathlib import Path
root=Path(sys.argv[1])
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(["family","kind","files","encoded_bytes","allocated_bytes","max_frame","ge_4k","ge_16k","warm_hits","warm_unique","cold_index_hash","event_trace_hash"])
for d in sorted(root.iterdir()):
 x=list(csv.DictReader((d/"cold.tsv").open(),delimiter="\t"))
 events=[r for r in csv.DictReader((d/"trace.tsv").open(),delimiter="\t") if r["phase"]=="warm" and r["op"]=="hit"]
 emit=lambda f:hashlib.sha256((d/f).read_bytes()).hexdigest()
 for kind in ["all"]+sorted({r["kind"] for r in x}):
    data=[r for r in x if kind=="all" or r["kind"]==kind]
    counts=[int(r["frame_bytes"]) for r in data]
    read=[r for r in events if kind=="all" or r["kind"]==kind]
    out.writerow([d.name,kind if kind=="all" else chr(int(kind)),len(data),sum(counts),sum(int(a["alloc_bytes"]) for a in data),max(counts),sum(b>=4096 for b in counts),sum(b>=16384 for b in counts),len(read),len({r["key"] for r in read}),emit("cold.tsv"),emit("trace.tsv")])
