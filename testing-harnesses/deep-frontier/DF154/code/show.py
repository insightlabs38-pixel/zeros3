#!/usr/bin/env python3
"""show.py FILE...: lifecycle files side by side: allocated KB, CPU s, written KB by epoch, forms at the end"""
import json,sys
for f in sys.argv[1:]:
    r=[json.loads(l) for l in open(f) if l[0]=="{"]
    if not r: continue
    e=[x for x in r if "epoch" in x]; s=[x for x in r if "sum" in x]
    print(f.split("/")[-1]); print("  KB ", *[x["auth"]//1000 for x in e]); print("  cpu", *["%.1f"%x["cpu"] for x in e]); print("  wr ", *[x["wr"]//1000 for x in e])
    print("  plan KB",e[-1]["plan"]//1000,"hwm MB",e[-1]["hwm_kb"]//1000,"failed",sum(x["failed"] for x in e),{x["error"] for x in e},e[-2]["forms"],e[-1]["forms"]); print("  ",*s)
