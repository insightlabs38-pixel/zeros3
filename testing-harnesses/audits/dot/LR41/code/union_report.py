import csv,re,sys
from pathlib import Path
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
o.writerow(("family","union_selected","expected_engine_union","repeat_full","repeat_first_with_same_layout","repeat_first2_with_same_layout","single_layout_matches","single_layout_matches_and_seed","potential_same_layout_MB"))
for f in ("df32","text-wide","ladder-wide","binary-wide","fanout"):
    key=[r.split("\t") for r in Path(f"raw/union-{f}.tsv").read_text().splitlines()]
    line=next(t for t in Path(f"raw/calibrate-{f}.txt").read_text().splitlines() if "LR41INDEX" in t)
    exp=int(re.search(r"\bunion=(\d+)",line)[1])
    assert len(key)==exp,(f,len(key),exp)
    full=[len(key)-len({x[i] for x in key}) for i in (0,1,2)]
    same=sum(x[6]=="true" for x in key)
    seed=sum(x[6:]==["true","true"] for x in key)
    mb=sum(int(x[4])*8 for x in key if x[6]=="true")/1e6
    o.writerow((f,len(key),exp,*full,same,seed,round(mb,4)))
