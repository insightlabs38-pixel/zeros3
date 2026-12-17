import sys, statistics as st
rows=[l.rstrip("\n").split("\t") for l in open(sys.argv[1]) if "DF95READ" in l]
def rank(x):
    o=sorted(range(len(x)),key=lambda i:x[i]); r=[0]*len(x)
    for k,i in enumerate(o): r[i]=k
    return r
def spear(a,b):
    if len(a)<3: return float('nan')
    ra,rb=rank(a),rank(b); n=len(a)
    return 1-6*sum((p-q)**2 for p,q in zip(ra,rb))/(n*(n*n-1))
groups={}
for r in rows:
    fam,_,mode,form,depth,size,model,wall,cpu=r
    form='cdc' if form.startswith('cdc') or form=='keep-pin' or form=='keep' else ('delta' if 'delta' in form or form.startswith('xd') else form)
    for key in [(fam,mode,'all'),(fam,mode,form+'/d'+depth)]:
        groups.setdefault(key,[]).append((float(model),int(wall),int(cpu)))
print("family mode form n  median(wall/model) p10 p90  spearman(model,wall)  median wall_us  median model_us")
for k in sorted(groups):
    g=groups[k]
    if len(g)<4: continue
    rat=[w/m for m,w,c in g if m>0]
    q=st.quantiles(rat,n=10) if len(rat)>=10 else [min(rat)]*9+[max(rat)]
    print(*k, len(g), "%.2f %.2f %.2f"%(st.median(rat),q[0],q[-1]), "%.2f"%spear([m for m,_,_ in g],[w for _,w,_ in g]), st.median([w for _,w,_ in g]), "%.0f"%st.median([m for m,_,_ in g]))
