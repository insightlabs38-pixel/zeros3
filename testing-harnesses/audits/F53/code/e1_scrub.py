#!/usr/bin/env python3
"""E1: what `zeros3 scrub` reads, from where, at what cost. Pin vs candidate, interleaved ABBA, warm and cold.
warm: every pack file read once through the page cache before the scrub. cold: every pack file's clean pages dropped
with posix_fadvise(DONTNEED) (own files only; no global cache drop). Device bytes: the child's ru_inblock (512-byte
units of storage input, direct I/O included) and the disk's sectors read (/sys/block/<dev>/stat, whole host).
usage: e1_scrub.py STORE OUT.jsonl ROUNDS ARM=BIN [ARM=BIN ...]"""
import json, os, sys, time, glob, subprocess

def cached_kb():
    for l in open('/proc/meminfo'):
        if l.startswith('Cached:'):
            return int(l.split()[1])

def dev_sectors(dev='vda'):
    return int(open(f'/sys/block/{dev}/stat').read().split()[2])

def packs(store):
    return sorted(glob.glob(os.path.join(store, 'packs', '**', '*.pack'), recursive=True) +
                  glob.glob(os.path.join(store, 'tiers', '*', 'packs', '*.pack')))

def warm(store):
    for p in packs(store):
        with open(p, 'rb') as f:
            while f.read(1 << 20):
                pass

def cold(store):
    for p in packs(store):
        fd = os.open(p, os.O_RDONLY)
        os.fsync(fd)
        os.posix_fadvise(fd, 0, 0, os.POSIX_FADV_DONTNEED)
        os.close(fd)

def run(arm, binary, store, state):
    (warm if state == 'warm' else cold)(store)
    time.sleep(0.5)
    k0, s0, t0 = cached_kb(), dev_sectors(), time.time()
    p = subprocess.Popen([binary, 'scrub', '-store', store], stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                         env={k: v for k, v in os.environ.items() if not k.startswith('AWS_')})
    out, err = p.stdout.read(), p.stderr.read()
    _, status, ru = os.wait4(p.pid, 0)
    wall = time.time() - t0
    rep = json.loads(out)
    total = sum(os.path.getsize(x) for x in packs(store))
    return {'arm': arm, 'state': state, 'wall_s': round(wall, 3), 'cpu_s': round(ru.ru_utime + ru.ru_stime, 3),
            'maxrss_mb': round(ru.ru_maxrss / 1024, 1), 'device_mb_self': round(ru.ru_inblock * 512 / 1e6, 1),
            'device_mb_disk': round((dev_sectors() - s0) * 512 / 1e6, 1), 'cache_growth_mb': round((cached_kb() - k0) / 1e3, 1),
            'pack_mb': round(total / 1e6, 1), 'packs': rep['packs'], 'issues': rep['issue_count'],
            'cached_pack_mb': round(rep.get('cached_pack_bytes', -1) / 1e6, 1), 'exit': os.waitstatus_to_exitcode(status)}

store, out, rounds = sys.argv[1], sys.argv[2], int(sys.argv[3])
arms = [a.split('=', 1) for a in sys.argv[4:]]
with open(out, 'a') as f:
    for r in range(rounds):
        order = arms + arms[::-1]  # ABBA
        for state in ('warm', 'cold'):
            for name, b in order:
                rec = run(name, b, store, state)
                rec['round'] = r
                f.write(json.dumps(rec) + '\n'); f.flush()
                print(json.dumps(rec), flush=True)
