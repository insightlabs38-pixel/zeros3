#!/usr/bin/env python3
"""Held-out damage and loss trials (FROZEN.md). usage: trials.py PIN NEW LABTEST TMP STORE_OUT... > raw/trials.jsonl
STORE_OUT holds store/ and oracle.json as F47's builder leaves them. One process at a time; the page cache is warm."""
import glob, json, os, random, shutil, socket, subprocess, sys, time
sys.path.insert(0, os.path.dirname(__file__))
import geometry as G
PIN, NEW, LAB, TMP = sys.argv[1:5]
os.makedirs(os.path.dirname(TMP), exist_ok=True)
CREDS = ['-access-key', 'AKIADF141PEERACCES01', '-secret-key', 'DF141PeerSecretKeyForRepairBench01234567']
DOMS = dict(d3=(3, 1), d4=(4, 2), d6=(6, 2), c1=(1, 0), c2=(2, 1))
def run(cmd, env=None):
    t = time.time(); err = open(os.path.join(os.path.dirname(TMP), 'stderr.txt'), 'w+')
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=err, env=env); out = p.stdout.read(); _, st, ru = os.wait4(p.pid, 0); err.seek(0)
    return os.waitstatus_to_exitcode(st), out.decode(errors='replace'), err.read()[-300:], dict(wall=round(time.time() - t, 3), cpu=round(ru.ru_utime + ru.ru_stime, 3), rss_mb=ru.ru_maxrss >> 10)
