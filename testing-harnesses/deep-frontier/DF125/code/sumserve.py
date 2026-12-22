import json,sys
runs=[];cur=None
for l in open(sys.argv[1]):
    r=json.loads(l)
    if r.get("op")=="load tree": cur=(r["arm"],{}); runs.append(cur)
    if "op" in r: cur[1][r["op"]]=r
ops=[o for o in runs[0][1] if o!="alloc"]
print("%-22s"%"ops/s p50/p99ms us/op"+"".join("%-27s"%a for a,_ in runs))
for o in ops:
    print("%-22s"%o+"".join("%-27s"%("%.0f %.2f/%.1f %.0f"%(d[o]["ops_s"],d[o]["p50"],d[o]["p99"],d[o]["cpu_us_op"]) if o in d else "-") for _,d in runs))
