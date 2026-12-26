"""sum.py FILE: medians per net, kind and step over sets, generations and rounds; new and pin2 (the pin again) against pin."""
import json,sys,collections,statistics as st
D=collections.defaultdict(dict)
for l in open(sys.argv[1]):
    j=json.loads(l)
    if j['step'] in('settled','versions'): continue
    D[(j['net'],j['kind'],j['step'],j['set'],j['round'])][j['arm']]=j
G=collections.defaultdict(list)
for (net,kind,step,s,r),a in D.items():
    if len(a)==3:
        g=step
        for w in ('first ','middle ','head '): g=g.replace(w,'')
        G[(net,kind,g,s if len(sys.argv)>2 else '')].append(a)
med=st.median
print("| link | read | runs | pin: ms, GETs, KB | new: ms, GETs, KB | time, new / pin (worst) | pin / pin | GETs | bytes | CPU |"); print("|"+"---|"*10)
for k in sorted(G):
    A=G[k]
    if k[2]=='peak rss':
        print(f"| {k[0]} | {k[1]} peak RSS {k[3]} | {len(A)} | {med(a['pin']['kb'] for a in A)/1e3:.0f} MB | {med(a['new']['kb'] for a in A)/1e3:.0f} MB | {med(a['new']['kb']/a['pin']['kb'] for a in A):.2f} | {med(a['pin2']['kb']/a['pin']['kb'] for a in A):.2f} | | | |"); continue
    r=lambda f,x='new':[a[x][f]/max(a['pin'][f],1e-9) for a in A]
    m=lambda x,f:med(a[x][f] for a in A)
    z=lambda f:f"{med(r(f)):.2f}" if m('pin',f)>0 else "-"
    print(f"| {k[0]} | {k[1]} {k[2]} {k[3]} | {len(A)} | {m('pin','ms'):.0f}, {m('pin','gets'):.0f}, {m('pin','down')/1e3:.0f} | {m('new','ms'):.0f}, {m('new','gets'):.0f}, {m('new','down')/1e3:.0f} | {med(r('ms')):.2f} ({max(r('ms')):.2f}) | {med(r('ms','pin2')):.2f} | {z('gets')} | {z('down')} | {z('cpu')} |")
