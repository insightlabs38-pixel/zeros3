#!/usr/bin/env python3
"""X1 model: device write amplification of a real ZeroS3 file lifecycle (x1_trace.py) on flash with and without
host placement hints. A transparent model, not a device measurement: no FDP or ZNS hardware was available.

Flash: 16 KiB pages; reclaim units (RU: erase block / FDP reclaim unit / zone) of R pages; physical space = logical
space * (1 + OP); logical space = peak live bytes / fill. Host writes go, in the order the files were written (mtime
within a step), to the open RU of their handle; a deleted file's pages are invalidated at once (the store is mounted
with discard). When free RUs fall to the reserve, greedy GC picks the RU with the fewest valid pages and copies them
to a GC RU (its own handle). WA = (host pages + GC copies) / host pages.
Handles: single (one write point: a conventional SSD); origin (3 handles the engine knows: files written by ingest,
files written by maintenance, small metadata: journal, segments and other non-pack files); oracle (by the file's
actual remaining lifetime: dies within 1, 4 epochs, later; an upper bound nobody knows when writing).
zns: origin handles, no device GC; an RU is reset when all its pages are dead; reports space amplification
(RUs holding any live page * R / live pages) at each epoch end instead of WA.
Falsifiers: real RU sizes and isolation (WARP: initial vs persistent isolation differ by device), file system
allocation (ext4 may interleave files), delayed or batched discard, metadata write traffic of the file system itself,
and the virtio disk here exposes no FTL: the trace is real, the device is a model.
Scale: COPIES independent copies of the trace share one device, interleaved step by step (several stores, or one
larger one, on a device whose RUs are large against a pack): the pack sizes stay real, the device grows.
usage: x1_model.py TRACE.jsonl [COPIES]"""
import json, sys, collections, math

PAGE = 16 << 10
steps = [json.loads(l) for l in open(sys.argv[1])]
COPIES = int(sys.argv[2]) if len(sys.argv) > 2 else 1
if COPIES > 1:
    for s_ in steps:
        s_['files'] = [[f'c{c}/' + path if not path.startswith('packs/') else f'packs/c{c}-' + path[6:], size, alloc, mtime + c, ino * 64 + c]
                       for c in range(COPIES) for path, size, alloc, mtime, ino in s_['files']]

# ---- events from listings -------------------------------------------------------------------------------------------
# A file is (path, inode). Born when first listed; its pages are written at that step, grown pages when it grows; dead
# when no longer listed. Order within a step: by mtime.
files = {}  # key -> dict(pages, born_step, dead_step, origin)
events = []  # (step_index, mtime, kind, key, pages)
prev = {}
for i, s in enumerate(steps):
    cur = {}
    for path, size, alloc, mtime, ino in s['files']:
        if path.endswith('LOCK') or '/tmp/' in path or path.startswith('tmp/'):
            continue
        k = (path, ino)
        pages = max(1, math.ceil(max(size, alloc) / PAGE)) if size > 0 else 0
        cur[k] = (pages, mtime)
        meta = not (path.startswith('packs/') and path.endswith('.pack'))
        if k not in prev:
            origin = 'meta' if meta else ('maint' if s['step'] == 'maintenance' else 'ingest')
            files[k] = {'born': i, 'dead': None, 'origin': origin, 'epoch': s['epoch']}
            events.append((i, mtime, 'w', k, pages))
        elif pages > prev[k][0]:
            events.append((i, mtime, 'w', k, pages - prev[k][0]))
    for k in prev:
        if k not in cur:
            files[k]['dead'] = i
            events.append((i, 0, 'd', k, 0))  # deletes of a step before its writes (space first)
    prev = cur
events.sort(key=lambda e: (e[0], e[2] != 'd', e[1]))
nsteps = len(steps)
# peak live pages from listings
peak = 0
for s in steps:
    t = 0
    for path, size, alloc, mtime, ino in s['files']:
        if size > 0 and not path.endswith('LOCK'):
            t += math.ceil(max(size, alloc) / PAGE)
    peak = max(peak, t)

