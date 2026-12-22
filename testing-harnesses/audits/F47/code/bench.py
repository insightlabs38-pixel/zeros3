#!/usr/bin/env python3
"""F47 repair/protection bench on built stores (CLI level, one process per step, run sequentially).

bench.py prep  STORE_OUT SCHEME...        build protection for the final store under STORE_OUT/prep/<scheme>
bench.py trial STORE_OUT SCHEME DAMAGE SEED...   damage a copy, repair, verify (pin binary), oracle check

Schemes: none | zspar1 | peer | L<k>m<m>[s<sliceKiB>] (local) | D<n>k<k>m<m>[s<sliceKiB>] (n domain dirs)
Damage:  sec<N> (N random 4 KiB sectors over pack bytes) | burst<KiB> (contiguous zeroed run in one pack)
         lose1 (one pack file deleted) | loseall+dom (every pack file and one protection domain deleted)
Rows (JSON) go to stdout. Timings are rusage of the child (CPU, max RSS, block I/O) and wall clock; the page
cache is warm (copies were just written): device block counts understate cold-cache reads.
"""
import json, os, random, resource, shutil, subprocess, sys, time, glob, signal, socket

PIN = '/home/user/f47bin/zeros3-pin'
CAND = '/home/user/f47bin/zeros3-fold'
LAB = '/home/user/f47bin/f47lab-fold.test'
TRIAL = '/home/user/data/trial'


def run(cmd, env=None):
    t0 = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env)
    out, err = b'', b''
    out, err = p.communicate()
    _, status, ru = os.wait4(p.pid, 0) if False else (None, p.returncode, None)
    wall = time.time() - t0
    return p.returncode, out.decode(errors='replace'), err.decode(errors='replace'), wall


def run_ru(cmd, env=None):
    """Run and return (rc, stdout, stderr, stats) with child rusage."""
    t0 = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env)
    outb, errb = [], []
    import threading
    def rd(src, dst):
        dst.append(src.read())
    th = [threading.Thread(target=rd, args=(p.stdout, outb)), threading.Thread(target=rd, args=(p.stderr, errb))]
    for x in th:
        x.start()
    _, status, ru = os.wait4(p.pid, 0)
    for x in th:
        x.join()
    wall = time.time() - t0
    rc = os.waitstatus_to_exitcode(status)
    st = {'wall_s': round(wall, 4), 'cpu_s': round(ru.ru_utime + ru.ru_stime, 4), 'maxrss_kb': ru.ru_maxrss,
          'inblock': ru.ru_inblock, 'oublock': ru.ru_oublock}
    return rc, b''.join(outb).decode(errors='replace'), b''.join(errb).decode(errors='replace'), st


def add(a, b):
    if not a:
        return dict(b)
    return {k: (a[k] + b[k] if k != 'maxrss_kb' else max(a[k], b[k])) for k in a}


def packs(store):
    out = []
    for d in [os.path.join(store, 'packs')] + glob.glob(os.path.join(store, 'tiers', '*', 'packs')):
        for f in sorted(glob.glob(os.path.join(d, '*.pack'))):
            if not os.path.exists(f[:-5] + '.remote'):
                out.append(f)
    return out


def parse_scheme(s):
    if s[0] in 'LD':
        import re
        m = re.fullmatch(r'([LD])(\d+)?k?(\d+)m(\d+)(?:s(\d+))?', s)
        if s[0] == 'L':
            m = re.fullmatch(r'L(\d+)m(\d+)(?:s(\d+))?', s)
            return {'mode': 'L', 'n': 0, 'k': int(m.group(1)), 'm': int(m.group(2)), 'slice': int(m.group(3) or 64) << 10}
        m = re.fullmatch(r'D(\d+)k(\d+)m(\d+)(?:s(\d+))?', s)
        return {'mode': 'D', 'n': int(m.group(1)), 'k': int(m.group(2)), 'm': int(m.group(3)), 'slice': int(m.group(4) or 64) << 10}
    return {'mode': s}


REMOTE_URL = None  # set when the store has offloaded packs: a lab remote served for the run


