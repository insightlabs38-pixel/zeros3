#!/usr/bin/env python3
"""Summarize exactly predeclared numbered arms with two stock observations per pair."""
from argparse import ArgumentParser
from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re

def quant(rows,fields,armed):
 out={}
 for key,rounds in sorted(rows.items()):
  item={}
  for arm in armed:
   metrics={}
   for field in fields:
    ratios=[];controls=[]
    for n,r in sorted(rounds.items()):
     s=[stats[field] for a,stats in r if a==0]
     b=[stats[field] for a,stats in r if a==arm]
     if len(s)!=2 or len(b)!=1 or not all(x>0 for x in s+b):
      raise RuntimeError((key,n,arm,field,s,b))
     ratios.append(b[0]/median(s));controls.append(max(s)/min(s))
    metrics[field]={"median":median(ratios),"wins":sum(x<1 for x in ratios),
      "gt1_05":sum(x>1.05 for x in ratios),"gt1_10":sum(x>1.1 for x in ratios),
      "aa_spread":median(controls)}
   item[str(arm)]=metrics
  out[key]=item
 return out

def main():
 p=ArgumentParser();p.add_argument("lane",choices=("3047","3048","3050"));p.add_argument("log",type=Path);a=p.parse_args()
 rs=defaultdict(lambda:defaultdict(list));extra=defaultdict(lambda:defaultdict(list))
 if a.lane=="3047":
  rx=r'MA3047 sample (\S+) p=(\d+) span=(\d+) pair=(\d+) arm=(\d+) (.*)'
  fields=("cpu","wall","alloc");arms=(1,2);expected=16;repeat=5
 elif a.lane=="3048":
  rx=r'MA3048 sample shape=(\S+) round=(\d+) arm=(\d+) (.*)'
  fields=("alloc","buildcpu","lookupcpu","lookupwall");arms=(1,);expected=6;repeat=7
 else:
  rx=r'MA3050 timing shape=(\S+) loc=(\d+) pair=(\d+) arm=(\S+) (.*)'
  fields=("cpu","wall");arms=(1,);expected=12;repeat=7
 for line in a.log.read_text().splitlines():
  m=re.search(rx,line)
  if m:
   *key,pair,arm,data=m.groups()
   arm=int(arm=="true") if arm in {"false","true"} else int(arm)
   vals={k:int(v) for k,v in (x.split("=") for x in data.split())}
   rs["/".join(key)][int(pair)].append((arm,vals))
  if a.lane=="3048":
   m=re.search(r'MA3048 signed open rows=(\d+) pair=(\d+) arm=(\d+) (.*)',line)
   if m:
    key,pair,arm,data=m.groups()
    extra[key][int(pair)].append((int(arm),{k:int(v) for k,v in (x.split("=") for x in data.split())}))
 if len(rs)!=expected or any(len(v)!=repeat for v in rs.values()):
  raise RuntimeError((a.lane,len(rs),expected,{k:len(v) for k,v in rs.items()}))
 out={"kernel":quant(rs,fields,arms)}
 if a.lane=="3048":
  assert len(extra)==3 and all(len(x)==7 for x in extra.values())
  out["signed_open"]=quant(extra,("cpu","wall","alloc"),(1,))
 print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
