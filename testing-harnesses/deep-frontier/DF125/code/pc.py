import os,sys,zlib,collections,subprocess
root=sys.argv[1]+"/store/plan-cache"; k=collections.defaultdict(lambda:[0,0,0,0]); allb=[]
for dp,_,fs in os.walk(root):
    for f in fs:
        p=os.path.join(dp,f); st=os.stat(p); b=open(p,"rb").read(); kind=os.path.relpath(p,root).split("/")[0] if "/" in os.path.relpath(p,root) else f[:1]
        e=k[(kind,b[:8].hex() if False else "")]; e[0]+=1; e[1]+=len(b); e[2]+=st.st_blocks*512; e[3]+=len(zlib.compress(b,1)); allb.append((kind,b))
print("kind n apparent alloc zlib1")
t=[0]*4
for kk,e in sorted(k.items(),key=lambda x:-x[1][2]): print(kk[0],e[0],e[1],e[2],e[3]); t=[a+b for a,b in zip(t,e)]
print("total",t)
