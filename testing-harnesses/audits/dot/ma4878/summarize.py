"""Summarize only two successful, separately pinned lanes."""
from pathlib import Path
from statistics import median
import re,sys

root=Path(sys.argv[1] if len(sys.argv)>1 else "ma4878")
assert (root/"run.exit").read_text().strip()=="0"
print("""# MA4878: independent signed descriptor holdout

Real ext4, DF123/124 exact source, Go 1.27.0. Stock controls write a
buffered known-length response. The selected candidate writes the same
bytes from the verified compact manifest. A different input block yielded
3,073 and 12,289 references for 192 and 768 MiB objects. Real signed
TLS HTTP/2, per-response activation counts, escaped metadata, early closes,
and byte-exact subsequent reads held in both lanes.

Process medians combine both buffered arms. Allocation covers server plus
client, not peak heap. Wins are against both controls in the same round.

| Lane | Input MiB | Clients | Metric | Buffered | Compact | Wins |
|---|---:|---:|---|---:|---:|---:|""")
for lane in ("focus","race"):
 log=(root/"raw"/f"owner-{lane}.log").read_text()
 assert "--- PASS: TestMA4878CompactDescribeContention" in log
 pat=r"MA4878 size=(\d+) clients=(\d+) r=(\d+) arm=(\d+) alloc=(\d+) cpu_ns=(\d+) ns=(\d+)"
 d={}
 for record in re.finditer(pat,log):
    size,clients,r,k,*xs=map(int,record.groups())
    assert (size,clients,r,k) not in d
    d[size,clients,r,k]=xs
 assert len(d)==36
 for size in (192,768):
  for clients in (1,4):
   x={(r,k):d[size<<20,clients,r,k] for r in range(3) for k in range(3)}
   for j,name in enumerate(("Allocated MB","Process CPU ms","Wall ms")):
    b=median(x[r,k][j] for r in range(3) for k in (0,2))
    c=median(x[r,1][j] for r in range(3))
    w=sum(x[r,1][j]<min(x[r,k][j] for k in (0,2)) for r in range(3))
    print(f"| {lane} | {size} | {clients} | {name} | {b/1e6:.3f} | {c/1e6:.3f} | {w}/3 |")
print("\nNarrow candidate only. No extrapolation to retained or closure responses,\nremote latency, peak RSS, or deployment by default.")
