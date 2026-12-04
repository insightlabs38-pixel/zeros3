import json,sys
def load(p):
    return {json.loads(l)["family"]:json.loads(l) for l in open(p)}
b,c=load(sys.argv[1]),load(sys.argv[2])
def alloc(r): return sum(v["alloc"] for v in r["after_maint"]["classes"].values())
print("family\tobjects\tlogical\tDF34_alloc\tDF35_alloc\tchange%\tman_B/obj(34->35)\tget50_us(34->35)\thead50_us\tmaint_s\tverify")
small=[0,0]
for f in b:
    if f not in c: continue
    x,y=b[f],c[f]; ax,ay=alloc(x),alloc(y); n=x["objects"]
    rx,ry=x["read_after_maint"],y["read_after_maint"]
    if f in("D-npm","H-json2","H-npm"): small[0]+=ax; small[1]+=ay
    print(f"{f}\t{n}\t{x['logical']}\t{ax}\t{ay}\t{100*(ay-ax)/ax:+.2f}\t{x['after_maint']['records']['ManifestStored']/n:.0f}->{y['after_maint']['records']['ManifestStored']/n:.0f}\t{rx['get_p50_us']:.1f}->{ry['get_p50_us']:.1f}\t{rx['head_p50_us']:.1f}->{ry['head_p50_us']:.1f}\t{x['maint_wall_s']:.2f}->{y['maint_wall_s']:.2f}\t{rx.get('verify_deep')},{ry.get('verify_deep')}")
if small[0]: print(f"small-object aggregate\t\t\t{small[0]}\t{small[1]}\t{100*(small[1]-small[0])/small[0]:+.2f}")
