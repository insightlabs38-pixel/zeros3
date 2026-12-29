import json,sys,runpy,hashlib
module=runpy.run_path(sys.argv[1],run_name="archive_module")
rd=module["Reader"]([sys.argv[2]])
root=rd.a.head["roots"][0]
head,items=rd.load((root["id"],root["generation"]))
assert "volume-repeat" in rd.a.head["features"] and root["portable_map"]=="repeat-v1"
assert len(items)<4096
state=module["flatten"](items)
probes=json.load(open(sys.argv[3]))
for p in probes:
    lo,hi=p["At"],p["At"]+p["N"];result=bytearray(hi-lo)
    for start,end,a,row in state:
        if end<=lo or start>=hi:continue
        for at,b in rd.range(a,row,max(start,lo),min(end,hi,head["size"])):
            result[at-lo:at-lo+len(b)]=b
    assert hashlib.sha256(result).hexdigest()==p["SHA"],p["At"]
print(json.dumps({"portable_rows":len(items),"flattened":len(state),"probes":len(probes)},sort_keys=True))
