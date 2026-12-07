import pathlib
import statistics as stat
import sys

for path in map(pathlib.Path,sys.argv[1:]):
    a = {}
    for line in path.read_text().splitlines():
        if line.startswith("WIRE284 "):
            _, k, r, m, c, b, t = line.split()
            a[(k,),int(r),int(m)] = int(t)
        if line.startswith("MA284 "):
            n,h,w,r,m,c,b,t = map(int,line.split()[1:])
            a[(n,h,w),r,m] = t
    print(path.name, "geometry", "arm", "median", "min", "max", sep="\t")
    for k in dict.fromkeys(k for k,r,m in a):
        for mode in range(1,3 if len(k)==1 else 4):
            ratios = [a[k,r,mode]/a[k,r,0] for r in range(7)]
            print(path.name, ",".join(map(str,k)), mode, *(f"{r:.4f}" for r in (stat.median(ratios), min(ratios), max(ratios))),sep="\t")
