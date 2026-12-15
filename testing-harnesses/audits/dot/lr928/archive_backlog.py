#!/usr/bin/env python3
from collections import Counter
from pathlib import Path
import hashlib
import json
import random
import statistics
import tarfile
root=Path(__file__).resolve().parents[1]

def archive(path,expected):
    with path.open('rb') as f:
        if hashlib.file_digest(f,'sha256').hexdigest()!=expected:
            raise ValueError('bad pinned archive: '+path.name)
    rows=[]
    with tarfile.open(path,'r|gz') as tar:
        for entry in tar:
            if not entry.isfile() or not 0<entry.size<=16*2**20:
                continue
            stream=tar.extractfile(entry)
            if stream is None:
                raise ValueError('incomplete archive member '+entry.name)
            with stream:
                h=hashlib.sha256()
                n=0
                while buf:=stream.read(65536):
                    n+=len(buf)
                    h.update(buf)
            if n!=entry.size:raise ValueError('short archive member '+entry.name)
            rows.append((h.digest(),n))
    return rows

def corpus(stage):
    lines=(root/stage/'SHA256SUMS').read_text().splitlines()
    return [(name,archive(root/stage/'fixture'/name,digest)) for digest,name in (l.split() for l in lines)]

def metrics(selected,counts,protected,shortest):
    chosen=Counter(d for _,d,_ in selected)
    sizes={d:n for _,d,n in selected}
    return {
      'oldest_cohort':sum(seq==shortest for seq,d,n in selected),
      'logical':sum(n for _,d,n in selected),
      'reclaim_whole_hash_proxy':sum(sizes[d] for d,c in chosen.items() if c==counts[d] and d not in protected),
    }

def run(c,family):
    protected={d for d,_ in c[-1][1]} # latest release held outside the eligible backlog
    result=[]
    for burst in (1,8):
        eligible=[(seq,d,n) for seq,(_,rows) in enumerate(c[:-1])
                    for _ in range(burst if seq==len(c)-2 else 1) for d,n in rows]
        counts=Counter(d for _,d,_ in eligible)
        logs={p:[] for p in ('random128','age512','ageAll')}
        for seed in range(24):
            shuffled=eligible.copy()
            random.Random(928000+seed).shuffle(shuffled)
            choices={
              'random128':shuffled[:128],
              'age512':sorted(shuffled[:512],key=lambda x:x[0])[:128],
              'ageAll':sorted(shuffled,key=lambda x:x[0])[:128],
            }
            for p,chosen in choices.items():
                if len(chosen)!=128:raise ValueError('fixture too small')
                logs[p].append(metrics(chosen,counts,protected,0))
        result.append({'family':family,'burst':burst,'rows':len(eligible),
                        'protected_whole_hashes':len(protected),
                        'median':{p:{k:statistics.median(row[k] for row in a)
                                  for k in a[0]} for p,a in logs.items()},
                        'more_reclaim_than_random':{p:sum(x['reclaim_whole_hash_proxy']>y['reclaim_whole_hash_proxy'] for x,y in zip(a,logs['random128'])) for p,a in logs.items()}})
    return result

allm=run(corpus('ma3434'),'curl')+run(corpus('ma3446'),'CMake')
print(json.dumps(allm,indent=2))
