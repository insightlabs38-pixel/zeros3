#!/usr/bin/env python3
"""Holdout H3: concurrent publication and reclaim (frozen in HOLDOUT.md).

(a) local: serve with -maintenance gc -maintenance-keep-versions 1 -maintenance-interval 0; an overwrite-heavy f24c
    workload (8 workers), an explicit maintenance pass requested every 100 ms and the If-Match pinned reader run
    together for about 20 s; then the pruning-aware ledger oracle and verify -deep. Seeds 2403, 2404, 2405.
(b) remote: for 60 s three loops share one store and repository: (1) serve, PUT one new object into bucket h3x,
    stop, `remote backup create`; (2) `remote offload` then `remote collect -grace 0s`; (3) `remote backup release`
    of the oldest unreleased backup. At the end every backup that was created and not released must restore
    exactly (base ledger oracle plus every h3x object it should hold, by SHA-256); released ones may refuse but
    must never restore wrong bytes; refusals must be explicit."""
import os, sys, json, shutil, subprocess, threading, time, hashlib, random
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h3')
os.environ.setdefault('D3BASE', '19480')
os.environ.setdefault('PORT', '19483')
import lanes as L
import d3_remote as D

W = D.W
ZBIN = D.ZBIN
MIX = 'small:30,edit:30,medium:10,copy:10,delete:12,large:4,text:4'


def part_a(seed):
    base, bled = L.prep_base(ZBIN, W, 'abase', 2403, ops=40, nkeys=16, workers=4, mix=MIX)
    st = os.path.join(W, f'a{seed}.store')
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(base, st, symlinks=True)
    led = os.path.join(W, f'a{seed}.ledger')
    if os.path.exists(led):
        os.remove(led)
    log = os.path.join(W, f'a{seed}.serve.log')
    s = L.Serve(ZBIN, st, W, extra=['-maintenance', 'gc', '-maintenance-keep-versions', '1', '-maintenance-interval', '0'], log=log)
    assert s.up
    stop = os.path.join(W, f'a{seed}.stop')
    if os.path.exists(stop):
        os.remove(stop)
    rd = subprocess.Popen([L.F24C, '-endpoint', L.EP, '-ak', s.ak, '-sk', s.sk, 'read', '-b', 'f24', '-ledger', f'{bled},{led}', '-keys', '16',
                           '-dur', '300s', '-stopfile', stop, '-seed', str(seed)], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
    kicks = {'n': 0, 'accepted': 0}
    done = threading.Event()

    def kicker():
        while not done.is_set():
            r = L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=30)
            kicks['n'] += 1
            kicks['accepted'] += r.stdout.startswith('status=2')
            time.sleep(0.1)
    th = threading.Thread(target=kicker)
    th.start()
    t0 = time.time()
    wk = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', '120', '-keys', '16', '-workers', '8',
               '-idbase', str(4000000 + seed * 10000), '-prior', bled, '-mix', MIX, timeout=900)
    work_s = time.time() - t0
    time.sleep(1.0)
    done.set()
    th.join()
    open(stop, 'w').close()
    out, _ = rd.communicate(timeout=300)
    s.term()
    passes = sum(1 for l in open(log, errors='replace') if 'maintenance pass:' in l)
    failed = [l.strip()[-200:] for l in open(log, errors='replace') if 'maintenance pass failed' in l][:3]
    row = {'case': f'a-{seed}', 'work_s': round(work_s, 1), 'work': (wk.stdout.strip().splitlines() or [''])[-1][-160:], 'kicks': kicks,
           'passes': passes, 'pass_failures': failed, 'reader': (out or '').strip()[-300:]}
    row.update(L.check_store(ZBIN, st, W, [bled, led], pruned=True, histkeys=16))
    reader_bad = '"Bad":0' not in (out or '')
    row['reader_bad'] = reader_bad
    row['unsafe'] = bool(row.get('violations')) or row.get('open') != 'ok' or bool(row.get('verify_bad')) or reader_bad
    L.matrix_row(os.path.join(W, 'h3.matrix.jsonl'), row)
    print(json.dumps({k: row.get(k) for k in ('case', 'work_s', 'kicks', 'passes', 'pass_failures', 'open', 'violations', 'verify_bad', 'reader_bad', 'unsafe')}), flush=True)


def sha(b):
    return hashlib.sha256(b).hexdigest()


