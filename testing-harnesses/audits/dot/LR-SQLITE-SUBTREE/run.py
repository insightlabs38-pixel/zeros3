from collections import OrderedDict
import hashlib
import json
from pathlib import Path
import random
import sqlite3
import zlib

P = Path(__file__).resolve().parent
ROOT = P.parent
PINS = {
    'dense-512': 'f4f40d784781f460f62e9c94daecd8ffa1a8ccd08714bfedf2f804470083e34f',
    'overflow-4096':'666c69a05f5b9ce1e919b5439da1ef5561bcac439dae9c980e0c3ef08b61faed',
}


def page_entries(file):
    raw = file.read_bytes()
    sha = hashlib.sha256(raw).hexdigest()
    assert sha == PINS[file.stem], (file, sha)
    ps = int.from_bytes(raw[16:18], 'big')
    ps = 65536 if ps == 1 else ps
    assert len(raw) % ps == 0
    slabs = [raw[x:x+ps] for x in range(0,len(raw),ps)]
    keys = [hashlib.sha256(x).digest() for x in slabs]
    exact = {k: p for k,p in zip(keys, slabs)}
    assert b''.join(exact[k] for k in keys) == raw
    # Monotonic, deterministic ledger: identical compressed size for every arm.
    prices = {k: min(len(v),len(zlib.compress(v,1)))+46 for k,v in exact.items()}
    with sqlite3.connect(f'file:{file}?mode=ro', uri=True) as c:
        assert c.execute('pragma integrity_check').fetchone() == ('ok',)
        named = c.execute('select pageno,name,path,pagetype from dbstat order by name,path,pageno').fetchall()
    at = {pg-1: (tree,path,typ) for pg,tree,path,typ in named}
    assert len(at) == len(named)
    return sha,ps,keys,prices,at


def packs(order, prices, target):
    result = {}
    sizes = [0]
    for key in order:
        if key in result:
            continue
        n = prices[key]
        if sizes[-1] and sizes[-1]+n>target:
            sizes.append(0)
        result[key] = len(sizes)-1
        sizes[-1] += n
    assert set(result)==set(prices)
    assert sum(sizes)==sum(prices.values())
    return result,sizes


def traces(keys, at):
    seq = list(range(len(keys)))
    trees = {}
    for pg,(name,path,typ) in at.items():
        trees.setdefault(name,[]).append(pg)
    # Largest real tree gives enough groups for spatial and sparse controls.
    same = max(trees.values(), key=len)
    no_tree = sorted(set(seq)-set(at))
    rnd = random.Random(924174)
    result = {
        'file-sequential': [seq[i:i+64] for i in range(0,len(seq)-64,64)][:300],
        'subtree-interval': [same[i:i+64] for i in range(0,len(same)-64,64)][:300],
        'same-tree-points': [rnd.sample(same,64) for _ in range(300)],
        'uniform-file-points': [rnd.sample(seq,64) for _ in range(300)],
        'mixed': [rnd.sample(seq,16)+same[i:i+48] for i in range(0,len(same)-48,48)][:300],
    }
    if len(no_tree)>=64:
        result['unclassified-points']=[rnd.sample(no_tree,64) for _ in range(80)]
    return result


def stats(keys, layout, trace):
    demand = []
    lru = OrderedDict()
    misses = 0
    for pages in trace:
        access = [layout[keys[i]] for i in pages]
        demand.append(len(set(access)))
        for a in access:
            if a in lru:
                lru.move_to_end(a)
            else:
                misses += 1
                if len(lru)==4:
                    lru.popitem(last=False)
                lru[a] = None
    demand.sort()
    return sum(demand), demand[(len(demand)*95-1)//100], misses


for name in PINS:
    sha,ps,keys,prices,at = page_entries(ROOT/'ma967'/'data'/f'{name}.db')
    print(json.dumps({'kind':'fixture','name':name,'sha256':sha,'page':ps,
                      'classified':len(at),'all':len(keys),'unique':len(prices),
                      'sqlite':sqlite3.sqlite_version}))
    dfs = sorted(range(len(keys)), key=lambda k: (0, at[k]) if k in at else (1, ('', f'{k:016x}', '')))
    by_one = traces(keys, at)
    for size in (128<<10,1<<20,32<<20):
        for label, order in [
            ('physical',keys),
            ('digest',sorted(prices)),
            ('btree-dfs',[keys[i] for i in dfs]),
        ]:
            layout,p = packs(order,prices,size)
            for lane,tr in by_one.items():
                total,p95,lru = stats(keys,layout,tr)
                print(json.dumps({'kind':'model','fixture':name,'arm':label,'lane':lane,
                                  'target':size,'requests':len(tr),'packs':len(p),
                                  'unique_per_request_sum':total,'pack_p95':p95,'four_pack_lru_misses':lru}))