def life_class(k):
    f = files[k]
    if f['dead'] is None:
        return 'long'
    d = steps[f['dead']]['epoch'] - steps[f['born']]['epoch']
    return 'short' if d <= 1 else ('mid' if d <= 4 else 'long')

# Online-only predictor. Features and labels at birth depend on preceding listings,
# not files[k]['dead'], future size, or the oracle's life_class.
def canonical(k):
    p,ino=k
    if COPIES==1:return k
    if p.startswith('packs/c'):
        p='packs/'+p.split('-',1)[1]
    else:p=p.split('/',1)[1]
    return p,ino//64
def features(k,pages,i):
    p=k[0];kind=p.split('/',1)[0]
    origin=('maint' if steps[i]['step']=='maintenance' else 'ingest') if p.startswith('packs/') and p.endswith('.pack') else 'meta'
    size=max(0,pages).bit_length()//2
    return ((origin,kind,size),(origin,kind),(origin,),('all',))
def causal_labels(max_step=None):
    history=collections.defaultdict(lambda:collections.Counter())
    weighted=collections.defaultdict(lambda:collections.Counter())
    active={};trained=set();pred={};births={};seen=set();birth_pages={}
    es=collections.defaultdict(list)
    for i,mt,kind,k,n in events:
        if max_step is not None and i>=max_step:break
        # One canonical clone of the same actual lifecycle, not synthetic replicas.
        if COPIES>1 and not (k[0].startswith('c0/') or k[0].startswith('packs/c0-')):continue
        es[i].append((kind,canonical(k),n))
    def learn(k,label):
        if k in trained:return
        born,pages,keys=active[k]
        for f in keys:
            history[f][label]+=1
            weighted[f][label]+=max(1,pages)
        trained.add(k)
    def choose(keys,bytes_weight):
        for f in keys:
            if sum(history[f].values())>=5:
                h=weighted[f] if bytes_weight else history[f]
                return max(('long','mid','short'),key=lambda c:h[c])
        return 'long'
    for i in sorted(es):
        # Only survival actually observed through the previous listing counts.
        prev_epoch=steps[i-1]['epoch'] if i else -1
        for k,(born,pages,keys) in active.items():
            if prev_epoch-steps[born]['epoch']>4:learn(k,'long')
        fresh={}
        for kind,k,n in es[i]:
            if kind=='w' and k not in seen and k not in fresh:
                keys=features(k,n,i);fresh[k]=(i,n,keys)
                pred[k]=(choose(keys,False),choose(keys,True));births[k]=i;birth_pages[k]=n
        # Evidence from current snapshot only available for future decisions.
        for kind,k,n in es[i]:
            if kind=='d' and k in active:
                age=steps[i]['epoch']-steps[active[k][0]]['epoch']
                learn(k,'short' if age<=1 else 'mid' if age<=4 else 'long');active.pop(k)
        for k,state in fresh.items():
            seen.add(k);active[k]=state
    return pred,births,birth_pages
causal,causal_birth,causal_pages=causal_labels()
prefix,_,_=causal_labels(24)
assert prefix=={k:v for k,v in causal.items() if causal_birth[k]<24},'prefix changed by later events'
# Truth for temporal validation is computed separately, never used by predictor.
known=[]
for k,f in files.items():
    q=canonical(k)
    if COPIES>1 and not (k[0].startswith('c0/') or k[0].startswith('packs/c0-')):continue
    if q not in causal or steps[f['born']]['epoch']<12:continue
    if f['dead'] is None and steps[-1]['epoch']-steps[f['born']]['epoch']<=4:continue
    known.append((q,life_class(k)))
print(json.dumps({'causal_prefix_invariant':True,'known_holdout_births':len(known),'known_holdout_pages':sum(causal_pages[q] for q,_ in known),'predictions':{name:{'count_accuracy':sum(causal[q][j]==z for q,z in known)/max(1,len(known)),'page_accuracy':sum(causal_pages[q] for q,z in known if causal[q][j]==z)/max(1,sum(causal_pages[q] for q,_ in known)),'confusion':dict(collections.Counter(z+'->'+causal[q][j] for q,z in known))} for j,name in enumerate(('causal_count','causal_bytes'))}}))

