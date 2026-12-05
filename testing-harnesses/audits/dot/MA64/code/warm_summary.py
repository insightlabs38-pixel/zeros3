import csv,re,statistics as s,sys
from pathlib import Path
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(("family","pairs","stock_first_ns","selected_first_ns","stock_later_ns","selected_later_ns","first_ratio","first_min","first_max","later_ratio","later_min","later_max","stock_B","selected_B","stock_allocs","selected_allocs","plan"))
for f in ("text-wide","ladder-wide"):
 p=[]
 for i in range(1,5):
  row=[]
  for v in ("stock","selected"):
   log=Path(f"raw/isolated-{f}-{v}-{i}.txt").read_text()
   assert log.splitlines()[-1]=="PASS"
   rows=[dict(x.split("=",1) for x in line.split("MA64WARM ",1)[1].split()) for line in log.splitlines() if "MA64WARM " in line]
   assert [int(r["run"]) for r in rows]==list(range(7))
   row.append(rows)
  for a,b in zip(*row):
   assert all(a[k]==b[k] for k in ("family","plan","feature","option","shortlist","evals")),(a,b)
  p.append(row)
 def vals(j,k,first=False):
  if first:return [int(q[j][0][k]) for q in p]
  return [s.median(int(r[k]) for r in q[j][1:]) for q in p]
 a,b=vals(0,"ns",True),vals(1,"ns",True)
 c,d=vals(0,"ns"),vals(1,"ns")
 stats=lambda x,y: tuple(round(t,4) for t in (s.median(y_/x_ for x_,y_ in zip(x,y)),min(y_/x_ for x_,y_ in zip(x,y)),max(y_/x_ for x_,y_ in zip(x,y))))
 out.writerow((f,len(p),*(s.median(z) for z in (a,b,c,d)),*stats(a,b),*stats(c,d),*(s.median(vals(j,k)) for k in ("B","allocs") for j in range(2)),p[0][0][0]["plan"]))
