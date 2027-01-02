"""What the lab's answers should have been, from the source file, the order of the vectors and numpy alone: judge.py oewn.nt pend.keys vec.f32 q.f32 answers.jsonl"""
import sys,json,collections,numpy as np
nt,keys,vec,qf,ans=sys.argv[1:]
W='https://globalwordnet.github.io/schemas/wn#'
up=collections.defaultdict(set); pos={}
for l in open(nt,encoding='utf-8'):
    if '#hypernym>' in l or '#partOfSpeech>' in l:
        s,p,o=l.split(' ')[:3]
        if p=='<'+W+'hypernym>': up[o[1:-1]].add(s[1:-1])   # s has the hypernym o
        elif p=='<'+W+'partOfSpeech>': pos.setdefault(o[1:-1],set()).add(s[1:-1])
def below(r):
    seen={r};at=[r]
    while at:
        at=[y for x in at for y in up[x] if y not in seen and not seen.add(y)]
    return seen
en='https://en-word.net/id/oewn-'
K=[l.rstrip('\n') for l in open(keys)]; V=np.fromfile(vec,'<f4').reshape(-1,384).astype('f8'); V/=np.linalg.norm(V,axis=1)[:,None]
Q=np.fromfile(qf,'<f4').reshape(-1,384).astype('f8'); Q/=np.linalg.norm(Q,axis=1)[:,None]
sets={'canine':below(en+'02085998-n'),'animal':below(en+'00015568-n'),'artifact':below(en+'00022119-n'),'adverb':pos[W+'adverb'],'noun':pos[W+'noun'],'all':set(K)}
D=1-Q@V.T; masks={k:np.array([x in s for x in K]) for k,s in sets.items()}
r=collections.defaultdict(list); bad=0
for l in open(ans):
    a=json.loads(l)
    if a['way']=='only':
        if a['q']==0: print('%-9s pattern: %d vertices, truth %d, with a vector %d'%(a['set'],a['rows'],len(sets[a['set']]),masks[a['set']].sum()))
        continue
    m=masks[a['set']]; d=np.where(m,D[a['q']],9); kth=np.sort(d)[min(9,m.sum()-1)]; at={k:i for i,k in enumerate(K)}
    got=[at[x] for x in a['ids']]; bad+=sum(not m[i] for i in got)+(len(got)!=min(10,m.sum()))
    r[a['set'],a['way']].append(np.mean([d[i]<=kth+1e-9 for i in got]))
    if a['set']!='all':     # what a search without the pattern has among its first n
        o=np.argsort(D[a['q']],kind='stable')
        for n in (10,100,1000): r[a['set'],'post-filter of %d'%n].append(sum(m[i] for i in o[:n])>=10 and 1.0 or sum(m[i] for i in o[:n])/min(10,m.sum()))
for k,v in r.items(): print('%-9s %-24s recall@10 %.3f  least %.2f'%(k[0],k[1] or 'exact',np.mean(v),min(v)))
print('answers outside the pattern, or too few:',bad)
