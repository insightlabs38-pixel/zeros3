from pathlib import Path
from statistics import median
import csv,re,sys
R=Path("raw")
def measure(stem,key,i,word):
    return {label:(float(ns),int(b),int(a)) for label,ns,b,a in re.findall(fr"BenchmarkMA61{word}/([0-9A-Za-z/-]+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",(R/f"{stem}-{key}-{i}.txt").read_text())}
mode=sys.argv[1]
f,modes,word= ("bench",("stock","contract","expand","combined"),"Edmonds") if mode=="edmonds" else ("obench",("oracle-stock","oracle-compact","oracle-choices","oracle-both"),"Oracle")
runs={m:[measure(f,m,i,word) for i in range(1,5)] for m in modes}
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow("case variant pairs stock_ns variant_ns paired_ratio min_ratio max_ratio stock_B variant_B stock_allocs variant_allocs".split())
for k in runs[modes[0]][0]:
    for m in modes[1:]:
        a=[x[k] for x in runs[modes[0]]]
        b=[x[k] for x in runs[m]]
        z=[y[0]/x[0] for x,y in zip(a,b)]
        med=lambda x,i:median(r[i] for r in x)
        w.writerow([k,m,len(z),med(a,0),med(b,0),round(median(z),4),round(min(z),4),round(max(z),4),med(a,1),med(b,1),med(a,2),med(b,2)])
