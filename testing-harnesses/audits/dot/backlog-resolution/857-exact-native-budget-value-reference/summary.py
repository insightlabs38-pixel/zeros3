import sys,re,statistics,collections,itertools
packs=collections.defaultdict(list);runs=collections.defaultdict(list)
for l in open(sys.argv[1]):
 m=re.search(r'pack857 variant=(\d+) size=(\d+) benefit=(\d+) live=(\d+) dead=(\d+)',l)
 if m:
  v,c,g,lv,d=map(int,m.groups())
  if lv:packs[v].append((c,g))
 m=re.search(r'selection857 variant=(\d+) budget=(\d+) stock_cost=(\d+) stock_gain=(\d+) optimal_cost=(\d+) optimal_gain=(\d+) peak=(\d+)',l)
 if m:runs[int(m[1])].append(tuple(map(int,m.groups()[1:])))
def cs(p,s):return sum(p[i][0] for i in s),sum(p[i][1] for i in s)
def greedy(p,budget,selected=()):
 selected=set(selected);c,g=cs(p,selected)
 for i in sorted(range(len(p)),key=lambda i:(-p[i][1]/p[i][0],-p[i][1])):
  if i not in selected and c+p[i][0]<=budget:selected.add(i);c+=p[i][0];g+=p[i][1]
 return selected,c,g
for v,rs in runs.items():
 p=packs[v];out=[]
 for b,sc,sg,oc,og,peak in rs:
  a,c,g=greedy(p,b);assert (c,g)==(sc,sg)
  left=set(range(len(p)))-a
  # compare budget-respecting local improvement, then greedily use spare budget
  best=g;best_set=a
  for remove in [()]+[(i,) for i in a]:
   for add in [(i,) for i in left]:
    trial=a-set(remove)|set(add);tc,tg=cs(p,trial)
    if tc<=b:
     ts,tc,tg=greedy(p,b,trial)
     if tg>best:best,best_set=tg,ts
  bc,bg=cs(p,best_set);assert bg==best and bc<=b and best<=og
  out.append((sg,best,og))
  print(v,b,sg,best,og,bc)
 print('summary',v,'cases',len(out),'exact wins',sum(o>s for s,l,o in out),'one-swap wins',sum(l>s for s,l,o in out),'one-swap reaches optimal',sum(l==o for s,l,o in out),'fraction incremental benefit',sum(l-s for s,l,o in out)/max(1,sum(o-s for s,l,o in out)))
