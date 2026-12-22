#!/usr/bin/env python3
"""F48 planned writer handoff: move a stopped store S to a new directory D that becomes the writer.
Arms (one trial = a fresh copy of the built store; charged steps only):
  cp          cp -a S D                                            (incumbent, no proof, no fence)
  cpdeep      cp -a S D; zeros3 verify -deep D                      (incumbent with a deep proof)
  managed     remote manage -init (not charged); remote backup create -dest ART; backup restore -mode owner
              (DF38/DF119 physical path; needs a lab remote; no offloaded packs)
  seal        handoff seal -image I; handoff adopt -image I -dest D -source S          (candidate)
  sealmove    handoff seal -image I; handoff adopt -move -image I -dest D -source S    (candidate, image consumed)
  logical     D already holds generation N-1 from a bundle (not charged); export the delta N, import it, serve D and
              restore snapshot N into bucket b (DF121 batches): current state only, history and versions are not moved
After a sealmove trial (env F48_REPAIR=1): the largest pack of D is deleted, S is served read-only and
`zeros3 repair -from S` rebuilds D (DF120 path); charged separately as repair_*.
Every trial then checks D: journal bytes equal to S's, verify -deep (not charged), and the live bucket
against the final oracle (lab). Rounds rotate the arm order.
usage: handoff_bench.py GEN_DIR OUT.jsonl ROUNDS arm...   (env ZEROS3_CAND, ZEROS3_PIN, F48_LAB)
"""
import hashlib, json, os, shutil, signal, socket, subprocess, sys, time

GEN, OUT, ROUNDS, ARMS = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4:]
CAND = os.environ.get('ZEROS3_CAND', '/home/user/f48bin/zeros3-cand')
PIN = os.environ.get('ZEROS3_PIN', '/home/user/f48bin/zeros3-pin')
LAB = os.environ.get('F48_LAB', '/home/user/f48bin/f48lab-pin.test')
WORK = os.path.join(GEN, 'handoff')
KEYS = ['-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01']
gens = [json.loads(l) for l in open(os.path.join(GEN, 'gens.jsonl'))]
ORACLE = os.path.join(GEN, 'oracle', '%02d.json.gz' % gens[-1]['step'])


def run(cmd, env=None):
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
        raise RuntimeError(f'{cmd} exit {code}: {out[-1500:]}')
    return out, wall, ru.ru_utime + ru.ru_stime, ru.ru_oublock * 512, ru.ru_maxrss * 1024