def copytree(src, dst):
    if os.path.exists(dst):
        shutil.rmtree(dst)
    subprocess.check_call(['cp', '-a', src, dst])
    rj = os.path.join(dst, 'REMOTE.json')
    if REMOTE_URL and os.path.exists(rj):
        cfg = json.load(open(rj))
        cfg['endpoint'] = REMOTE_URL
        json.dump(cfg, open(rj, 'w'), indent=2)


def serve_remote(out):
    """Serve STORE_OUT/remote (the build's lab remote) and point copies at it."""
    global REMOTE_URL
    rd = os.path.join(out, 'remote')
    if not os.path.isdir(rd):
        return None
    port = free_port()
    ak, sk = 'AKIAF47LABREMOTEACC1', 'F47LabRemoteSecretKeyForZeroS3Tests012345'
    os.environ['ZEROS3_REMOTE_ACCESS_KEY_ID'], os.environ['ZEROS3_REMOTE_SECRET_ACCESS_KEY'] = ak, sk
    p = subprocess.Popen([PIN, 'serve', '-store', rd, '-addr', f'127.0.0.1:{port}', '-access-key', ak, '-secret-key', sk],
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(1.5)
    REMOTE_URL = f'http://127.0.0.1:{port}'
    return p


def prep(out, scheme):
    base = os.path.join(out, 'store')
    pd = os.path.join(out, 'prep', scheme)
    if os.path.exists(pd):
        shutil.rmtree(pd)
    os.makedirs(pd)
    sc = parse_scheme(scheme)
    row = {'exp': 'prep', 'store': out, 'scheme': scheme}
    pb = sum(os.path.getsize(p) for p in packs(base))
    row['pack_bytes'] = pb
    if sc['mode'] == 'zspar1':
        sd = os.path.join(pd, 'zspar1')
        os.makedirs(sd)
        tot = {}
        for p in packs(base):
            rc, o, e, st = run_ru([PIN, 'pack-parity', 'create', '-pack', p, '-sidecar', os.path.join(sd, os.path.basename(p)[:-5] + '.par')])
            assert rc == 0, e
            tot = add(tot, st)
        row.update(tot)
        row['set_bytes'] = sum(os.path.getsize(f) for f in glob.glob(sd + '/*'))
    elif sc['mode'] in ('L', 'D'):
        st_dir = os.path.join(pd, 'store')
        copytree(base, st_dir)
        cmd = [CAND, 'protect', 'init', '-store', st_dir, '-k', str(sc['k']), '-m', str(sc['m']), '-slice', str(sc['slice'])]
        for i in range(sc['n']):
            cmd += ['-domain', os.path.join(pd, 'dom', f'd{i}')]
        rc, o, e, _ = run_ru(cmd)
        assert rc == 0, e
        rc, o, e, st = run_ru([CAND, 'protect', 'sync', '-store', st_dir])
        assert rc == 0, e
        row.update(st)
        r = json.loads(o)
        row['encoded'] = r['encoded']
        rc, o, e, _ = run_ru([CAND, 'protect', 'status', '-store', st_dir])
        row['status'] = json.loads(o)
        row['set_bytes'] = row['status']['set_bytes']
    row['overhead'] = round(row.get('set_bytes', 0) / pb, 5) if pb else 0
    print(json.dumps(row), flush=True)


def inject(store, damage, seed):
    rnd = random.Random(seed)
    ps = packs(store)
    sizes = [os.path.getsize(p) for p in ps]
    info = {'damage': damage, 'seed': seed}
    if damage.startswith('sec'):
        n = int(damage[3:])
        total = sum(sizes)
        hits = []
        for _ in range(n):
            x = rnd.randrange(total)
            for p, s in zip(ps, sizes):
                if x < s:
                    off = (x // 4096) * 4096
                    with open(p, 'r+b') as f:
                        f.seek(off)
                        f.write(rnd.randbytes(min(4096, s - off)))
                    hits.append([os.path.basename(p)[:12], off])
                    break
                x -= s
        info['hits'] = len(hits)
        info['packs_hit'] = len({h[0] for h in hits})
    elif damage.startswith('burst'):
        n = int(damage[5:]) << 10
        cand = [(p, s) for p, s in zip(ps, sizes) if s >= 4 * n]
        if not cand:
            cand = [max(zip(ps, sizes), key=lambda x: x[1])]
        p, s = rnd.choice(cand)
        off = rnd.randrange(0, max(1, s - n)) // 4096 * 4096
        with open(p, 'r+b') as f:
            f.seek(off)
            f.write(bytes(min(n, s - off)))
        info.update(pack=os.path.basename(p)[:12], pack_size=s, off=off, burst=n)
    elif damage == 'lose1':
        p = rnd.choice(ps)
        os.remove(p)
        info.update(pack=os.path.basename(p)[:12], pack_size=os.path.getsize(p) if os.path.exists(p) else None)
    elif damage.startswith('loseall'):
        for p in ps:
            os.remove(p)
        info['packs_lost'] = len(ps)
    else:
        raise SystemExit('unknown damage ' + damage)
    return info


def free_port():
    s = socket.socket()
    s.bind(('127.0.0.1', 0))
    p = s.getsockname()[1]
    s.close()
    return p


def trial(out, scheme, damage, seed, peer_url=None):
    sc = parse_scheme(scheme)
    pd = os.path.join(out, 'prep', scheme)
    if os.path.exists(TRIAL):
        shutil.rmtree(TRIAL)
    os.makedirs(TRIAL)
    store = os.path.join(TRIAL, 'store')
    if sc['mode'] in ('L', 'D'):
        copytree(os.path.join(pd, 'store'), store)
        if sc['mode'] == 'D':
            copytree(os.path.join(pd, 'dom'), os.path.join(TRIAL, 'dom'))
            cfg = json.load(open(os.path.join(store, 'PROTECT.json')))
            cfg['domains'] = [os.path.join(TRIAL, 'dom', f'd{i}') for i in range(sc['n'])]
            json.dump(cfg, open(os.path.join(store, 'PROTECT.json'), 'w'))
    else:
        copytree(os.path.join(out, 'store'), store)
    info = inject(store, damage, seed)
    if damage.endswith('+dom') and sc['mode'] == 'D':
        lost = random.Random(seed).randrange(sc['n'])
        shutil.rmtree(os.path.join(TRIAL, 'dom', f'd{lost}'))
        info['domain_lost'] = lost
    row = {'exp': 'trial', 'store': out, 'scheme': scheme, **info}
    rep = {}
    if sc['mode'] == 'zspar1':
        tot, fails = {}, 0
        restored = 0
        for p in packs(os.path.join(out, 'store')):
            pid = os.path.basename(p)[:-5]
            side = os.path.join(pd, 'zspar1', pid + '.par')
            t = 'hot'
            m = p.split('/tiers/')
            if len(m) > 1:
                t = m[1].split('/')[0]
            live = p.replace(os.path.join(out, 'store'), store)
            if not os.path.exists(live):
                fails += 1
                continue
            rc, o, e, st = run_ru([PIN, 'pack-parity', 'install', '-store', store, '-tier', t, '-pack-id', pid, '-sidecar', side])
            tot = add(tot, st)
            if rc != 0:
                fails += 1
            else:
                try:
                    restored += json.loads(o).get('restored_blocks', 0)
                except Exception:
                    pass
        rep = {'restored_blocks': restored, 'packs_failed': fails}
        row.update(tot)
    elif sc['mode'] in ('L', 'D'):
        rc, o, e, st = run_ru([CAND, 'protect', 'repair', '-store', store])
        row.update(st)
        try:
            r = json.loads(o)
            rep = {**r['repair'], 'repair_ms': r['repair_ms'], 'verify_ms': r['verify_ms']}
        except Exception:
            rep = {'error': e[-300:]}
    elif sc['mode'] == 'peer':
        # The incumbent's full procedure: physical scrub; record-level in-place repair from the scrub report
        # (local alternates, then the peer); content-level peer repair (presence/deep scan, fetch by digest,
        # full deep verify); a pack whose own layout is unreadable is quarantined by the operator and the
        # content repair rerun (counted as quarantined).
        creds = ['-access-key', 'AKIAF47PEERACCESS001', '-secret-key', 'F47PeerSecretKeyForRepairBench0123456789']
        tot = {}
        rc, o, e, st = run_ru([PIN, 'scrub', '-store', store])
        tot = add(tot, st)
        rep = {}
        try:
            sr = json.loads(o)
        except Exception:
            sr = {'issue_count': -1}
        rep['scrub_issues'] = sr.get('issue_count')
        if sr.get('issue_count', 0) > 0:
            rp = os.path.join(TRIAL, 'scrub.json')
            open(rp, 'w').write(o)
            rc, o2, e2, st = run_ru([PIN, 'repair', '-from', peer_url, '-store', store, '-scrub-report', rp] + creds)
            tot = add(tot, st)
            try:
                rep['scrub_repair'] = json.loads(o2)
            except Exception:
                rep['scrub_repair'] = (o2 + e2)[-200:]
        def content():
            rc, o, e, st = run_ru([PIN, 'repair', '-from', peer_url, '-store', store, '-json'] + creds)
            try:
                r = json.loads(o)
                return st, {k: r.get(k) for k in ('bad_chunks', 'repaired', 'payload_fetched', 'bad_manifests', 'manifests_repaired', 'scan', 'post_repair_ok')}
            except Exception:
                return st, {'error': (o + e)[-300:]}
        st, rep['content'] = content()
        tot = add(tot, st)
        if not rep['content'].get('post_repair_ok'):
            q = 0
            for p in packs(store):
                rc, o, e, _ = run_ru([PIN, 'pack-parity', 'create', '-pack', p, '-sidecar', os.path.join(TRIAL, 'probe.par')])
                if os.path.exists(os.path.join(TRIAL, 'probe.par')):
                    os.remove(os.path.join(TRIAL, 'probe.par'))
                if rc != 0:  # the pack does not verify: quarantine it
                    os.makedirs(os.path.join(TRIAL, 'quarantine'), exist_ok=True)
                    shutil.move(p, os.path.join(TRIAL, 'quarantine'))
                    q += 1
            rep['quarantined'] = q
            if q:
                st, rep['content2'] = content()
                tot = add(tot, st)
        row.update(tot)
    row['rep'] = rep
    rc, o, e, st = run_ru([PIN, 'verify', '-store', store, '-deep', '-json'])
    row['pin_verify_ok'] = rc == 0
    row['pin_verify_s'] = st['wall_s']
    env = dict(os.environ, F47_STORE=store, F47_ORACLE=os.path.join(out, 'oracle.json'))
    rc, o, e, _ = run_ru([LAB, '-test.run', 'TestF47Check'], env=env)
    try:
        row['oracle'] = json.loads(o.strip().split('\n')[0])
        row['oracle'].pop('store', None)
    except Exception:
        row['oracle'] = {'error': (o + e)[-200:]}
    row['exact'] = row['pin_verify_ok'] and row['oracle'].get('bad') == 0
    print(json.dumps(row), flush=True)


if __name__ == '__main__':
    cmd = sys.argv[1]
    rsrv = serve_remote(sys.argv[2])
    import atexit
    if rsrv:
        atexit.register(lambda: (rsrv.terminate(), rsrv.wait()))
    if cmd == 'prep':
        for s in sys.argv[3:]:
            prep(sys.argv[2], s)
    elif cmd == 'trial':
        out, schemes, damages, seeds = sys.argv[2], sys.argv[3].split(','), sys.argv[4].split(','), [int(x) for x in sys.argv[5].split(',')]
        peer = None
        if 'peer' in schemes:
            pdir = os.path.join(out, 'prep', 'peer', 'store')
            if not os.path.exists(pdir):
                os.makedirs(os.path.dirname(pdir), exist_ok=True)
                copytree(os.path.join(out, 'store'), pdir)
            port = free_port()
            env = dict(os.environ, AWS_ACCESS_KEY_ID='AKIAF47PEERACCESS001', AWS_SECRET_ACCESS_KEY='F47PeerSecretKeyForRepairBench0123456789')
            peer = subprocess.Popen([PIN, 'serve', '-store', pdir, '-addr', f'127.0.0.1:{port}', '-access-key', 'AKIAF47PEERACCESS001', '-secret-key', 'F47PeerSecretKeyForRepairBench0123456789'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
            time.sleep(1.5)
            peer_url = f'http://127.0.0.1:{port}'
        try:
            for seed in seeds:
                for d in damages:
                    for s in schemes:  # interleaved: every scheme sees the same damage seed back to back
                        if s.startswith('D') and d == 'lose1':
                            pass
                        trial(out, s, d, seed, peer_url if peer else None)
        finally:
            if peer:
                peer.terminate()
                peer.wait()
