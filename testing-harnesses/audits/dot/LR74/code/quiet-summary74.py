import csv,pathlib,re,sys
root=pathlib.Path(sys.argv[1]); obs={}
for p in root.glob('quiet-*-*.log'):
    _, i, mode=p.stem.split('-',2); i=int(i)
    d={}
    for l in p.read_text().splitlines():
        m=l.split('\t')
        if m[0]!='GATE74' or m[1]=='cohort':continue
        d[m[2]]=d.get(m[2],0)+int(m[-2])
    if p.read_text().strip().endswith('PASS'):obs[i]=(mode,d)
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow(('pair','variant','family','stock_encoder_ns','trial_encoder_ns','ratio'))
for i in range(0,10,2):
    if i not in obs or i+1 not in obs: continue
    a,b=obs[i],obs[i+1]
    if a[0]!='stock':a,b=b,a
    for f in sorted(a[1]):
        out.writerow((i//2,'A/A' if b[0]=='stock' else b[0],f,a[1][f],b[1][f],f'{b[1][f]/a[1][f]:.6f}'))
    t,u=sum(a[1].values()),sum(b[1].values())
    out.writerow((i//2,'A/A' if b[0]=='stock' else b[0],'@all',t,u,f'{u/t:.6f}'))