def alloc(d):
    n = 0
    for root, _, files in os.walk(d):
        for f in files:
            try:
                n += os.lstat(os.path.join(root, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n


def sha(p):
    return hashlib.sha256(open(p, 'rb').read()).hexdigest()


def free_port():
    s = socket.socket()
    s.bind(('127.0.0.1', 0))
    p = s.getsockname()[1]
    s.close()
    return p


def trial(arm, rnd):
    t = os.path.join(WORK, f'{arm}-{rnd}')
    shutil.rmtree(t, ignore_errors=True)
    os.makedirs(t)
    S, D = os.path.join(t, 'S'), os.path.join(t, 'D')
    subprocess.check_call(['cp', '-a', os.path.join(GEN, 'A'), S])
    steps = []
    remote = None
    try:
        if arm in ('cp', 'cpdeep'):
            steps.append(('cp',) + run(['/bin/cp', '-a', S, D])[1:])
            if arm == 'cpdeep':
                steps.append(('verify-deep',) + run([PIN, 'verify', '-store', D, '-deep', '-json'])[1:])
        elif arm == 'managed':
            rdir = os.path.join(t, 'remote')
            port = free_port()
            remote = subprocess.Popen([PIN, 'serve', '-store', rdir, '-addr', f'127.0.0.1:{port}'] + KEYS,
                                      stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            for _ in range(400):
                try:
                    socket.create_connection(('127.0.0.1', port), timeout=0.2).close()
                    break
                except OSError:
                    time.sleep(0.025)
            env = dict(os.environ, ZEROS3_REMOTE_ACCESS_KEY_ID=KEYS[1], ZEROS3_REMOTE_SECRET_ACCESS_KEY=KEYS[3],
                       AWS_ACCESS_KEY_ID=KEYS[1], AWS_SECRET_ACCESS_KEY=KEYS[3])
            # lab endpoint bucket (not charged)
            subprocess.check_call(['curl', '-s', '-o', '/dev/null', '--user', f'{KEYS[1]}:{KEYS[3]}', '--aws-sigv4',
                                   'aws:amz:us-east-1:s3', '-X', 'PUT', f'http://127.0.0.1:{port}/remote-packs'])
            run([PIN, 'remote', 'init', '-store', S, '-endpoint', f'http://127.0.0.1:{port}', '-bucket', 'remote-packs', '-prefix', 'f48'], env)
            run([PIN, 'remote', 'manage', '-store', S, '-init', '-confirm-no-unmanaged-copies', '-apply'], env)
            art = os.path.join(t, 'ART')
            steps.append(('backup-create',) + run([PIN, 'remote', 'backup', 'create', '-store', S, '-dest', art, '-json'], env)[1:])
            steps.append(('restore-owner',) + run([PIN, 'remote', 'backup', 'restore', '-artifact', art, '-dest', D, '-mode', 'owner', '-previous-owner-stopped', '-json'], env)[1:])
        elif arm in ('seal', 'sealmove'):
            img = os.path.join(t, 'I')
            steps.append(('seal',) + run([CAND, 'handoff', 'seal', '-store', S, '-image', img])[1:])
            cmd = [CAND, 'handoff', 'adopt', '-image', img, '-dest', D, '-source', S]
            if arm == 'sealmove':
                cmd.append('-move')
            steps.append(('adopt',) + run(cmd)[1:])
        elif arm == 'logical':
            prev, last = gens[-2]['snapshot'], gens[-1]['snapshot']
            full = os.path.join(t, 'prev.zs3b')
            run([PIN, 'bundle', 'export', '-store', S, '-snapshot', prev, '-out', full])
            run([PIN, 'bundle', 'import', '-store', D, '-in', full])
            run([LAB, '-test.run', '^TestF48Init$'], dict(os.environ, F48_STORE=D, F48_BUCKETS='b'))
            os.remove(full)
            delta = os.path.join(t, 'last.zs3d')
            steps.append(('export-delta',) + run([PIN, 'bundle', 'export', '-store', S, '-snapshot', last, '-base-snapshot', prev, '-out', delta])[1:])
            steps.append(('import-delta',) + run([PIN, 'bundle', 'import', '-store', D, '-in', delta])[1:])
            os.remove(delta)
            port = free_port()
            t0 = time.monotonic()
            srv = subprocess.Popen([PIN, 'serve', '-store', D, '-addr', f'127.0.0.1:{port}'] + KEYS, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            for _ in range(400):
                try:
                    socket.create_connection(('127.0.0.1', port), timeout=0.2).close()
                    break
                except OSError:
                    time.sleep(0.01)
            out, w, c, wr, rss = run([PIN, 'snapshot', 'restore', '-endpoint', f'http://127.0.0.1:{port}'] + KEYS + [last, 's3://b/'])
            srv.send_signal(signal.SIGTERM)
            _, _, ru = os.wait4(srv.pid, 0)
            srv.returncode = 0
            steps.append(('serve+restore', time.monotonic() - t0, c + ru.ru_utime + ru.ru_stime, wr + ru.ru_oublock * 512, max(rss, ru.ru_maxrss * 1024)))
        else:
            raise SystemExit('unknown arm ' + arm)
    finally:
        if remote:
            remote.send_signal(signal.SIGTERM)
            remote.wait()
    rec = {'gen': os.path.basename(GEN.rstrip('/')), 'arm': arm, 'round': rnd,
           'steps': [{'step': s[0], 'wall_s': s[1], 'cpu_s': s[2], 'write_bytes': s[3], 'maxrss': s[4]} for s in steps]}
    rec['wall_s'] = sum(s[1] for s in steps)
    rec['cpu_s'] = sum(s[2] for s in steps)
    rec['write_bytes'] = sum(s[3] for s in steps)
    rec['peak_rss'] = max(s[4] for s in steps)
    rec['S_alloc'], rec['D_alloc'] = alloc(S), alloc(D)
    rec['extra_alloc'] = alloc(t) - rec['S_alloc'] - rec['D_alloc'] - alloc(os.path.join(t, 'remote'))
    # checks (not charged)
    rec['journal_equal'] = sha(os.path.join(S, 'journal', 'visibility.log')) == sha(os.path.join(D, 'journal', 'visibility.log'))
    if os.environ.get('F48_REPAIR') == '1' and arm == 'sealmove':
        packs = [os.path.join(r, f) for r, _, fs in os.walk(D) for f in fs if f.endswith('.pack')]
        victim = max(packs, key=os.path.getsize)
        rec['repair_lost_pack_bytes'] = os.path.getsize(victim)
        os.remove(victim)
        port = free_port()
        srv = subprocess.Popen([CAND, 'serve', '-store', S, '-addr', f'127.0.0.1:{port}'] + KEYS, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        for _ in range(400):
            try:
                socket.create_connection(('127.0.0.1', port), timeout=0.2).close()
                break
            except OSError:
                time.sleep(0.01)
        try:
            out, w, c, wr, rss = run([CAND, 'repair', '-store', D, '-from', f'http://127.0.0.1:{port}', '-json'] + KEYS)
            rec['repair_wall_s'], rec['repair_cpu_s'], rec['repair_write_bytes'] = w, c, wr
            r = json.loads(out[out.index('{'):])
            rec['repair'] = {k: r.get(k) for k in ('chunks_repaired', 'manifests_repaired', 'bad_manifests', 'scan', 'ok', 'verify_ok') if k in r}
        finally:
            srv.send_signal(signal.SIGTERM)
            srv.wait()
        out = run([PIN, 'verify', '-store', D, '-deep', '-json'])[0]
        v = json.loads(out[out.index('{'):])
        out2 = run([LAB, '-test.run', '^TestF48CheckBucket$'], dict(os.environ, F48_STORE=D, F48_BUCKET='b', F48_ORACLE=ORACLE))[0]
        rec['repair_after_ok'] = bool(v.get('journal_ok') and v['missing'] == 0 and v['corrupt'] == 0 and v['invalid'] == 0 and 'F48CHECK {"ok":true' in out2)
    out = run([PIN, 'verify', '-store', D, '-deep', '-json'])[0]
    v = json.loads(out[out.index('{'):])
    rec['deep_ok'] = v.get('journal_ok') and v['missing'] == 0 and v['corrupt'] == 0 and v['invalid'] == 0
    out = run([LAB, '-test.run', '^TestF48CheckBucket$'], dict(os.environ, F48_STORE=D, F48_BUCKET='b', F48_ORACLE=ORACLE))[0]
    rec['oracle_ok'] = 'F48CHECK {"ok":true' in out
    if arm in ('seal', 'sealmove'):
        try:
            run([PIN, 'verify', '-store', S])
            rec['old_binary_refuses_source'] = False
        except RuntimeError as e:
            rec['old_binary_refuses_source'] = 'handoff' in str(e)
    shutil.rmtree(t)
    return rec


def main():
    os.makedirs(WORK, exist_ok=True)
    log = open(OUT, 'a')
    for rnd in range(ROUNDS):
        order = ARMS[rnd % len(ARMS):] + ARMS[:rnd % len(ARMS)]
        for arm in order:
            rec = trial(arm, rnd)
            log.write(json.dumps(rec) + '\n')
            log.flush()
            print(arm, rnd, '%.3fs cpu %.2f wr %.1fMB extra %.1fMB ok=%s/%s/%s' % (rec['wall_s'], rec['cpu_s'], rec['write_bytes'] / 1e6,
                  rec['extra_alloc'] / 1e6, rec['journal_equal'], rec['deep_ok'], rec['oracle_ok']), flush=True)


main()
