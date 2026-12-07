import pathlib
import statistics
import sys

print("run\trows\tshape\tmode\tbytes_allocated_per_walk\twall_median_ratio")
for file in map(pathlib.Path,sys.argv[1:]):
    data = {}
    for line in file.read_text().splitlines():
        if line.startswith("MA285 "):
            n,k,r,m,c,b,h,t = map(int,line.split()[1:])
            data[n,k,r,m]=(h/c,t)
    for n,k,m in sorted({(n,k,m) for n,k,r,m in data}):
        heaps=[data[n,k,r,m][0] for r in range(7)]
        walls=[data[n,k,r,m][1]/data[n,k,r,0][1] for r in range(7)]
        print(file.stem,n,k,m,round(statistics.median(heaps)),f"{statistics.median(walls):.4f}",sep="\t")
