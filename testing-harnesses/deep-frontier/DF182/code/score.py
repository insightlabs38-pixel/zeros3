# Medians over the rounds of holdout.jsonl: per input and measurement, pin, candidate, ratio and in brackets the pin against itself.
import sys,json,statistics as S,collections
R=[json.loads(l) for l in open(sys.argv[1]) if l[0]=='{']
print("rows",len(R),"rounds",sorted({r['round'] for r in R}))
V=collections.defaultdict(list)
for r in R:
    g=r.get('gen',0)
    p={'put':'put','whole':'whole snapshot','parts':'part snapshots','mark':'mark','transfer':'transfer'}.get(r['m'],r['m'])
    if r['m'] in('put','whole','parts','mark','transfer'): p+=' first' if g==0 else ' later'
    for k in('cpu','ms','wr_kb','rd_kb','alloc_kb','graph_kb','received_kb','p50_us','p99_us','kb','heap_kb'):
        if k in r: V[(r['in'],p,k,r['arm'],r['round'])].append(r[k])
    if r['m']=='transfer': V[(r['in'],p,'beyond_content_kb',r['arm'],r['round'])].append(max(0,r['received_kb']-r['content_kb']))
def med(i,p,k,a):
    x=[sum(v)/len(v) for (ii,pp,kk,aa,_),v in V.items() if (ii,pp,kk,aa)==(i,p,k,a)]
    return S.median(x) if x else None
W=[('put later','cpu'),('put first','cpu'),('whole snapshot first','cpu'),('whole snapshot first','ms'),('whole snapshot first','wr_kb'),('whole snapshot later','cpu'),('whole snapshot later','ms'),('whole snapshot later','wr_kb'),
('part snapshots first','cpu'),('part snapshots first','wr_kb'),('part snapshots later','cpu'),('part snapshots later','ms'),('part snapshots later','wr_kb'),('mark first','cpu'),('mark later','cpu'),('mark later','ms'),('mark later','rd_kb'),('mark later','graph_kb'),
('transfer first','cpu'),('transfer first','ms'),('transfer first','beyond_content_kb'),('transfer later','cpu'),('transfer later','ms'),('transfer later','beyond_content_kb'),('lookups','p50_us'),('lookups','p99_us'),
('disk','kb'),('disk','heap_kb'),('open','cpu'),('mark-restart','cpu'),('verify','cpu'),('mark-deleted','cpu')]
for i in sorted({r['in'] for r in R}):
    print(i)
    for p,k in W:
        a,b,c=(med(i,p,k,x) for x in('pin','cand','pin2'))
        if None in(a,b,c): continue
        q=lambda x,y:'%.2f'%(x/y) if y else '-'
        print('  %-22s %-18s pin %10.1f  new %10.1f  %5s [%s]'%(p,k,a,b,q(b,a),q(c,a)))
