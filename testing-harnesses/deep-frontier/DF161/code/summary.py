# summary.py ROWS.jsonl KEY...: medians [min-max] per corpus and arm, and the digests that were read
import json,sys,collections
rows=[json.loads(l) for l in open(sys.argv[1]) if l.startswith('{')]; keys=sys.argv[2:]
g=collections.defaultdict(list)
for r in rows: g[r.get('corpus'),r.get('arm')].append(r)
def cell(rs,k):
    v=sorted(r[k] for r in rs if k in r)
    return f"{v[len(v)//2]:g} [{v[0]:g}-{v[-1]:g}]" if v else '-'
print('| corpus | arm | n | '+' | '.join(keys)+' |'); print('|'+'---|'*(3+len(keys)))
for (c,a),rs in sorted(g.items(),key=lambda x:(str(x[0][0]),str(x[0][1]))): print(f"| {c} | {a} | {len(rs)} | "+' | '.join(cell(rs,k) for k in keys)+' |')
for k in ('read1_v','read4_v','seq_v','rnd_v','walk_v'):
    for c in sorted({r.get('corpus') for r in rows},key=str):
        v={str(r[k]) for r in rows if r.get('corpus')==c and k in r}
        if v: print(c,k,'the same in every arm' if len(v)==1 else 'DIFFERS '+str(v))