def add(a, b): return {k: max(a.get(k, 0), b[k]) if k == 'rss_mb' else round(a.get(k, 0) + b[k], 3) for k in b}
def packs(st): return sorted(glob.glob(st + '/packs/*.pack') + glob.glob(st + '/tiers/*/packs/*.pack'))
def alloc(d): return sum(os.stat(os.path.join(a, f)).st_blocks * 512 for a, _, fs in os.walk(d) for f in fs if f.endswith(('.zps', '.par')))
def inject(ps, damage, rnd):
    sizes = [os.path.getsize(p) for p in ps]; h = {}
    if damage.startswith('sec'):
        for _ in range(int(damage[3:])):
            x = rnd.randrange(sum(sizes))
            for i, s in enumerate(sizes):
                if x < s: break
                x -= s
            h.setdefault(i, set()).add(x // 4096 * 4096)
    else:
        n = int(damage[5:]) << 10; i = rnd.choices(range(len(ps)), sizes)[0]; off = rnd.randrange(0, max(1, sizes[i] - n)) // 4096 * 4096
        h[i] = set(range(off, min(sizes[i], off + n), 4096))
    for i, pages in h.items():
        with open(ps[i], 'r+b') as f:
            for o in pages: f.seek(o); f.write(rnd.randbytes(min(4096, sizes[i] - o)))
    return {i: (sizes[i], pg) for i, pg in h.items()}
def verdict(base, st):
    a, _, _, v = run([PIN, 'verify', '-store', st, '-deep', '-json'])
    _, o, e, _ = run([LAB, '-test.run', 'TestF47Check'], dict(os.environ, F47_STORE=st, F47_ORACLE=base + '/oracle.json'))
    try: bad = json.loads(o.split('\n')[0])
    except ValueError: bad = dict(bad=-1, roots=0, err=(o + e)[-200:])
    return dict(exact=a == 0 and bad['bad'] == 0, roots=bad['roots'], verify_s=v['wall'])
def peer_repair(url, st):
    tot = {}
    def r(*c):
        nonlocal tot
        a, o, e, s = run([PIN, *c]); tot = add(tot, s); return a, o
    _, rep = r('scrub', '-store', st)
    open(TMP + '/scrub.json', 'w').write(rep); r('repair', '-from', url, '-store', st, '-scrub-report', TMP + '/scrub.json', *CREDS)
    a, _ = r('repair', '-from', url, '-store', st, '-json', *CREDS); q = 0
    if a:
        for p in packs(st):
            if run([PIN, 'pack-parity', 'create', '-pack', p, '-sidecar', TMP + '/probe'])[0]: os.remove(p); q += 1
            elif os.path.exists(TMP + '/probe'): os.remove(TMP + '/probe')
        r('repair', '-from', url, '-store', st, '-json', *CREDS)
    return tot, dict(quarantined=q)
def emit(**k): print(json.dumps(k), flush=True)
for base in sys.argv[5:]:
    name = os.path.basename(base); src = base + '/store'; prep = base + '/prep'; shutil.rmtree(prep, ignore_errors=True); os.makedirs(prep + '/zs')
    ps = packs(src); size = sum(map(os.path.getsize, ps)); tot = {}
    for p in ps:
        a, _, e, s = run([PIN, 'pack-parity', 'create', '-pack', p, '-sidecar', f'{prep}/zs/{os.path.basename(p)[:-5]}.par']); assert a == 0, e; tot = add(tot, s)
    emit(exp='prep', store=name, arm='zspar1', packs=len(ps), pack_bytes=size, overhead=round(alloc(prep + '/zs') / size, 4), **tot)
    for arm in ('new', *DOMS):
        n, m = DOMS.get(arm, (0, 2)); d = f'{prep}/{arm}'; subprocess.check_call(['cp', '-a', src, d]); os.makedirs(d + '.dom')
        cmd = [NEW, 'protect', 'init', '-store', d, '-m', str(m)] + (['-allow-shared-device'] if n else [])
        for i in range(n): cmd += ['-domain', f'{d}.dom/{i}']
        a, _, e, _ = run(cmd); assert a == 0, e
        a, o, e, s = run([NEW, 'protect', 'sync', '-store', d]); assert a == 0, e + o
        emit(exp='prep', store=name, arm=arm, packs=len(ps), pack_bytes=size, overhead=round((alloc(d + '/protect') + alloc(d + '.dom')) / size, 4), mb_per_cpu_s=round(size / 1e6 / s['cpu']), **s)
    sk = socket.socket(); sk.bind(('127.0.0.1', 0)); port = sk.getsockname()[1]; sk.close()
    subprocess.check_call(['cp', '-a', src, prep + '/peer'])
    srv = subprocess.Popen([PIN, 'serve', '-store', prep + '/peer', '-addr', f'127.0.0.1:{port}', *CREDS], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); time.sleep(2)
    try:
        for damage in ('sec8', 'sec32', 'burst256', 'burst1024', 'loseall'):
            for seed in (301, 302):
                for arm in ('zspar1', 'new', 'peer') if damage != 'loseall' else (*DOMS, 'peer'):
                    if seed == 302 and (arm == 'peer' or damage == 'loseall'): continue
                    shutil.rmtree(TMP, ignore_errors=True); os.makedirs(TMP); st = TMP + '/store'; rnd = random.Random(seed); row = {}
                    subprocess.check_call(['cp', '-a', src if arm in ('zspar1', 'peer') else f'{prep}/{arm}', st]); ps = packs(st); want = True
                    if damage == 'loseall':
                        for p in ps: os.remove(p)
                        if arm in DOMS: # the copy must read the damaged copy of the domains
                            n, m = DOMS[arm]; subprocess.check_call(['cp', '-a', f'{prep}/{arm}.dom', TMP + '/dom'])
                            c = json.load(open(st + '/PROTECT.json'))
                            for i, x in enumerate(c['domains']): x['path'] = f'{TMP}/dom/{i}'
                            json.dump(c, open(st + '/PROTECT.json', 'w')); gone = rnd.sample(range(n), m); row['domains_lost'] = gone
                            for i in gone: shutil.rmtree(f'{TMP}/dom/{i}')
                    else:
                        hit = inject(ps, damage, rnd); f = G.zspar if arm == 'zspar1' else G.adaptive(512 << 10, 16, 16384)
                        row['packs_hit'] = len(hit); want = arm == 'peer' or all(G.ok(s, f(s)[0], pg) for s, pg in hit.values())
                    before = {p: open(p, 'rb').read() for p in ps} if not want else {}
                    if arm == 'zspar1':
                        tot, fails = {}, 0
                        for i in hit:
                            pid = os.path.basename(ps[i])[:-5]; t = ps[i].split('/tiers/')[1].split('/')[0] if '/tiers/' in ps[i] else 'hot'
                            a, _, e, s = run([PIN, 'pack-parity', 'install', '-store', st, '-tier', t, '-pack-id', pid, '-sidecar', f'{prep}/zs/{pid}.par']); tot = add(tot, s); fails += a != 0
                        row.update(refused=fails, **tot)
                    elif arm == 'peer':
                        tot, x = peer_repair(f'http://127.0.0.1:{port}', st); row.update(**x, **tot)
                    else:
                        a, o, e, s = run([NEW, 'protect', 'repair', '-store', st]); row.update(rc=a, **s)
                        try: r = json.loads(o)['repair']; row.update(refused=len(r.get('unrecoverable') or []), slices=r['slices_rebuilt'], rebuilt=len(r.get('rebuilt_lost_packs') or []), helper_mb=round(r['helper_bytes_read'] / 1e6, 2))
                        except ValueError: row.update(refused=-1, err=e)
                    v = verdict(base, st); same = arm != 'new' or want or all(open(p, 'rb').read() == before[p] for i, p in enumerate(ps) if not G.ok(*(lambda s, pg: (s, f(s)[0], pg))(*hit.get(i, (os.path.getsize(p), set())))))
                    emit(exp='trial', store=name, arm=arm, damage=damage, seed=seed, predicted=want, agrees=v['exact'] == want and same and (want or row.get('refused', 0) > 0), **v, **row)
    finally: srv.terminate(); srv.wait()
shutil.rmtree(TMP, ignore_errors=True)
