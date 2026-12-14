#!/usr/bin/env python3
"""Apply the registered mean guard and report explicitly hypothetical index charges."""
import json
import math
import sys

raw=json.load(open(sys.argv[1]))
assert raw["exact_gate_cases"]==16384
gear=raw["gear"]
out={}
for key in ("wram1","wram2","wram4","wram8"):
    arm=raw[key]
    assert arm["width"]==int(key[4:]) and arm["window"]>0
    eligible=True
    results={}
    for corpus in ("curl","libarchive"):
        a,b=arm[corpus],gear[corpus]
        for t in (a,b):
            assert 0<t["Distinct"]<=t["Chunks"] and 0<t["Unique"]<=t["Input"]
            assert math.isclose(t["Input"]/t["Chunks"],t["Mean"])
            assert math.isclose(t["Input"]/t["Unique"],t["DER"])
            assert 0<=t["Forced"]<=t["Chunks"] and 0<t["P95"]<=262144
        assert a["Input"]==b["Input"]
        mean=a["Mean"]/b["Mean"]
        eligible=eligible and abs(mean-1)<=0.10
        tariffs={}
        for ref, distinct in [(0,0),(16,40),(32,64),(64,96)]:
            charges=lambda x:x["Unique"]+x["Chunks"]*ref+x["Distinct"]*distinct
            tariffs[f"reference{ref}_unique{distinct}"]=charges(a)-charges(b)
        results[corpus]={
            "mean_ratio":mean,"p95_ratio":a["P95"]/b["P95"],"input":a["Input"],
            "unique_difference":a["Unique"]-b["Unique"],
            "unique_ratio":a["Unique"]/b["Unique"],
            "reference_count":a["Chunks"],"distinct_count":a["Distinct"],
            "forced_chunks":a["Forced"],"modeled_index_bytes_difference":tariffs,
        }
    out[key]={"normal_mean_both_holdouts":eligible,"trained_window":arm["window"],
              "trained_mean":arm["training_mean"],"holdouts":results}
json.dump(out,sys.stdout,indent=2)
print()
