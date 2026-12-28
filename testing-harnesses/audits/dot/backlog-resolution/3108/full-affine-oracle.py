import pathlib,json,math,random
from fractions import Fraction as F
rng=random.Random(3107);records=[];full=[]
def inverse(g,x,y):
 a,b,c,d=g[1],g[2],g[4],g[5];det=a*d-b*c;dx=x-g[0];dy=y-g[3]
 return ((d*dx-b*dy)/det,(-c*dx+a*dy)/det)
def window(g,r,w,h,exact):
 if exact:g=list(map(F,g));r=list(map(F,r))
 p=[inverse(g,x,y) for x,y in [(r[0],r[1]),(r[0],r[3]),(r[2],r[1]),(r[2],r[3])]]
 lo=[max(0,min(w if i==0 else h,math.floor(min(q[i] for q in p)))) for i in [0,1]]
 hi=[max(0,min(w if i==0 else h,math.ceil(max(q[i] for q in p)))) for i in [0,1]]
 return lo+hi
for row in json.load(open('studies/3092/out/result.json')):
 g=row['transform']
 if g is None:continue
 w,h=73,49;a=[]
 for _ in range(500):
  x=rng.randrange(w+1);y=rng.randrange(h+1);x2=rng.randrange(w+1);y2=rng.randrange(h+1)
  p=[(g[0]+g[1]*a+g[2]*b,g[3]+g[4]*a+g[5]*b) for a,b in [(x,y),(x2,y2)]]
  xlo,xhi=sorted(q[0] for q in p);ylo,yhi=sorted(q[1] for q in p)
  for shift in [-1,0,1]:
   rect=[math.nextafter(v,-math.inf if shift<0 else math.inf) if shift else v for v in [xlo,ylo,xhi,yhi]]
   if rect[0]>=rect[2] or rect[1]>=rect[3]:continue
   fl=window(g,rect,w,h,False);ex=window(g,rect,w,h,True);under=fl[0]>ex[0] or fl[1]>ex[1] or fl[2]<ex[2] or fl[3]<ex[3]
   a.append(dict(under=under,different=fl!=ex,rect=rect,float=fl,exact=ex))
 full.append(dict(file=row["file"],queries=[dict(rect=x["rect"],window=x["exact"]) for x in a]));records.append(dict(file=row['file'],queries=len(a),different=sum(x['different'] for x in a),under=sum(x['under'] for x in a),examples=[x for x in a if x['under']][:8]))
print(json.dumps(full,separators=(",",":")))
