#!/usr/bin/env python3
"""Holdout H5: older-reader refusal after DF49 recovery events (frozen in HOLDOUT.md).

Stores: quarantine (a torn tail appended to the journal, injected, then a DF49 owner open quarantines it),
ckpt (a DF49 v4 namespace checkpoint), remote (managed repository with offloaded packs; the loopback endpoint
runs), sealed (DF49 online maintenance sealed journal history). For each, zeros3-df48 and zeros3-df39 each get a
fresh copy: serve plus the full ledger read (every key, ranges, history), verify, gc dry run and gc -apply where
the dry run does not refuse; then DF49 reopens the same copy and runs the ledger oracle and verify -deep."""
import os, sys, shutil, json, re, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h5')
os.environ.setdefault('D3BASE', '19460')
os.environ.setdefault('PORT', '19463')
import lanes as L
import d3_remote as D

W = D.W
NEW = '/home/user/bin/zeros3-df49'
OLD = {'df48': '/home/user/bin/zeros3-df48', 'df39': '/home/user/bin/zeros3-df39'}
OUT = os.path.join(W, 'h5.matrix.jsonl')


def tail(log, n=3):
    try:
        return ' | '.join(l[-220:] for l in open(log, errors='replace').read().splitlines()[-n:])
    except OSError:
        return ''


def run_old(name, xbin, st, ledgers, env):
    row = {}
    log = os.path.join(W, f'old-{name}.log')
    if os.path.exists(log):
        os.remove(log)
    s = L.Serve(xbin, st, W, env=env, log=log)
    if s.up:
        args = ['check', '-ledger', ','.join(ledgers), '-ranges', '1', '-zbin', xbin, '-store', st, '-histkeys', '1000000',
                '-out', os.path.join(W, 'check-old.json')]
        r = L.c24(W, *args)
        row['serve'] = 'ok'
        row['check'] = (r.stdout.strip().splitlines() or [r.stderr[-200:]])[-1][:300]
        try:
            cj = json.load(open(os.path.join(W, 'check-old.json')))
            kinds = {}
            for v in cj['violations']:
                kinds[v['kind']] = kinds.get(v['kind'], 0) + 1
            row['violations'] = kinds
            row['viol_sample'] = cj['violations'][:2]
        except Exception as e:
            row['violations'] = {'check_json': str(e)}
        s.term()
    else:
        s.wait(10)
        if s.alive():
            s.kill9()
        row['serve'] = 'refused'
        row['serve_msg'] = tail(log)
    cwd = os.path.join(W, 'cwd')
    os.makedirs(cwd, exist_ok=True)
    v = L.run([xbin, 'verify', '-store', st], timeout=900, env=env, cwd=cwd)
    row['verify'] = {'rc': v.returncode, 'out': (v.stdout + v.stderr).strip()[-240:]}
    g = L.run([xbin, 'gc', '-store', st], timeout=900, env=env, cwd=cwd)
    row['gc_dry'] = {'rc': g.returncode, 'out': (g.stdout + g.stderr).strip()[-240:]}
    if g.returncode == 0:
        ga = L.run([xbin, 'gc', '-store', st, '-apply'], timeout=900, env=env, cwd=cwd)
        row['gc_apply'] = {'rc': ga.returncode, 'out': (ga.stdout + ga.stderr).strip()[-240:]}
    return row


def after_new(st, ledgers):
    r = L.check_store(NEW, st, W, ledgers)
    return {k: r.get(k) for k in ('open', 'open_msg', 'check', 'violations', 'verify_bad', 'verify', 'leftovers') if k in r}


def case(cname, src, ledgers, env=None, prep=None):
    for oname, xbin in OLD.items():
        st = os.path.join(W, 'store' if cname == 'remote' else f'{cname}.{oname}.store')
        if cname == 'remote':
            D.fresh('off')
        else:
            shutil.rmtree(st, ignore_errors=True)
            shutil.copytree(src, st, symlinks=True)
        row = {'case': cname, 'old': oname}
        row.update(run_old(f'{cname}-{oname}', xbin, st, ledgers, env))
        row['df49_after'] = after_new(st, ledgers)
        a = row['df49_after']
        old_wrong = row.get('serve') == 'ok' and bool(row.get('violations'))
        row['old_wrong_answer'] = old_wrong
        row['unsafe'] = old_wrong or a.get('open') != 'ok' or bool(a.get('violations')) or bool(a.get('verify_bad'))
        L.matrix_row(OUT, row)
        print(json.dumps(row)[:900], flush=True)


def sealed_store(base):
    st = os.path.join(W, 'sealed.src')
    if os.path.exists(st + '.done'):
        return st
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(base, st, symlinks=True)
    log = os.path.join(W, 'seal.log')
    s = L.Serve(NEW, st, W, extra=['-maintenance', 'gc', '-maintenance-interval', '0'], log=log)
    L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=60)
    t0 = time.time()
    while time.time() - t0 < 120 and 'maintenance pass' not in open(log, errors='replace').read():
        time.sleep(0.1)
    s.term()
    m = re.search(r'"journal_seal":\{[^}]*\}', open(log, errors='replace').read())
    open(st + '.done', 'w').write(m.group(0) if m else 'no seal report')
    return st


def quarantine_store(base):
    st = os.path.join(W, 'quar.src')
    if os.path.exists(st + '.done'):
        return st
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(base, st, symlinks=True)
    s = L.Serve(NEW, st, W)          # owner open writes a watermark slot in this boot
    s.term()
    jl = os.path.join(st, 'journal', 'visibility.log')
    head = open(jl, 'rb').read(64)
    with open(jl, 'ab') as f:         # injected torn tail: the first 23 bytes of a frame-like record
        f.write(head[:23])
    log = os.path.join(W, 'quar.log')
    s = L.Serve(NEW, st, W, log=log)
    up = s.up
    s.term()
    q = os.path.join(st, 'journal', 'quarantine')
    note = {'up': up, 'quarantine_files': sum(len(fs) for _, _, fs in os.walk(q)) if os.path.isdir(q) else 0, 'log': tail(log, 4)}
    open(st + '.done', 'w').write(json.dumps(note))
    return st


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    base, led0 = L.prep_base(NEW, W, 'base', seed=2405, ops=40, nkeys=24)
    q = quarantine_store(base)
    print('quarantine prep:', open(q + '.done').read()[:400], flush=True)
    ck = os.path.join(W, 'ckpt.src')
    if not os.path.exists(ck + '.done'):
        shutil.rmtree(ck, ignore_errors=True)
        shutil.copytree(base, ck, symlinks=True)
        r = L.run([NEW, 'namespace-checkpoint', '-store', ck], timeout=300, cwd=os.path.join(W))
        open(ck + '.done', 'w').write(f'rc={r.returncode} zck={os.path.exists(os.path.join(ck, "journal", "namespace-v4.zck"))}')
    print('ckpt prep:', open(ck + '.done').read(), flush=True)
    se = sealed_store(base)
    print('sealed prep:', open(se + '.done').read()[:400], flush=True)
    which = sys.argv[1:] or ['quarantine', 'ckpt', 'sealed', 'remote']
    if 'quarantine' in which:
        case('quarantine', q, [led0])
    if 'ckpt' in which:
        case('ckpt', ck, [led0])
    if 'sealed' in which:
        case('sealed', se, [led0])
    if 'remote' in which:
        D.setup()
        case('remote', None, [D.LED], env=D.ENV)
        D.stop_all()
