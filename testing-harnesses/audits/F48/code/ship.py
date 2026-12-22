#!/usr/bin/env python3
"""F48 generation-shipping cost map: move every generation (snapshot) of a built source store A into a separate
destination store B, one arm at a time, each step as separate processes, and check B exactly against the oracle.

Arms (incumbent paths only; candidate arms are added by ship_cand.py):
  full      bundle export (full .zs3b) on A, bundle import into B (offline, exclusive lock)
  delta     bundle export -base-snapshot G[i-1] on A, import into B (B holds G[i-1] from the previous step)
  changes   as delta with -changes-only (v2 delta)
  replicate A serves; G[i] is restored into A's staging bucket s (not charged), then
            replicate -recursive -incremental -mirror -if-unchanged A/s -> B/b with both servers up
Per step: wall and CPU (wait4 rusage) and device writes (ru_oublock*512) of the charged processes, artifact or
wire bytes, B's allocated bytes, exact check of B (snapshot for bundle arms, live bucket for replicate).

usage: ship.py GEN_DIR ARM OUT.jsonl [ZEROS3_BIN] [LAB_BIN]
"""
import json, os, shutil, signal, socket, subprocess, sys, time

GEN, ARM, OUT = sys.argv[1], sys.argv[2], sys.argv[3]
BIN = sys.argv[4] if len(sys.argv) > 4 else '/home/user/f48bin/zeros3-pin'
LAB = sys.argv[5] if len(sys.argv) > 5 else '/home/user/f48bin/f48lab-pin.test'
A = os.path.join(GEN, 'A')
WORK = os.path.join(GEN, 'ship-' + ARM)
B = os.path.join(WORK, 'B')
KEYS = ['-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01']
gens = [json.loads(l) for l in open(os.path.join(GEN, 'gens.jsonl'))]


def run(cmd, env=None, check=True):
    """Run one process; return (stdout, wall s, cpu s, device write bytes)."""
    t0 = time.monotonic()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env)
    out, err = p.communicate()
    wall = time.monotonic() - t0
    _, status, ru = os.wait4(p.pid, 0) if False else (None, p.returncode, None)
    return out.decode(), err.decode(), p.returncode, wall


def run_ru(cmd, env=None):
    t0 = time.monotonic()
    pid = os.fork()
    if pid == 0:
        try:
            fd = os.open(os.devnull, os.O_RDONLY)
            os.dup2(fd, 0)
            outf = os.open(WORK + '/last.out', os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o644)
            os.dup2(outf, 1)
            os.dup2(outf, 2)
            os.execve(cmd[0], cmd, env or os.environ)
        finally:
            os._exit(127)
    _, status, ru = os.wait4(pid, 0)
    wall = time.monotonic() - t0
    out = open(WORK + '/last.out').read()
    code = os.waitstatus_to_exitcode(status)
    if code != 0:
        raise RuntimeError(f'{cmd} exit {code}: {out[-2000:]}')
    return out, wall, ru.ru_utime + ru.ru_stime, ru.ru_oublock * 512


