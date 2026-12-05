"""Summarize alternating matched runs; fail on any graph, budget, or output mismatch."""
from pathlib import Path
from statistics import median
import csv
import re
import sys
n = int(sys.argv[1])
root = Path("raw")
def lines(name, token):
    p=root/name
    return [dict(re.findall(r'([\w]+)=([^\s]+)',x)) for x in p.read_text().splitlines() if token in x]
def unique(rows,k,tag):
    return next(r for r in rows if r[k]==tag)
def med(rs,k):
    return median(int(r[k]) for r in rs)
def write(path,cols,rows):
    with (root/path).open('w',newline='') as f:
        csv.writer(f,delimiter='\t',lineterminator='\n').writerows([cols,*rows])
ref = []
for f in ('text-wide','binary-wide','ladder-wide'):
    for mode in ('cold','warm','budget'):
        stock=[];new=[]
        for i in range(1,n+1):
            a=unique(lines(f'refine-stock-{f}-{i}.txt','MA59REFINE '),'mode',mode)
            b=unique(lines(f'refine-refine-{f}-{i}.txt','MA59REFINE '),'mode',mode)
            assert a["sig"]==b["sig"],(f,mode,a,b)
            if mode!='warm':
                for k in ('encodes','work','deferred'): assert a[k]==b[k],(f,mode,k,a,b)
            else: assert int(a['encodes'])>0 and b['encodes']=='0' and int(b['hits'])>0
            stock.append(a);new.append(b)
        ratios=[int(b['ns'])/int(a['ns']) for a,b in zip(stock,new)]
        ref.append([f,mode,n,med(stock,"ns"),med(new,"ns"),round(median(ratios),5),round(min(ratios),5),round(max(ratios),5),med(stock,"alloc"),med(new,"alloc"),med(stock,"encodes"),med(new,"encodes"),med(new,"hits"),new[0]['sig']])
write('refine-pairs.tsv','family mode pairs stock_ns variant_ns paired_ratio min_ratio max_ratio stock_B variant_B stock_encodes variant_encodes variant_hits plan_sha'.split(),ref)
wd=[]
for mode in ('cold','warm','budget'):
    stock=[];new=[]
    for i in range(1,n+1):
        a=unique(lines(f'writer-native-writerbase-{i}.txt','MA59WRITERNATIVE '),'mode',mode)
        b=unique(lines(f'writer-native-writer-{i}.txt','MA59WRITERNATIVE '),'mode',mode)
        for k in ('sig','encodes','work','deferred','hits','misses'): assert a[k]==b[k],(mode,k,a,b)
        stock.append(a);new.append(b)
    ratios=[int(b['ns'])/int(a['ns']) for a,b in zip(stock,new)]
    wd.append([mode,n,med(stock,'ns'),med(new,'ns'),round(median(ratios),5),round(min(ratios),5),round(max(ratios),5),med(stock,'alloc'),med(new,'alloc'),med(new,'encodes'),new[0]['sig']])
write('writer-native-pairs.tsv','mode pairs stock_ns variant_ns paired_ratio min_ratio max_ratio stock_B variant_B encodes plan_sha'.split(),wd)
def bench(name):
    p=root/name
    return {int(k):dict(ns=float(t),alloc=int(a),n=int(c)) for k,t,a,c in re.findall(r'BenchmarkMA59PlanWriter/(\d+)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',p.read_text())}
direct=[]
for x in (800,8000,80000):
    a=[bench(f'writer-writerbase-{i}.txt')[x] for i in range(1,n+1)]
    b=[bench(f'writer-writer-{i}.txt')[x] for i in range(1,n+1)]
    r=[y["ns"]/z["ns"] for z,y in zip(a,b)]
    direct.append([x,n,med(a,'ns'),med(b,'ns'),round(median(r),5),round(min(r),5),round(max(r),5),med(a,'alloc'),med(b,'alloc'),med(a,'n'),med(b,'n')])
write('writer-direct-pairs.tsv','raw_bytes pairs stock_ns variant_ns paired_ratio min_ratio max_ratio stock_B variant_B stock_allocs variant_allocs'.split(),direct)
ws=[]
for size in (6,34):
    a={}
    for m in ('stock','target','none'):
        rows= [lines(f'window-{m}-{size}-{i}.txt','MA59WINDOW ')[0] for i in range(1,n+1)]
        for i,z in enumerate(rows,1):
            z.update(lines(f'window-{m}-{size}-{i}.rss','MA59RSS ')[0])
            z['between_peak_rss']=str(max(int(v.split('/')[1]) for v in z['samples'].split(',')))
        a[m]=rows
    for m,b in a.items():
        ratios=[]
        for x,y in zip(a['stock'],b):
            assert x['options']==y['options'] and y['encodes']=='4'
            ratios.append(int(y['ns'])/int(x['ns']))
        ws.append([size,m,n,med(b,'ns'),round(median(ratios),5),round(min(ratios),5),round(max(ratios),5),med(b,'alloc'),med(b,'forced'),med(b,'peak_kib'),med(b,'between_peak_rss'),med(b,'end_rss'),b[0]['options']])
write('window-pairs.tsv','size_mib mode pairs median_ns paired_ratio min_ratio max_ratio B forced median_peak_kib median_between_peak_RSS median_end_RSS plan_sha'.split(),ws)
