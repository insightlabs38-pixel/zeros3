#!/usr/bin/env python3
import json
import math
import sys

raw=json.load(open(sys.argv[1]))
assert raw["exact_gate_cases"]==16384
audit={}
for a in ("wram1","wram2","wram4","wram8"):
    lanes={}
    for fam in ("curl","libarchive"):
        for layout in ("incremental","vacuum"):
            label=f"{fam}_{layout}"
            base, arm=raw["gear"][label],raw[a][label]
            assert base["Input"]==arm["Input"] and base["Input"]>0
            for data in (base,arm):
                assert 0<data["Unique"]<=data["Input"]
                assert 0<data["Distinct"]<=data["Chunks"]
                assert math.isclose(data["Mean"],data["Input"]/data["Chunks"])
            ratio=arm["Mean"]/base["Mean"]
            lanes[label]={"mean_ratio":ratio,"within_mean":abs(ratio-1)<=.1,
                "unique_delta":arm["Unique"]-base["Unique"],"input_bytes":arm["Input"],
                "relative_unique":arm["Unique"]/base["Unique"],"forced":arm["Forced"],
                "reference_delta":arm["Chunks"]-base["Chunks"],
                "modeled_index_delta":[
                    arm["Unique"]-base["Unique"]+r*(arm["Chunks"]-base["Chunks"])+u*(arm["Distinct"]-base["Distinct"])
                    for r,u in ((0,0),(16,40),(32,64),(64,96))]}
    audit[a]={"matched_in_all_layouts":all(x["within_mean"] for x in lanes.values()),"lanes":lanes}
print(json.dumps(audit,indent=2))
