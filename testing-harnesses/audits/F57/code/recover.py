#!/usr/bin/env python3
"""recover.py SAVE ARM OUT.jsonl [SCENARIO ...]: recovery from a saved F57 lab store, with every byte read counted per
domain by strace (an oracle independent of the engine's own counters).

SAVE holds store/, domains/0..5 and oracle.json (TestF57Life with LAB_SAVE). ARM pin or cand selects $S/bin/zeros3-ARM
and $S/bin/lab-ARM; cand0 is the candidate build with no class declared (it must read as the pin does). In the cand arm domains 4 and 5 are declared cold and one `protect sync` runs first, so the store
is laid out as the candidate keeps it (generations on the warm domains); its cost is a row of its own.
Scenarios: restore-all, restore-lose-W (warm domain W away), restore-lose-W,V, repair-all (every pack file lost),
repair-lose-W. Each runs on a fresh copy, once timed without strace and once traced; every result is compared with the
oracle (TestF57Compare: each key's SHA-256 and a deep verify)."""
import json, os, re, resource, shutil, subprocess, sys, tempfile, time

S = os.environ.get('S', '/home/user/scratch')
COLD = (4, 5)

def prepare(save, arm, work):
    shutil.copytree(save, work, symlinks=True, dirs_exist_ok=True)
    conf = os.path.join(work, 'store', 'PROTECT.json')
    c = json.load(open(conf))
    for i, d in enumerate(c['domains']):
        d['path'] = os.path.join(work, 'domains', str(i))
        if arm == 'cand' and i in COLD:
            d['class'] = 'cold'
    with open(conf, 'r+') as f:  # in place: the configuration fences by its inode
        c['inode'] = os.fstat(f.fileno()).st_ino
        f.truncate(0); f.write(json.dumps(c, indent=2) + '\n')
    if arm == 'cand':
        return run(arm, ['protect', 'sync', '-store', os.path.join(work, 'store')], work, trace=True)
    return None

def run(arm, args, work, trace=False):
    cmd = [os.path.join(S, 'bin', 'zeros3-' + arm.rstrip('0'))] + args
    tr = os.path.join(work, 'trace.txt')
    if trace:
        cmd = ['strace', '-f', '-qq', '-e', 'trace=read,pread64', '-y', '-o', tr] + cmd
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    t0 = time.time()
    p = subprocess.run(cmd, capture_output=True, text=True)
    wall = time.time() - t0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    row = {'rc': p.returncode, 'wall': round(wall, 3), 'cpu': round(r1.ru_utime - r0.ru_utime + r1.ru_stime - r0.ru_stime, 3),
           'maxrss_mb': round(r1.ru_maxrss / 1024, 1)}
    try:
        row['report'] = json.loads(p.stdout)
    except Exception:
        row['stdout'] = p.stdout[-400:]
    row['stderr'] = p.stderr[-400:]
    if trace:
        row.update(count(tr, work)); os.remove(tr)
    return row

PAT = re.compile(r'^\d+\s+(?:read|pread64)\((\d+)<([^>]*)>.*\)\s+=\s+(\d+)')
def count(tr, work):
    by, files = {}, {}
    dom = os.path.join(work, 'domains') + '/'
    for l in open(tr):
        m = PAT.match(l)
        if not m: continue
        path, n = m.group(2), int(m.group(3))
        if path.startswith(dom):
            k = 'dom' + path[len(dom):].split('/')[0]
        elif path.startswith(work):
            k = 'store'
        else:
            continue
        by[k] = by.get(k, 0) + n
        if n: files.setdefault(k, set()).add(path)
    cold = sum(v for k, v in by.items() if k in ('dom4', 'dom5'))
    return {'read_by': by, 'files_by': {k: len(v) for k, v in files.items()}, 'cold_read': cold,
            'domain_read': sum(v for k, v in by.items() if k.startswith('dom')),
            'cold_files': sum(len(v) for k, v in files.items() if k in ('dom4', 'dom5'))}

def compare(arm, store, oracle):
    p = subprocess.run([os.path.join(S, 'bin', 'lab-' + arm.rstrip('0')), '-test.run', 'TestF57Compare$'], capture_output=True, text=True,
                       env={**os.environ, 'LAB_STORE': store, 'LAB_ORACLE': oracle})
    m = re.search(r'COMPARE keys (\d+) differ (\d+) verify_issues (\d+)', p.stdout)
    return {'keys': int(m.group(1)), 'differ': int(m.group(2)), 'issues': int(m.group(3))} if m else {'error': p.stdout[-300:] + p.stderr[-300:]}

def scenario(save, arm, name, base):
    rows = []
    for traced in (False, True):
        work = tempfile.mkdtemp(prefix='f57r-', dir=base)
        pre = prepare(save, arm, work)
        store, doms = os.path.join(work, 'store'), [os.path.join(work, 'domains', str(i)) for i in range(6)]
        lose = [int(x) for x in name.split('-lose-')[1].split(',')] if '-lose-' in name else []
        for i in lose:
            shutil.rmtree(doms[i])
        if name.startswith('restore'):
            shutil.rmtree(store)
            args = ['protect', 'restore']
            for i, d in enumerate(doms):
                if i in lose: continue
                args += ['-cold-domain' if arm == 'cand' and i in COLD else '-domain', d]
            dest = os.path.join(work, 'restored')
            r = run(arm, args + [dest], work, trace=traced)
            target = dest
        else:
            for dp, _, fs in os.walk(store):
                for f in fs:
                    if f.endswith('.pack'): os.remove(os.path.join(dp, f))
            r = run(arm, ['protect', 'repair', '-store', store], work, trace=traced)
            target = store
        r.update({'arm': arm, 'scenario': name, 'traced': traced, 'save': os.path.basename(save.rstrip('/'))})
        if traced:
            r['exact'] = compare(arm, target, os.path.join(save, 'oracle.json'))
            if pre: r['presync'] = {k: pre[k] for k in ('rc', 'wall', 'cpu', 'read_by', 'cold_read') if k in pre}
        rows.append(r)
        shutil.rmtree(work)
    return rows

def main():
    save, arm, out = sys.argv[1], sys.argv[2], sys.argv[3]
    names = sys.argv[4:] or ['restore-all', 'restore-lose-0', 'restore-lose-1', 'restore-lose-2', 'restore-lose-3',
                             'restore-lose-0,1', 'repair-all', 'repair-lose-0', 'repair-lose-2']
    base = tempfile.mkdtemp(prefix='f57rec-')
    with open(out, 'a') as f:
        for n in names:
            for r in scenario(save, arm, n, base):
                f.write(json.dumps(r) + '\n'); f.flush()
                if r['traced']:
                    print(arm, n, 'rc', r['rc'], 'cold MB', round(r.get('cold_read', 0) / 1e6, 2), 'domain MB', round(r.get('domain_read', 0) / 1e6, 2),
                          'cold files', r.get('cold_files'), 'exact', r.get('exact'), r['stderr'][-200:] if r['rc'] else '')
    shutil.rmtree(base)

if __name__ == '__main__': main()
