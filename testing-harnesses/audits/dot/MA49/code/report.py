from pathlib import Path
import csv
def table(data):
    return {(r["case"],r["mode"]):r for r in csv.DictReader(Path("raw/"+data).open(),delimiter="\t")}
screen,codec,native=map(table,["screen.tsv","codec.tsv","native-summary.tsv"])
def n(d,c,m,f):return float(d[(c,m)][f])
def fields(d,c,b,field):
    return n(d,c,"stock",field),n(d,c,b,field)
def pct(a,b):
    return f"{100*(1-b/a):.1f}% lower" if b<a else f"{100*(b/a-1):.1f}% higher"
lines=[
"# MA49 exact multi-base construction and pricing",
"**PARTIAL: lower allocation, no native CPU win.** The selected patch keeps the same format, candidate selection, physical pricing and published bytes. The reference includes matcher workspace, per-target decoded membership and pin-price scratch, and one serial price compressor per planner pass. Conversion workspace and single-worker scheduling remain separate ablations.",
"",
"| Isolated scenario | Original → selected or ablated |",
"|---|---:|",
]
a,b=fields(screen,"Refine/authentic/384","refine","B/op")
c,d=fields(screen,"Refine/authentic/384","refine","allocs/op")
lines.append(f"| 384-authentic-literal refinement | {a:,.0f} → {b:,.0f} B/op, {c:,.0f} → {d:,.0f} allocations |")
a,b=fields(screen,"Price/N1024/Existingtrue","cost","B/op")
lines.append(f"| Eight prices with targets of 1,024 refs, already-pinned synthetic accounting | {a:,.0f} → {b:,.0f} B/op from membership alone |")
a,b=fields(screen,"Price/N4093/Existingfalse","combined","B/op")
lines.append(f"| Eight prices with unpinned 4,093-ref synthetic accounting extreme | {a/1e6:.2f} → {b/1e6:.2f} MB/op |")
a,b=fields(codec,"Best/authentic/Currentfalse","compressor","B/op")
lines.append(f"| Authentic recompressed candidate construction; compressor reuse alone | {a/1e6:.2f} → {b/1e6:.2f} MB/op |")
lines.extend(["","**Complete warm native planner, authentic snapshot bases and delta targets:**","","| Targets and pricing | Original → selected allocation | Median local wall time |","|---|---:|---:|"])
for k in (4,12):
    for current in (True,False):
        c=f"NativePlans/Targets{k}/Current{str(current).lower()}"
        v="current" if current else "recompressed"
        r,s=fields(native,c,"selected","B/op")
        t,u=fields(native,c,"selected","median_ns")
        lines.append(f"| {k}, {v} | {r/1e6:.2f} → {s/1e6:.2f} MB/op ({pct(r,s)}) | {t/1e6:.1f} → {u/1e6:.1f} ms |")
cpu=table("cpu-summary.tsv")
lines += ["", "**12-target process-CPU confirmation (3 × 4 iterations):**"]
for policy in ("false","true"):
    c="Targets12/Current"+policy
    x,y,z=[n(cpu,c,m,"cpu_ns")/1e6 for m in ("stock","compressor","selected")]
    label="recompressed" if policy=="false" else "current"
    lines.append(f"- {label}: {x:.1f} ms stock, {y:.1f} ms compressor-only, {z:.1f} ms selected. Process CPU excludes time the process was not scheduled; it is not end-user latency.")
lines += [
 "",
 "Exactness: three refinement families reconstructed independently; original and altered delta/blob/record and price receipts are identical, including repeated recompression at 1/3 workers. Dry and applied full plans, stored two-base records, current whole/range reads, and older retained snapshots all matched in the crossed loose/grouped × current/recompressed grid. Targeted lifecycle, reuse, refusal, reserve, windowed and race checks plus standalone build passed.",
 "",
 "These are allocation and local wall-time measurements, not a claim about peak RSS or fewer physical bytes. Recompressing now retains one reused flate workspace for the serial planner's lifetime. The CPU recheck still had higher medians in both complete-planner modes; declining to recommend the composition by default. The raw-policy compressor-only control also shifted despite returning nil, so the local timing cannot isolate a causal slowdown to the patch. No new path bypasses source feasibility checks, staged-capacity checks, proof, or metadata validation.",
]
Path("README.md").write_text("\n".join(lines)+"\n")