def part_b(secs=60):
    D.setup()
    D.fresh('off')
    s = L.Serve(ZBIN, D.STORE, W, env=D.ENV)
    L.c24(W, 'mkbucket', '-b', 'h3x', check=True)
    s.term()
    lock = threading.Lock()
    created, released, events = [], set(), []      # created: (idx, dest, backup_id, objects_upto)
    objs = {}                                        # idx -> sha
    stop = time.time() + secs

    def ev(kind, rc, out):
        with lock:
            events.append({'t': round(time.time() - (stop - secs), 2), 'op': kind, 'rc': rc, 'out': out[-160:]})

    def loop_create():
        i = 0
        while time.time() < stop:
            s = L.Serve(ZBIN, D.STORE, W, env=D.ENV)
            if not s.up:
                ev('serve', s.wait(5), 'serve did not start')
                time.sleep(0.2)
                continue
            body = random.Random(i).randbytes(3000 + i)
            p = os.path.join(W, 'obj.bin')
            open(p, 'wb').write(body)
            r = L.c24(W, 'raw', '-m', 'PUT', '-p', f'/h3x/o{i:04d}', '-body', p)
            s.term()
            ok = r.stdout.startswith('status=200')
            if ok:
                with lock:
                    objs[i] = sha(body)
            ev('put', 0 if ok else 1, r.stdout)
            dest = os.path.join(W, f'bk{i:04d}')
            shutil.rmtree(dest, ignore_errors=True)
            c = D.z('remote', 'backup', 'create', '-store', D.STORE, '-dest', dest)
            ev('create', c.returncode, c.stdout + c.stderr)
            if c.returncode == 0:
                bid = json.load(open(os.path.join(dest, 'BACKUP.json')))['backup_id']
                with lock:
                    created.append((i, dest, bid, sorted(objs)))
            i += 1

    def loop_reclaim():
        while time.time() < stop:
            o = D.z('remote', 'offload', '-store', D.STORE, '-apply', '-json')
            ev('offload', o.returncode, o.stdout + o.stderr)
            c = D.z('remote', 'collect', '-store', D.STORE, '-grace', '0s', '-apply', '-json')
            ev('collect', c.returncode, c.stdout + c.stderr)
            time.sleep(0.1)

    def loop_release():
        while time.time() < stop:
            with lock:
                cand = [c for c in created if c[2] not in released][:1]
            if cand and len([c for c in created if c[2] not in released]) > 1:
                r = D.z('remote', 'backup', 'release', '-store', D.STORE, '-id', cand[0][2], '-apply')
                ev('release', r.returncode, r.stdout + r.stderr)
                if r.returncode == 0:
                    with lock:
                        released.add(cand[0][2])
            time.sleep(0.5)
    ths = [threading.Thread(target=f) for f in (loop_create, loop_reclaim, loop_release)]
    for t in ths:
        t.start()
    for t in ths:
        t.join()
    json.dump(events, open(os.path.join(W, 'h3b.events.json'), 'w'), indent=0)
    summary = {}
    for e in events:
        k = f"{e['op']}:{'ok' if e['rc'] == 0 else 'refused'}"
        summary[k] = summary.get(k, 0) + 1
    unexplained = [e for e in events if e['rc'] != 0 and not e['out'].strip()]
    rows = []
    for idx, dest, bid, upto in created:
        v = D.z('remote', 'backup', 'verify', '-artifact', dest)
        res = D.restore_check(dest, f'h3b-{idx}')
        extra_ok = None
        if res['rc'] == 0:
            rs = os.path.join(W, f'rs-h3b-{idx}')
            sv = L.Serve(ZBIN, rs, W, env=D.ENV)
            extra_ok = True
            for j in upto:
                out = os.path.join(W, 'get.bin')
                if os.path.exists(out):
                    os.remove(out)
                L.c24(W, 'raw', '-m', 'GET', '-p', f'/h3x/o{j:04d}', '-o', out)
                if not os.path.exists(out) or sha(open(out, 'rb').read()) != objs.get(j):
                    extra_ok = False
            sv.term()
            shutil.rmtree(rs, ignore_errors=True)
        was_released = bid in released
        bad = (res['rc'] == 0 and (D.bad_oracle(res.get('oracle', {})) or extra_ok is False)) or (not was_released and (res['rc'] != 0 or v.returncode != 0))
        rows.append({'idx': idx, 'released': was_released, 'verify_rc': v.returncode, 'restore_rc': res['rc'],
                     'restore_out': res['out'][-120:], 'oracle_bad': D.bad_oracle(res.get('oracle', {})) if res['rc'] == 0 else None,
                     'h3x_exact': extra_ok, 'unsafe': bad})
    row = {'case': 'b-remote', 'secs': secs, 'ops': summary, 'unexplained_refusals': len(unexplained), 'backups': len(created),
           'released': len(released), 'final_status': D.status(), 'final_orphans': D.orphans(), 'per_backup': rows,
           'unsafe': any(r['unsafe'] for r in rows) or bool(unexplained)}
    L.matrix_row(os.path.join(W, 'h3.matrix.jsonl'), row)
    print(json.dumps(row)[:1500], flush=True)
    D.stop_all()


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    which = sys.argv[1:] or ['a', 'b']
    if 'a' in which:
        for seed in (2403, 2404, 2405):
            part_a(seed)
    if 'b' in which:
        part_b()
