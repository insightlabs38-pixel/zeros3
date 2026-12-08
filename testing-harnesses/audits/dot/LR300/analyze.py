from dataclasses import dataclass
import csv,pathlib,sys,collections
@dataclass(frozen=True)
class Row:
    i:int;sum:str;size:int;birth:int;dead:int;short:bool
PACK=512<<10
FIXED=80
OVERHEAD=96

def pack(rows):
    j=[];p=[];size=FIXED
    for r in rows:
        if p and size+r.size+OVERHEAD>PACK:
            j.append((p,size));p=[];size=FIXED
        p.append(r);size+=r.size+OVERHEAD
    if p:j.append((p,size))
    return j

def metrics(groups,stage):
    packs=[p for chunk in groups.values() for p in pack(chunk)]
    # At most one partly filled final pack in each nonempty stream.
    reserve=sum(PACK-pack(chunk)[-1][1] for chunk in groups.values() if chunk)
    opts=[]
    for rs,n in packs:
        alive=[r for r in rs if r.dead>stage]
        carry=(FIXED+sum(r.size+OVERHEAD for r in alive)) if alive else 0
        if len(alive)<len(rs) and carry*100<50*n:opts.append((n-carry,carry))
    opts.sort(key=lambda p:-p[0])
    return (len(packs),sum(sz for _,sz in packs),reserve,len(opts),sum(x for x,_ in opts),
            sum(x for _,x in opts),sum(x for x,_ in opts[:8]),sum(x for _,x in opts[:8]))

def organize(rows,key):
    d=collections.defaultdict(list)
    for r in rows:d[key(r)].append(r)
    return dict(sorted(d.items()))

def baseline_match(old,key,x):
    ref=old[key]
    for name,v in zip(('packs','ingest','reserve','eligible','reclaim','carry','reclaim8','carry8'),x):
        if name!='reserve':assert int(ref[name])==v,(key,name,ref[name],v)

records=pathlib.Path(sys.argv[1]);old={}
with open(sys.argv[2]) as f:
 for r in csv.DictReader(f,delimiter='\t'):old[(r['family'],r['order'],int(r['stage']))]=r
print('family\tstage\tstrategy\tstreams\tpacks\tingest\tmax_tail_reservation\teligible\treclaim\tcarry\treclaim8\tcarry8')
for p in sorted(records.glob('*.tsv')):
 rows=[]
 for l in p.read_text().splitlines():
    i,h,z,b,d,short=l.split('\t')
    rows.append(Row(int(i),h,int(z),int(b),int(d),short=='true'))
 assert [r.i for r in rows]==list(range(len(rows))) and len({r.sum for r in rows})==len(rows)
 groups={'arrival':{0:rows},'birth':organize(rows,lambda r:r.birth),'oracle':organize(rows,lambda r:r.dead),
         'observed-two':organize(rows,lambda r:int(not r.short))}
 # Explicitly report all possible two-stream contiguous lifetime cuts.
 for d in sorted({r.dead for r in rows})[:-1]:groups[f'clairvoyant-cut-{d}']=organize(rows,lambda r:int(r.dead>d))
 for stage in range(4):
    for name,chunk in groups.items():
     x=metrics(chunk,stage)
     if name in ('arrival','birth','oracle'):baseline_match(old,(p.stem,name,stage),x)
     print('\t'.join(map(str,(p.stem,stage,name,len(chunk),*x))))
