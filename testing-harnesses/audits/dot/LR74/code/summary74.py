#!/usr/bin/env python3
import collections,csv,math,statistics,sys
pack={}; rec={}
for file in sys.argv[1:]:
    for line in open(file):
        f=line.rstrip('\n').split('\t')
        if len(f)<3 or f[1]=='cohort':continue
        if f[0]=='ARCH74':
            cohort,family,mode=f[1:4]
            pack[cohort,family,mode]=list(map(int,f[4:]))
        elif f[0]=='GATE74':
            cohort,family,cell,mode=f[1:5]
            rec[cohort,family,cell,mode]=list(map(int,f[5:-1]))
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow(('cohort','family','policy','cells','pack_delta_pct','page_delta_B','cold95_ratio','point_op_ratio','encode_wall_ratio','blocks_attempted','blocks_offered','regret_vs_observed_min_bytes'))
for (c,f,m),r in sorted(pack.items()):
    k=(c,f,'stock')
    if k not in pack:continue
    b=pack[k]
    these=[(key[2],v) for key,v in rec.items() if key[0]==c and key[1]==f and key[3]==m]
    if not these:continue
    t=sum(v[-1] for _,v in these)
    t0=sum(rec[c,f,z,'stock'][-1] for z,_ in these)
    regret=sum(v[1]-min(x[1] for key,x in rec.items() if key[:3]==(c,f,z)) for z,v in these)
    out.writerow((c,f,m,len(these),f'{100*(r[1]/b[1]-1):.6f}',r[2]-b[2],f'{r[3]/b[3]:.6f}',f'{r[4]/b[4]:.6f}',f'{t/max(1,t0):.6f}',sum(v[4] for _,v in these),sum(v[3] for _,v in these),regret))
