#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
rows=defaultdict(dict)
for mode,name in (a.split("=",1) for a in sys.argv[1:]):
    cohort=0
    for line in Path(name).read_text().splitlines():
        cols=line.split("\t")
        if cols[0]=="PAIR":cohort=int(cols[1]);continue
        if cols[0]=="MA146R":
            _,lane,i,n,gets,read,alloc,t,h=cols
            rows[cohort,"remote/"+lane,int(i)][mode]=int(t),int(gets),int(read),int(alloc),h,n
        if cols[0]=="VERIFY145":
            _,lane,i,n,alloc,a,t,h=cols
            rows[cohort,"local/"+lane,int(i)][mode]=int(t),0,0,int(alloc),h,n
        if cols[0]=="SHADOW146":
            _,lane,i,n,gets,read,t=cols
            rows[cohort,"shadow/"+lane,int(i)][mode]=int(t),int(gets),int(read),0,"",n
anal=defaultdict(list)
for (cohort,lane,i),versions in rows.items():
    assert versions.keys()=={"base","guard"},(cohort,lane,i,versions.keys())
    old,new=versions["base"],versions["guard"]
    assert old[-2:]==new[-2:],(cohort,lane,i,old,new)
    if old[0]>0: anal[lane].append((cohort,new[0]/old[0],old[1]-new[1],new[2]-old[2],new[3]-old[3]))
print("lane pairs paired_wall_med cohort_median_min cohort_median_max gets_saved_med added_bytes_med alloc_delta_med".replace(" ","\t"))
for lane,obs in sorted(anal.items()):
    by=defaultdict(list)
    for cohort,wall,*_ in obs:by[cohort].append(wall)
    ms=[median(a) for a in by.values()]
    print(lane,len(obs),round(median(x[1] for x in obs),3),round(min(ms),3),round(max(ms),3),*(median(x[j] for x in obs) for j in range(2,5)),sep="\t")
