import collections,statistics as st,sys
d=collections.defaultdict(lambda:collections.defaultdict(list)); m={}
for l in open(sys.argv[1]):
    p=l.split()
    if p[0]!='IMPORT': print(l.strip()); continue
    d[p[1]][p[2]].append((float(p[10]),float(p[13]))); m[p[1]]=' '.join(p[3:9])
for f,v in d.items():
    q={a:st.median(x[0] for x in v[a]) for a in v}; w={a:st.median(x[1] for x in v[a]) for a in v}
    print(f"{f:14} {m[f]:36} cpu ms pin {q['pin']:.0f} new x{q['new']/q['pin']:.2f} A/A x{q['pinB']/q['pin']:.2f} | wall ms pin {w['pin']:.0f} new x{w['new']/w['pin']:.2f} A/A x{w['pinB']/w['pin']:.2f}")
