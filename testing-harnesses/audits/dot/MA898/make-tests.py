from pathlib import Path
s=Path("ma893/src/ma893_pred_test.go").read_text().replace("TestMA893","TestMA898").replace("ma893EncodeGo","repSNencodeRefExpected").replace("ma893CPP","repSNencodeCPPExpected")
Path("ma898/source/ma898_comparator_test.go").write_text(s)
sets=("matrix.log","holdout.log","holdout-rest.log")
names={}
for f in sets:
 for line in (Path("ma895/raw")/f).read_text().splitlines():
  if "MA895 name=" not in line:continue
  q=dict(x.split("=",1) for x in line.split("MA895 ",1)[1].split())
  if q["r"]!="0" or q["arm"]!="0":continue
  assert names.get(q["name"],q["rep"])==q["rep"]
  names[q["name"]]=q["rep"]
assert len(names)==9
Path("ma898/data/incumbent-roots.tsv").write_text("".join(f"{n}\t{s}\n" for n,s in sorted(names.items())))
