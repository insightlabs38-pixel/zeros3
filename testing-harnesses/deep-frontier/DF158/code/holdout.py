#!/usr/bin/env python3
"""holdout.py BIN WORK MKSTORE.PY FAMILY...: the arms of HOLDOUT.md; one JSON line per measured command.
WORK holds ho/<family>/<release>/ and img/<release>; bin/restic and a venv with zstandard are optional controls."""
import glob, json, os, re, shutil, subprocess, sys, time
B, W, MK = os.path.abspath(sys.argv[1]), sys.argv[2], os.path.abspath(sys.argv[3])
os.chdir(W)
ROUNDS = 2
FAM = json.loads(os.environ['FAMILIES']) if 'FAMILIES' in os.environ else {'text': 'ho/sympy', 'binary': 'ho/crypto', 'adverse': 'ho/zips', 'tree': 'ho/sphinx', 'volume': 'img'}
OLD = os.environ.get('OLD')  # an earlier engine, for the archive arm only
SMALL = {'text': 'setup.py', 'binary': None, 'adverse': None, 'tree': 'pyproject.toml', 'volume': None}
out = open(os.environ.get('OUT', 'holdout.jsonl'), 'a')


def vs(d): return sorted(os.listdir(d), key=lambda v: [int(x) for x in v.split('.')])


