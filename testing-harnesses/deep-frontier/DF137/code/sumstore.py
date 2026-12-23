import json,sys,os
S=os.environ['S']; ra,a,rb,b=sys.argv[1:5]
A=lambda x:(x["total"]-x.get("plan-cache",0))/1e3
def load(p):
    r=[json.loads(l) for l in open(p)]; m=[x for x in r if "objects" in x][0]; assert [x for x in r if x.get("phase")=="verify-deep"][0]["ok"]; return m
t=[0]*4
for d in sorted(os.listdir(f"{S}/runs/{ra}")):
    f=d.split("-",1)[1]
    if not os.path.exists(f"{S}/runs/{rb}/{b}-{f}/out.jsonl"): continue
    x,y=load(f"{S}/runs/{ra}/{d}/out.jsonl"),load(f"{S}/runs/{rb}/{b}-{f}/out.jsonl")
    p,q=A(x["quiet"]["alloc"]),A(y["quiet"]["alloc"]); c=lambda z:z["maint_cpu"]+z["quiet"]["cpu"]
    print("%-18s %5d obj %8.0f KB | %8.0f -> %8.0f KB %+5.1f%% | cpu %5.1f -> %5.1f | rss %4.0f %4.0f"%(f,x["objects"],x["logical"]/1e3,p,q,100*(q/p-1),c(x),c(y),x["hwm"]/1e6,y["hwm"]/1e6)); t=[t[0]+p,t[1]+q,t[2]+c(x),t[3]+c(y)]
print("SUM %.0f -> %.0f KB (%+.1f%%), cpu %.1f -> %.1f"%(t[0],t[1],100*(t[1]/t[0]-1),t[2],t[3]))
