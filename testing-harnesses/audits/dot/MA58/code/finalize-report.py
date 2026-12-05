import csv
from pathlib import Path
with Path("raw/blob-pairs.tsv").open() as f:
    rows=list(csv.DictReader(f,delimiter="\t"))
r=next(x for x in rows if x["case"]=="Blob" and x["mode"]=="blob")
sa,ca=[float(r[k])/1e6 for k in ("stock_B","variant_B")]
sn,cn=[float(r[k])/1e6 for k in ("stock_ns","variant_ns")]
effect=f"Real 2 MiB envelope assembly: {sa:.2f} to {ca:.2f} MB allocated and {sn:.2f} to {cn:.2f} ms; all hint cases exact"
p=Path("raw/admissions.tsv")
text=p.read_text().replace("See dedicated native assembly timing and exact controls; not in selected bundle",effect)
p.write_text(text)
old=Path("README.md").read_text()
line=f"\nThe independent [bounded envelope-capacity hint](patches/blob.patch) assembled the exact same 2 MiB multi-piece CAS data with {sa:.2f} → {ca:.2f} MB allocated per operation ({sn:.2f} → {cn:.2f} ms median in its isolated lane). Invalid, zero, or oversized hints never become authority over CAS bytes; the missing-piece test still returned no partial envelope. This patch is not part of the selected ranking/builder bundle.\n"
if "The independent [bounded envelope-capacity hint]" not in old:
    Path("README.md").write_text(old.rstrip()+"\n"+line)
