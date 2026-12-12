from pathlib import Path
import csv,sys
rows=list(csv.DictReader(Path(sys.argv[1]).open()))
sparse=[r for r in rows if r["pattern"]=="sparse" and r["budget_kib"]=="1024"]
stock={r["family"]:r for r in sparse if r["page_kib"]=="16"}
assert set(stock)=={"curl","zstd"}
rank=[]
for page in (4,8,32,64):
    a={r["family"]:r for r in sparse if r["page_kib"]==str(page)}
    if set(a)!=set(stock):continue
    wire=sum(int(r["model_wire"]) for r in a.values())/sum(int(r["model_wire"]) for r in stock.values())
    gets=sum(int(r["model_gets"]) for r in a.values())/sum(int(r["model_gets"]) for r in stock.values())
    if wire<.95 and gets<=3:
        rank.append((wire,gets,page))
for _,_,p in sorted(rank)[:2]:
    print(p)
