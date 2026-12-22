#!/usr/bin/env python3
"""F48 repair A/B: D = copy of a built store with its largest pack deleted, the same store S served as the peer,
`zeros3 repair -from S` with each binary in rotation (wall, CPU, writes by wait4 rusage); deep verify after (not
charged). usage: repair_ab.py GEN_DIR ROUNDS OUT.jsonl BIN..."""
import json, os, shutil, signal, socket, subprocess, sys, time
GEN, R, OUT, BINS = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4:]
W = os.path.join(GEN, 'repair-ab')
PIN = '/home/user/f48bin/zeros3-pin'
KEYS = ['-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01']
def ru_run(cmd):
    t0 = time.monotonic()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    out = p.stdout.read()
    _, st, ru = os.wait4(p.pid, 0)
    p.returncode = 0
    return out.decode(), os.waitstatus_to_exitcode(st), time.monotonic() - t0, ru
log = open(OUT, 'a')
for r in range(R):
    for b in BINS[r % len(BINS):] + BINS[:r % len(BINS)]:
        shutil.rmtree(W, ignore_errors=True)
        os.makedirs(W)
        S, D = os.path.join(W, 'S'), os.path.join(W, 'D')
        subprocess.check_call(['cp', '-a', os.path.join(GEN, 'A'), S])
        subprocess.check_call(['cp', '-a', os.path.join(GEN, 'A'), D])
        packs = [os.path.join(a, f) for a, _, fs in os.walk(D) for f in fs if f.endswith('.pack')]
        victim = max(packs, key=os.path.getsize)
        size = os.path.getsize(victim)
        os.remove(victim)
        s = socket.socket(); s.bind(('127.0.0.1', 0)); port = s.getsockname()[1]; s.close()
        srv = subprocess.Popen([PIN, 'serve', '-store', S, '-addr', f'127.0.0.1:{port}'] + KEYS, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        for _ in range(400):
            try:
                socket.create_connection(('127.0.0.1', port), timeout=0.2).close(); break
            except OSError:
                time.sleep(0.01)
        out, rc, wall, ru = ru_run([b, 'repair', '-store', D, '-from', f'http://127.0.0.1:{port}', '-json'] + KEYS)
        srv.send_signal(signal.SIGTERM); srv.wait()
        try:
            rep = json.loads(out[out.index('{'):])
        except ValueError:
            rep = {'raw': out[-500:]}
        v = json.loads(subprocess.run([PIN, 'verify', '-store', D, '-deep', '-json'], capture_output=True, text=True).stdout)
        rec = {'gen': os.path.basename(GEN.rstrip('/')), 'bin': os.path.basename(b), 'round': r, 'rc': rc, 'lost_pack_bytes': size,
               'wall_s': wall, 'cpu_s': ru.ru_utime + ru.ru_stime, 'write_bytes': ru.ru_oublock * 512,
               'manifests_repaired': rep.get('manifests_repaired'), 'chunks_repaired': rep.get('chunks_repaired'),
               'deep_ok': v['missing'] == 0 and v['corrupt'] == 0 and v['invalid'] == 0 and v['journal_ok']}
        log.write(json.dumps(rec) + '\n'); log.flush()
        print(rec['bin'], r, rc, '%.2fs cpu %.2f' % (wall, rec['cpu_s']), rec['manifests_repaired'], rec['chunks_repaired'], rec['deep_ok'], flush=True)
shutil.rmtree(W, ignore_errors=True)