def simulate(policy, ru_frac, op=0.07, fill=float(__import__("os").environ.get("FILL", "0.8")), reserve=2):
    logical = math.ceil(peak / fill)
    R = max(16, int(logical * ru_frac))
    nru = math.ceil(logical * (1 + op) / R)
    valid = [0] * nru            # valid pages per RU
    owner = [dict() for _ in range(nru)]  # RU -> {file key: pages}
    free = list(range(nru))
    openru = {}                  # handle -> [ru, used]
    where = collections.defaultdict(dict)  # file -> {ru: pages}
    host = gc = 0
    sealed = set()
    def handle(k):
        if policy == 'single':
            return 'h'
        if policy == 'oracle':
            return life_class(k)
        if policy in ('causal_count','causal_bytes'):
            return causal[canonical(k)][policy=='causal_bytes']
        return files[k]['origin']
    def alloc_page(h, k, n):
        nonlocal gc
        while n > 0:
            if h not in openru or openru[h][1] == R:
                if h in openru:
                    sealed.add(openru[h][0])
                if policy != 'zns':
                    while len(free) <= reserve:
                        collect()
                if not free:
                    raise RuntimeError('device full')
                openru[h] = [free.pop(0), 0]
            ru, used = openru[h]
            take = min(n, R - used)
            openru[h][1] += take
            valid[ru] += take
            owner[ru][k] = owner[ru].get(k, 0) + take
            where[k][ru] = where[k].get(ru, 0) + take
            n -= take
    def collect():
        nonlocal gc
        cands = [r for r in sealed]
        if not cands:
            raise RuntimeError('nothing to collect')
        v = min(cands, key=lambda r: valid[r])
        sealed.discard(v)
        moved = list(owner[v].items())
        valid[v] = 0
        owner[v] = {}
        for k, n in moved:
            where[k].pop(v, None)
        free.append(v)
        for k, n in moved:
            gc += n
            alloc_page('gc', k, n)
    def delete(k):
        for ru, n in where.pop(k, {}).items():
            valid[ru] -= n
            owner[ru].pop(k, None)
            if policy == 'zns' and valid[ru] == 0 and ru in sealed:
                sealed.discard(ru); free.append(ru)
    samples = []
    last_step = -1
    for i, mt, kind, k, n in events:
        if i != last_step and last_step >= 0 and policy == 'zns' and steps[last_step]['step'] == 'maintenance':
            live = sum(valid)
            used = sum(1 for r in range(nru) if valid[r] > 0)
            samples.append(used * R / max(1, live))
        last_step = i
        if kind == 'd':
            delete(k)
        else:
            host += n
            try:
                alloc_page(handle(k), k, n)
            except RuntimeError as e:
                return {'policy': policy, 'ru_frac': ru_frac, 'R_pages': R, 'nru': nru, 'error': str(e), 'host_pages': host}
    r = {'policy': policy, 'ru_frac': ru_frac, 'ru_mib': round(R * PAGE / 2**20, 1), 'nru': nru, 'host_mb': round(host * PAGE / 1e6), 'gc_mb': round(gc * PAGE / 1e6),
         'wa': round((host + gc) / host, 3)}
    if policy == 'zns':
        r['space_amp_median'] = round(sorted(samples)[len(samples) // 2], 2) if samples else None
        r['space_amp_max'] = round(max(samples), 2) if samples else None
    return r

print(json.dumps({'steps': nsteps, 'files': len(files), 'peak_live_mb': round(peak * PAGE / 1e6),
                  'origins': collections.Counter(f['origin'] for f in files.values()),
                  'life': collections.Counter(life_class(k) for k in files)}))
for frac in [float(x) for x in (sys.argv[3].split(',') if len(sys.argv) > 3 else ['0.00390625', '0.015625', '0.0625'])]:
    for pol in ('single', 'origin', 'oracle', 'causal_count', 'causal_bytes', 'zns'):
        print(json.dumps(simulate(pol, frac)))