def run(fam, arm, what, cmds, size=None, rnd=0, env=None):
    wall = cpu = 0; rss = rd = 0
    for c in cmds:
        t = time.time()
        p = subprocess.Popen(c, shell=isinstance(c, str), stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, executable='/bin/bash' if isinstance(c, str) else None, env=env)
        err = p.stderr.read()
        os.waitid(os.P_PID, p.pid, os.WEXITED | os.WNOWAIT)
        try: rd += int(re.search(r'rchar: (\d+)', open(f'/proc/{p.pid}/io').read()).group(1))
        except (OSError, AttributeError): rd = None if rd is None else rd
        _, st, u = os.wait4(p.pid, 0); p.returncode = st
        if st: sys.exit(f'{c}: {err.decode()[-600:]}')
        wall += time.time() - t; cpu += u.ru_utime + u.ru_stime; rss = max(rss, u.ru_maxrss // 1024)
    r = dict(family=fam, arm=arm, what=what, round=rnd, wall=round(wall, 3), cpu=round(cpu, 3), rss_mb=rss, read=rd, size=size() if size else None)
    out.write(json.dumps(r) + '\n'); out.flush(); print(r, flush=True)


def same(fam, src, got, i):
    cmd = ['cmp', src, got] if fam == 'volume' else ['diff', '-r', '--no-dereference', '-x', '.zeros3', src, got]
    r = subprocess.run(cmd, capture_output=True, text=True)
    if r.returncode: sys.exit(f'{fam} {got} differs from {src}: {r.stdout[:500]}{r.stderr[:300]}')


def js(*a): return json.loads(subprocess.run([B, *a], capture_output=True, check=True).stdout)


for fam in sys.argv[4:]:
    d = FAM[fam]; rel = vs(d); st = f'hs-{fam}'; w = f'hw-{fam}'
    shutil.rmtree(w, ignore_errors=True); os.mkdir(w)
    if not os.path.exists(st):
        if fam == 'tree': subprocess.run([sys.executable, MK, B, st, f'tree={d}'], check=True, stdout=subprocess.DEVNULL)
        elif fam == 'volume':
            v = js('volume', 'import', '-store', st, f'{d}/{rel[0]}'); v = v.get('volume') or v['root']['volume']
            for r in rel[1:]: subprocess.run([B, 'volume', 'write', '-store', st, '-offset', '0', v], stdin=open(f'{d}/{r}', 'rb'), check=True, stdout=subprocess.DEVNULL)
        else: subprocess.run([sys.executable, MK, B, st, f'data={d}'], check=True, stdout=subprocess.DEVNULL)
    subprocess.run([B, 'archive', 'create', '-store', st, '-all', '-compression', 'off', '-out', f'{w}/x'], check=True, stdout=subprocess.DEVNULL)
    roots = js('archive', 'inspect', f'{w}/x')[0]['roots']; os.remove(f'{w}/x')
    assert len(roots) == len(rel), (len(roots), rel)
    kind = roots[0]['kind']; name = {'snapshot': '-snapshot', 'volume': '-volume', 'tree': '-tree'}[kind]
    sel = lambda i: [name, roots[i]['id']] + (['-gen', str(roots[i]['generation'])] if kind != 'snapshot' else [])
    sz = lambda pat: (lambda: sum(os.path.getsize(p) for p in glob.glob(pat, recursive=True) if os.path.isfile(p)))
    a, g = f'{w}/a.tar', f'{w}/g.tar'
    def bundles(i):
        o = f'{w}/b{i}.zb'
        if kind == 'snapshot':
            return [B, 'bundle', 'export', '-store', st, '-snapshot', roots[i]['id'], '-out', o] + (['-base-snapshot', roots[i - 1]['id'], '-changes-only'] if i else [])
        return [B, kind, 'bundle-export', '-store', st, '-gen', str(roots[i]['generation'])] + (['-base', str(roots[i - 1]['generation'])] if i else []) + ['-out', o, roots[i]['id']]
    chain = lambda i: [f'{w}/b{k}.zb' for k in range(i + 1)]
    n = len(rel); last = n - 1
    git = fam in ('text', 'binary', 'tree')
    restic = os.path.exists('bin/restic'); renv = dict(os.environ, RESTIC_PASSWORD='x', RESTIC_CACHE_DIR=os.path.abspath(f'{w}/rc'), RESTIC_REPOSITORY=os.path.abspath(f'{w}/restic'))
    rb = os.path.abspath('bin/restic')
    out.write(json.dumps(dict(family=fam, arm='source', what='logical', size=sum(os.path.getsize(os.path.join(p, f)) for p, _, fs in os.walk(d) for f in fs if not os.path.islink(os.path.join(p, f))))) + '\n')
    out.write(json.dumps(dict(family=fam, arm='store', what='closed store', size=int(subprocess.run(['du', '-s', '-B1', st], capture_output=True, text=True).stdout.split()[0]))) + '\n')
    for rnd in range(ROUNDS):
        for p in glob.glob(f'{w}/*'): shutil.rmtree(p) if os.path.isdir(p) else os.remove(p)
        run(fam, 'archive', 'create', [[B, 'archive', 'create', '-store', st, '-all', '-out', a]], sz(a), rnd)
        run(fam, 'archive gzip', 'create', [[B, 'archive', 'create', '-store', st, '-all', '-compression', 'gzip', '-out', g]], sz(g), rnd)
        run(fam, 'bundles', 'create', [bundles(i) for i in range(n)], sz(f'{w}/b*.zb'), rnd)
        if restic:
            subprocess.run([rb, 'init', '-q'], env=renv, check=True)
            run(fam, 'restic', 'create', [f'cd {d}/{r} && {rb} backup -q .' if fam != 'volume' else f'cd {d} && {rb} backup -q {r}' for r in rel], sz(f'{w}/restic/**'), rnd, renv)
            ids = [s['id'] for s in json.loads(subprocess.run([rb, 'snapshots', '--json'], env=renv, capture_output=True).stdout)]
        run(fam, 'archive', 'verify', [[B, 'archive', 'verify', a]], None, rnd)
        if restic: run(fam, 'restic', 'verify', [[rb, 'check', '-q', '--read-data']], None, rnd, renv)
        run(fam, 'archive', 'inspect (bootstrap)', [[B, 'archive', 'inspect', a]], None, rnd)
        for arm, files in (('archive', lambda i: [a]), ('archive gzip', lambda i: [g]), ('bundles', chain)):
            run(fam, arm, 'restore all', [[B, 'bundle', 'extract', *sel(i), '-out', f'{w}/r{i}', *files(i)] for i in range(n)], None, rnd)
            for i in range(n):
                same(fam, f'{d}/{rel[i]}', f'{w}/r{i}', i); shutil.rmtree(f'{w}/r{i}', ignore_errors=True)
                if os.path.exists(f'{w}/r{i}'): os.remove(f'{w}/r{i}')
            run(fam, arm, 'restore last', [[B, 'bundle', 'extract', *sel(last), '-out', f'{w}/r', *files(last)]], None, rnd)
            subprocess.run(['rm', '-rf', f'{w}/r'])
            if SMALL[fam]: run(fam, arm, 'one small file', [[B, 'bundle', 'cat', *sel(last), '-key', SMALL[fam], *files(last)]], None, rnd)
        if OLD:
            o = f'{w}/o.tar'
            run(fam, 'first engine', 'create', [[OLD, 'archive', 'create', '-store', st, '-all', '-out', o]], sz(o), rnd)
            run(fam, 'first engine', 'restore all', [[OLD, 'bundle', 'extract', *sel(i), '-out', f'{w}/r{i}', o] for i in range(n)], None, rnd)
            for i in range(n): same(fam, f'{d}/{rel[i]}', f'{w}/r{i}', i); subprocess.run(['rm', '-rf', f'{w}/r{i}'])
            run(fam, 'first engine', 'restore last', [[OLD, 'bundle', 'extract', *sel(last), '-out', f'{w}/r', o]], None, rnd); subprocess.run(['rm', '-rf', f'{w}/r'])
            if SMALL[fam]: run(fam, 'first engine', 'one small file', [[OLD, 'bundle', 'cat', *sel(last), '-key', SMALL[fam], o]], None, rnd)
        run(fam, 'python reader', 'restore last', [[sys.executable, '-I', reader, 'extract', a, '-r', roots[last]['id'] + (f"@{roots[last]['generation']}" if kind != 'snapshot' else ''), '-o', f'{w}/r'] for reader in [f'{w}/reader.py'] if not open(reader, 'wb').write(subprocess.run(['tar', '-xOf', a, 'zeros3-archive/zs3archive.py'], capture_output=True).stdout) == 0], None, rnd)
        same(fam, f'{d}/{rel[last]}', f'{w}/r', last); subprocess.run(['rm', '-rf', f'{w}/r'])
        run(fam, 'archive', 'import into a new store', [[B, 'archive', 'import', '-store', f'{w}/new', a]], sz(f'{w}/new/**'), rnd); shutil.rmtree(f'{w}/new')
        run(fam, 'bundles', 'import into a new store', [[B, 'bundle', 'import', '-store', f'{w}/new', '-in', c] if kind == 'snapshot' else [B, kind, 'bundle-import', '-store', f'{w}/new', c] for c in chain(last)], sz(f'{w}/new/**'), rnd); shutil.rmtree(f'{w}/new')
        if restic:
            run(fam, 'restic', 'restore all', [[rb, 'restore', '-q', *(['--sparse'] if fam == 'volume' else []), i, '--target', f'{w}/r{k}'] for k, i in enumerate(ids)], None, rnd, renv)
            for i in range(n): same(fam, f'{d}/{rel[i]}', f'{w}/r{i}' + (f'/{rel[i]}' if fam == 'volume' else ''), i); shutil.rmtree(f'{w}/r{i}')
            run(fam, 'restic', 'restore last', [[rb, 'restore', '-q', *(['--sparse'] if fam == 'volume' else []), ids[-1], '--target', f'{w}/r']], None, rnd, renv); shutil.rmtree(f'{w}/r')
            if SMALL[fam]: run(fam, 'restic', 'one small file', [[rb, 'dump', '-q', ids[-1], '/' + SMALL[fam]]], None, rnd, renv)
    # Controls without rounds: their sizes are what matters, and they are slow.
    run(fam, 'tar.xz -9', 'create', [f'tar --sort=name -S -C {d} -cf - . | xz -9 -T1 > {w}/t.xz'], sz(f'{w}/t.xz'))
    run(fam, 'tar.xz -9', 'restore all', [f'mkdir {w}/r && xz -dc {w}/t.xz | tar -xf - -C {w}/r'])
    subprocess.run(['rm', '-rf', f'{w}/r'])
    if os.path.exists('venv/bin/python'):
        z = "import sys,zstandard as z; p=z.ZstdCompressionParameters.from_level(19,window_log=27,enable_ldm=True,threads=4); z.ZstdCompressor(compression_params=p).copy_stream(sys.stdin.buffer,sys.stdout.buffer)"
        run(fam, 'tar.zst -19 --long', 'create', [f'tar --sort=name -S -C {d} -cf - . | venv/bin/python -c "{z}" > {w}/t.zst'], sz(f'{w}/t.zst'))
    if git:
        r = f'{w}/git'; subprocess.run(['git', 'init', '-q', r], check=True)
        e = dict(os.environ, GIT_AUTHOR_NAME='x', GIT_AUTHOR_EMAIL='x@x', GIT_COMMITTER_NAME='x', GIT_COMMITTER_EMAIL='x@x')
        steps = [f'cd {r} && git rm -rqf --ignore-unmatch . ; cp -a {os.path.abspath(d)}/{v}/. . && git add -Af . && git commit -qm {v}' for v in rel]
        run(fam, 'git bundle', 'create', steps + [f'cd {r} && git gc -q --aggressive --prune=now && git bundle create -q ../g.bundle --all'], sz(f'{w}/g.bundle'), 0, e)
        shutil.rmtree(r)
print('done')
