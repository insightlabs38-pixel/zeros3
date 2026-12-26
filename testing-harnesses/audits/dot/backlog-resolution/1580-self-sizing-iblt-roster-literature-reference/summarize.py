import csv,statistics,collections,pathlib,sys
p=pathlib.Path(sys.argv[1]);rows=list(csv.DictReader((p/"runs.tsv").open(),delimiter="\t"));g=collections.defaultdict(list)
for r in rows:g[(int(r["d"]),int(r["m"]))].append(r)
fields=["d","m","trials","first_success","second_needed","second_success","self_fallback","doubling_fallback","median_relative_error","self_median_bytes","doubling_median_bytes","self_median_rounds","doubling_median_rounds"]
with (p/"summary.tsv").open("w") as f:
 w=csv.writer(f,delimiter="\t",lineterminator="\n");w.writerow(fields)
 for (d,m),a in sorted(g.items()):
  su=sum(int(x["first_ok"]) for x in a)
  vals=[d,m,len(a),su,len(a)-su,sum(int(x["second_ok"]) for x in a if not int(x["first_ok"])),sum(int(x["self_fallback"]) for x in a),sum(int(x["doubling_fallback"]) for x in a),round(statistics.median(abs(float(x["dhat"])-d)/max(1,d) for x in a),4),int(statistics.median(int(x["self_bytes"]) for x in a)),int(statistics.median(int(x["doubling_bytes"]) for x in a)),statistics.median(int(x["self_rounds"]) for x in a),statistics.median(int(x["doubling_rounds"]) for x in a)]
  w.writerow(vals)
print("trials",len(rows))
