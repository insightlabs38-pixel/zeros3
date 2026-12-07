#!/usr/bin/env python3
"""Domain 1/2 CLI lanes: SIGKILL (or errno) before each matching syscall of an
offline maintenance command, then recovery open + oracle + verify -deep, then
operator rerun + oracle + verify -deep."""
import os, sys, shutil, json, subprocess
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d1')
BARRIER = 'fsync,fdatasync,renameat,renameat2,unlinkat,fallocate,ftruncate,mkdirat'
ALL = BARRIER + ',pwrite64,write,openat'
MAXK = int(os.environ.get('MAXK', '160'))

def pick(total):
    if total <= MAXK:
        return list(range(1, total + 1))
    step = total / MAXK
    ks = sorted({max(1, min(total, int(round(i * step)))) for i in range(1, MAXK + 1)} | {1, total})
    return ks

def lane(name, base, led, cmd, sysset, pruned=False, second=None, mode='kill', errno='EIO', sample=None):
    st_abs = os.path.abspath(base)
    work = os.path.join(W, name)
    # count first to choose ordinals
    total, lines, _ = L.cli_sweep(ZBIN, W, name + '.count', base, led, cmd, sysset, path_filter=None, ks=[], pruned=pruned)
    ks = sample(total) if sample else pick(total)
    print(f'== {name}: {total} matching syscalls, cutting {len(ks)}', flush=True)
    with open(os.path.join(W, name + '.sequence.txt'), 'w') as f:
        f.write('\n'.join(lines) + '\n')
    total, _, rows = L.cli_sweep(ZBIN, W, name, base, led, cmd, sysset, path_filter=None, ks=ks, pruned=pruned, second=second, mode=mode, errno=errno)
    bad = [r for r in rows if r.get('bad')]
    print(f'== {name}: {len(rows)} cuts, {len(bad)} bad', flush=True)
    return rows

def main():
    os.makedirs(W, exist_ok=True)
    seed = int(os.environ.get('SEED', '2401'))
    base, led = L.prep_base(ZBIN, W, 'base', seed, ops=40, nkeys=24, workers=4)
    # derived bases
    def derive(name, cmds):
        st = os.path.join(W, name + '.store')
        if not os.path.exists(st + '.done'):
            shutil.rmtree(st, ignore_errors=True)
            shutil.copytree(base, st, symlinks=True)
            for c in cmds:
                r = L.run([ZBIN, *[a.replace('{S}', st) for a in c]])
                assert r.returncode == 0, (c, r.stderr[-300:])
            open(st + '.done', 'w').write('ok\n')
        return st
    sealed = derive('sealed', [['journal', 'seal', '-upgrade', '-store', '{S}']])
    pruned = derive('pruned', [['versions', 'prune', '-store', '{S}', '-bucket', 'f24', '-keep-last', '2', '-apply']])
    which = sys.argv[1:] or ['seal', 'unseal', 'prune', 'gc', 'repack', 'compact', 'seal2', 'unseal2']
    for w in which:
        if w == 'seal':
            lane('seal', base, led, ['journal', 'seal', '-upgrade', '-store', '{S}'], ALL)
        elif w == 'seal2':
            lane('seal2', base, led, ['journal', 'seal', '-upgrade', '-store', '{S}'], BARRIER, second='mid')
        elif w == 'unseal':
            lane('unseal', sealed, led, ['journal', 'unseal', '-store', '{S}'], ALL)
        elif w == 'unseal2':
            lane('unseal2', sealed, led, ['journal', 'unseal', '-store', '{S}'], BARRIER, second='mid')
        elif w == 'prune':
            lane('prune', base, led, ['versions', 'prune', '-store', '{S}', '-bucket', 'f24', '-keep-last', '2', '-apply'], ALL, pruned=True)
        elif w == 'gc':
            lane('gc', pruned, led, ['gc', '-store', '{S}', '-apply'], ALL, pruned=True)
        elif w == 'repack':
            lane('repack', base, led, ['repack', '-store', '{S}', '-apply'], ALL)
        elif w == 'compact':
            lane('compact', base, led, ['compact', '-store', '{S}'], ALL)
        elif w == 'salvage':
            lane('salvage', base, led, ['journal', 'salvage', '-store', '{S}'], ALL)

if __name__ == '__main__':
    main()
