import csv,sys,collections
g=collections.defaultdict(list)
for r in csv.DictReader(open(sys.argv[1]),delimiter="\t"):
    n=int(r["size"]);b=4 if n<=4096 else 64 if n<=65536 else 1024 if n<=1<<20 else 9999
    if int(r["size"])==int(r["obj"]) and n>4096: b="all"
    g[(str(b),r["auth"],"rel" if int(r["rel"]) else "-")].append(r)
c="cpu wall warm rel pages pageKB opens us_open us_pages us_rel progs progKB pieces pieceKB recs recKB".split()
print("size form rel".ljust(18),"n",*[x.rjust(8) for x in c])
for k in sorted(g):
    v=g[k]; print(" ".join(k).ljust(18),str(len(v)).rjust(3),*[f"{sum(float(r[x]) for r in v)/len(v):8.2f}" for x in c])
