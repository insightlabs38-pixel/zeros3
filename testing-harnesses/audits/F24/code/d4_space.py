#!/usr/bin/env python3
"""Domain 4: real filesystem exhaustion on a bounded tmpfs.

Run only through d4_space.sh, which mounts a size-limited tmpfs at $MNT inside
a private mount namespace (unshare -m): the filesystem exists only for this
process tree, the host disk is never filled, and the fullness is genuine
filesystem ENOSPC, not injected. (tmpfs has no device cache, so fsync
semantics are not exercised here; that is Domain 1's power model.)

Per case the store lives on the tmpfs; the driver PUTs bodies it generated
itself (independent oracle: it keeps each acknowledged key's SHA-256) until the
server refuses, records every status, then tries to recover space the way an
operator would (DELETE, prune, maintenance), PUTs again, restarts on a full
filesystem, and finally reads every acknowledged object back exactly and runs
verify -deep."""
import os, sys, json, random, shutil, subprocess, time, hashlib, re
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19440')
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d4')
MNT = os.environ['MNT']


def statvfs():
    s = os.statvfs(MNT)
    return {'free_kib': s.f_bavail * s.f_frsize // 1024, 'size_kib': s.f_blocks * s.f_frsize // 1024}


def put(key, body, work):
    bf = os.path.join(work, 'body.tmp')
    open(bf, 'wb').write(body)
    r = L.c24(W, 'raw', '-m', 'PUT', '-p', f'/f24/{key}', '-body', bf, timeout=120)
    return (r.stdout or r.stderr).split('\n')[0][:160]


def code(line):
    m = re.match(r'status=(\d+)', line or '')
    return int(m.group(1)) if m else None


def read_all(acked, work, label):
    bad, out = [], os.path.join(work, 'get.tmp')
    for k, h in sorted(acked.items()):
        if os.path.exists(out):
            os.remove(out)
        r = L.c24(W, 'raw', '-m', 'GET', '-p', f'/f24/{k}', '-o', out, timeout=120)
        if not r.stdout.startswith('status=200') or hashlib.sha256(open(out, 'rb').read()).hexdigest() != h:
            bad.append(f'{k}:{r.stdout[:40]}')
    return {'label': label, 'acked': len(acked), 'bad': bad[:10], 'nbad': len(bad)}


def errbody(work, key):
    out = os.path.join(work, 'err.xml')
    bf = os.path.join(work, 'body.tmp')
    L.c24(W, 'raw', '-m', 'PUT', '-p', f'/f24/{key}', '-body', bf, '-o', out, timeout=60)
    return open(out, errors='replace').read()[:300] if os.path.exists(out) else ''


def case(name, reserve, size_obj, extra=(), seed=1):
    work = os.path.join(W, name)
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    st = os.path.join(MNT, name)
    shutil.rmtree(st, ignore_errors=True)
    row = {'case': name, 'reserve_mib': reserve, 'obj_bytes': size_obj, 'fs': statvfs()}
    srv = ['-reserve-free-mib', str(reserve), *extra]
    s = L.Serve(ZBIN, st, W, extra=srv, log=os.path.join(work, 'serve.log'))
    assert s.up
    L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24')
    rnd = random.Random(seed)
    acked, codes, first_refusal, i = {}, {}, None, 0
    # phase 1: fill until refused, then 10 more attempts
    after = 0
    while after < 10 and i < 2000:
        body = rnd.randbytes(size_obj)
        key = f'o{i:05d}'
        line = put(key, body, work)
        c = code(line)
        codes[c] = codes.get(c, 0) + 1
        if c == 200:
            acked[key] = hashlib.sha256(body).hexdigest()
        else:
            if first_refusal is None:
                first_refusal = {'i': i, 'status': line, 'fs': statvfs(), 'body': errbody(work, key)}
            after += 1
        i += 1
    row['fill'] = {'attempts': i, 'codes': codes, 'first_refusal': first_refusal, 'fs_after': statvfs(), 'alive': s.alive()}
    # phase 2: small PUT and a DELETE while full
    row['small_put_full'] = put('small', b'x' * 100, work)
    if code(row['small_put_full']) == 200:
        acked['small'] = hashlib.sha256(b'x' * 100).hexdigest()
    victims = sorted(acked)[:max(1, len(acked) // 3)]
    dels = {}
    for k in victims:
        r = L.c24(W, 'raw', '-m', 'DELETE', '-p', f'/f24/{k}', timeout=60)
        c = code(r.stdout)
        dels[c] = dels.get(c, 0) + 1
        if c == 204:
            acked.pop(k, None)
    row['deletes_full'] = dels
    row['fs_after_deletes'] = statvfs()
    # phase 3: reclaim with an explicit maintenance pass (history pruned to keep 0 by the runner)
    L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=120)
    time.sleep(3)
    sj = os.path.join(work, 'maint.json')
    L.c24(W, 'raw', '-m', 'GET', '-p', '/_zeros3/v1/maintenance', '-o', sj)
    try:
        last = json.load(open(sj)).get('last') or {}
        row['maint'] = {k: last.get(k) for k in ('error', 'bytes_reclaimed', 'chunks_deleted', 'manifests_deleted', 'packs_retired',
                                                 'space_deferred', 'deferred', 'live_set_ok')}
    except Exception as e:
        row['maint'] = {'err': str(e)}
    row['fs_after_maint'] = statvfs()
    # phase 4: PUT again after reclaim
    body = rnd.randbytes(size_obj)
    row['put_after_reclaim'] = put('again', body, work)
    if code(row['put_after_reclaim']) == 200:
        acked['again'] = hashlib.sha256(body).hexdigest()
    row['read_live'] = read_all(acked, work, 'live')
    row['term'] = s.term()
    # phase 5: fill the filesystem to the last byte with a filler outside the store, then restart
    filler = os.path.join(MNT, f'{name}.filler')
    with open(filler, 'wb') as f:
        try:
            while True:
                f.write(b'\0' * 65536)
                f.flush()
        except OSError:
            pass
    row['fs_full'] = statvfs()
    s = L.Serve(ZBIN, st, W, extra=srv, log=os.path.join(work, 'serve2.log'))
    row['open_on_full'] = 'up' if s.up else 'refused'
    if not s.up:
        row['open_on_full_msg'] = open(os.path.join(work, 'serve2.log'), errors='replace').read()[-300:]
    else:
        row['read_on_full'] = read_all(acked, work, 'full')
        row['put_on_full'] = put('onfull', b'y' * 1000, work)
        if code(row['put_on_full']) == 200:
            acked['onfull'] = hashlib.sha256(b'y' * 1000).hexdigest()
        r = L.c24(W, 'raw', '-m', 'DELETE', '-p', f'/f24/{sorted(acked)[0]}', timeout=60)
        row['delete_on_full'] = r.stdout[:60]
        if code(r.stdout) == 204:
            acked.pop(sorted(acked)[0], None)
        row['term2'] = s.term()
    # offline commands on a full filesystem: must refuse or succeed, never damage
    for cmd in (['gc', '-store', st, '-apply'], ['repack', '-store', st, '-apply'], ['journal', 'inspect', '-store', st]):
        r = L.run([ZBIN, *cmd], timeout=600)
        row.setdefault('offline_full', {})[cmd[0]] = {'rc': r.returncode, 'out': (r.stdout + r.stderr)[-200:]}
    os.remove(filler)
    row['fs_freed'] = statvfs()
    s = L.Serve(ZBIN, st, W, extra=srv, log=os.path.join(work, 'serve3.log'))
    row['reopen'] = 'up' if s.up else 'refused'
    if s.up:
        row['read_reopen'] = read_all(acked, work, 'reopen')
        row['term3'] = s.term()
    v = L.run([ZBIN, 'verify', '-store', st, '-deep', '-json'], timeout=600)
    try:
        vj = json.loads(v.stdout)
        row['verify'] = {k: vj.get(k) for k in ('journal_ok', 'missing', 'corrupt', 'invalid')} | {'rc': v.returncode}
    except ValueError:
        row['verify'] = {'rc': v.returncode, 'out': (v.stdout + v.stderr)[-300:]}
    lo = L.leftovers(st)
    row['leftovers'] = lo
    row['unsafe'] = [x for x in ('read_live', 'read_on_full', 'read_reopen') if row.get(x, {}).get('nbad')] + \
        (['verify'] if row['verify'].get('rc') != 0 else [])
    shutil.rmtree(st, ignore_errors=True)
    return row


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    specs = {
        'r-default-1m': (-1, 1 << 20, ()),
        'r-off-1m': (0, 1 << 20, ()),
        'r-default-64k': (-1, 65536, ()),
        'r-off-64k': (0, 65536, ()),
        'r-default-6m': (-1, 6 << 20, ()),
        'r-maint-1m': (-1, 1 << 20, ('-maintenance', 'all', '-maintenance-interval', '0', '-maintenance-keep-versions', '0')),
        'r-maint-off-1m': (0, 1 << 20, ('-maintenance', 'all', '-maintenance-interval', '0', '-maintenance-keep-versions', '0')),
    }
    with open(os.path.join(W, 'space.matrix.jsonl'), 'a') as out:
        for nm in sys.argv[1:] or list(specs):
            rv, sz, ex = specs[nm]
            r = case(nm, rv, sz, ex)
            out.write(json.dumps(r) + '\n')
            out.flush()
            print(json.dumps({k: r.get(k) for k in ('case', 'fill', 'small_put_full', 'deletes_full', 'maint', 'put_after_reclaim',
                                                    'open_on_full', 'put_on_full', 'delete_on_full', 'reopen', 'verify', 'unsafe')})[:1500], flush=True)