def alloc(d):
    n = 0
    for root, _, files in os.walk(d):
        for f in files:
            try:
                n += os.lstat(os.path.join(root, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n


def free_port():
    s = socket.socket()
    s.bind(('127.0.0.1', 0))
    p = s.getsockname()[1]
    s.close()
    return p


def serve(store, extra=()):
    port = free_port()
    p = subprocess.Popen([BIN, 'serve', '-store', store, '-addr', f'127.0.0.1:{port}'] + list(extra) + KEYS,
                         stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    for _ in range(400):
        try:
            socket.create_connection(('127.0.0.1', port), timeout=0.2).close()
            return p, f'http://127.0.0.1:{port}'
        except OSError:
            time.sleep(0.025)
    raise RuntimeError('serve did not start')


def stop(p):
    """Stop a server; return (cpu s, device write bytes) of its whole life."""
    p.send_signal(signal.SIGTERM)
    _, status, ru = os.wait4(p.pid, 0)
    p.returncode = 0
    return ru.ru_utime + ru.ru_stime, ru.ru_oublock * 512


def check(target, kind, step):
    env = dict(os.environ, F48_STORE=B, F48_ORACLE=os.path.join(GEN, 'oracle', f'{step:02d}.json.gz'))
    if kind == 'snap':
        env['F48_SNAP'] = target
        run_args = [LAB, '-test.run', '^TestF48CheckSnap$']
    else:
        env['F48_BUCKET'] = target
        run_args = [LAB, '-test.run', '^TestF48CheckBucket$']
    out, wall, cpu, wr = run_ru(run_args, env)
    for line in out.splitlines():
        if line.startswith('F48CHECK '):
            r = json.loads(line[9:])
            r['check_wall_s'] = wall
            return r
    raise RuntimeError('check produced no result: ' + out[-1000:])


def main():
    shutil.rmtree(WORK, ignore_errors=True)
    os.makedirs(WORK)
    if ARM == 'replicate':  # bundle arms let the first import create B (it then selects packed formats)
        run_ru([LAB, '-test.run', '^TestF48Init$'], dict(os.environ, F48_STORE=B, F48_BUCKETS='b'))
    log = open(OUT, 'a')
    srvA = srvB = None
    if ARM == 'replicate':
        env = dict(os.environ, F48_STORE=A, F48_BUCKETS='s')
        try:
            run_ru([LAB, '-test.run', '^TestF48Init$'], env)
        except RuntimeError:
            pass  # bucket exists from an earlier run
    try:
        for i, g in enumerate(gens):
            rec = {'gen': os.path.basename(GEN.rstrip('/')), 'arm': ARM, 'step': i, 'snapshot': g['snapshot']}
            wall = cpu = wr = 0.0
            if ARM in ('full', 'delta', 'changes'):
                art = os.path.join(WORK, 'g%02d.%s' % (i, 'zs3b' if ARM == 'full' or i == 0 else 'zs3d'))
                cmd = [BIN, 'bundle', 'export', '-store', A, '-snapshot', g['snapshot'], '-out', art, '-json']
                if ARM != 'full' and i > 0:
                    cmd += ['-base-snapshot', gens[i - 1]['snapshot']]
                    if ARM == 'changes':
                        cmd += ['-changes-only']
                out, w, c, d = run_ru(cmd)
                rec['export_wall_s'], rec['export_cpu_s'] = w, c
                wall, cpu, wr = wall + w, cpu + c, wr + d
                rec['artifact_bytes'] = os.path.getsize(art)
                out, w, c, d = run_ru([BIN, 'bundle', 'import', '-store', B, '-in', art, '-json'])
                rec['import_wall_s'], rec['import_cpu_s'], rec['import_write_bytes'] = w, c, d
                wall, cpu, wr = wall + w, cpu + c, wr + d
                imp = json.loads(out[out.index('{'):])
                rec['import'] = {k: imp.get(k) for k in ('snapshot_id', 'manifests_imported', 'manifests_reused', 'chunks_imported', 'chunks_reused', 'payload_bytes_read')}
                if imp.get('snapshot_id') != g['snapshot']:
                    raise RuntimeError('import installed another snapshot')
                os.remove(art)  # the artifact is staging: charged as bytes moved, not retained
                rec['check'] = check(g['snapshot'], 'snap', i)
            elif ARM == 'replicate':
                # stage exactly G[i] in A's bucket s (not charged), then serve both stores
                run_ru([LAB, '-test.run', '^TestF48Stage$'], dict(os.environ, F48_STORE=A, F48_SNAP=g['snapshot'], F48_BUCKET='s'))
                srvA, urlA = serve(A, ['-namespace-projection'])
                srvB, urlB = serve(B, ['-namespace-projection', '-projection-mirror'])
                out, w, c, d = run_ru([BIN, 'replicate', '-recursive', '-incremental', '-mirror', '-if-unchanged',
                                       '-from', urlA, '-to', urlB, '-from-access-key', KEYS[1], '-from-secret-key', KEYS[3],
                                       '-to-access-key', KEYS[1], '-to-secret-key', KEYS[3], 's3://s/', 's3://b/'])
                rec['replicate_wall_s'], rec['replicate_cpu_s'] = w, c
                wall, cpu = wall + w, cpu + c
                rec['replicate_out'] = out.strip().splitlines()[-3:]
                cb, wb = stop(srvB)
                srvB = None
                ca, wa = stop(srvA)
                srvA = None
                rec['server_cpu_s'], rec['server_write_bytes'] = ca + cb, wa + wb
                cpu, wr = cpu + ca + cb, wr + wb
                rec['check'] = check('b', 'bucket', i)
            rec['wall_s'], rec['cpu_s'], rec['write_bytes'] = wall, cpu, wr
            rec['B_alloc'] = alloc(B)
            log.write(json.dumps(rec) + '\n')
            log.flush()
            print(ARM, i, '%.3fs' % wall, rec.get('artifact_bytes', ''), rec['B_alloc'], flush=True)
        out, w, c, d = run_ru([BIN, 'verify', '-store', B, '-deep', '-json'])
        v = json.loads(out[out.index('{'):])
        log.write(json.dumps({'gen': os.path.basename(GEN.rstrip('/')), 'arm': ARM, 'final_verify_deep': v.get('journal_ok') and v.get('missing') == 0 and v.get('corrupt') == 0 and v.get('invalid') == 0, 'verify': {k: v.get(k) for k in ('manifests_checked', 'chunks_checked', 'packs_checked', 'snapshot_root_count', 'current_root_count')}, 'verify_wall_s': w, 'B_alloc': alloc(B)}) + '\n')
    finally:
        for p in (srvA, srvB):
            if p:
                stop(p)


main()
