#!/usr/bin/env python3
"""Build an authentic ext4 image history and its block-level generation traces.

gen0: mke2fs -d TREE0 (sparse raw image). Each later generation applies one batch of the
file-level difference between consecutive trees with debugfs -w (e2fsprogs allocator, no mount,
no privileges). The trace of a generation is the list of 4 KiB-aligned runs that differ from the
previous image. A reference digest (SHA-256 of the whole image) is recorded per generation; it
is computed here, independently of ZeroS3.

usage: mk_ext4_history.py OUTDIR SIZE_MIB BATCHES TREE0 TREE1 [TREE2 ...]
"""
import hashlib, json, os, shutil, struct, subprocess, sys

BLK = 4096


def files_of(root):
    out = {}
    for dp, dns, fns in os.walk(root):
        dns.sort()
        rel = os.path.relpath(dp, root)
        for d in dns:
            p = os.path.join(dp, d)
            if os.path.islink(p):
                out[os.path.normpath(os.path.join(rel, d))] = ('l', os.readlink(p))
        for f in sorted(fns):
            p = os.path.join(dp, f)
            r = os.path.normpath(os.path.join(rel, f))
            if os.path.islink(p):
                out[r] = ('l', os.readlink(p))
            elif os.path.isfile(p):
                st = os.stat(p)
                out[r] = ('f', st.st_size, st.st_mtime_ns, p)
    return out


def dirs_of(root):
    out = set()
    for dp, dns, _ in os.walk(root):
        rel = os.path.relpath(dp, root)
        for d in dns:
            if not os.path.islink(os.path.join(dp, d)):
                out.add(os.path.normpath(os.path.join(rel, d)))
    return out


def same(a, b):
    if a[0] != b[0]:
        return False
    if a[0] == 'l':
        return a[1] == b[1]
    if a[1] != b[1]:
        return False
    with open(a[3], 'rb') as x, open(b[3], 'rb') as y:
        return x.read() == y.read()


def q(p):
    return '"' + p.replace('"', '\\"') + '"'


def debugfs(img, cmds):
    script = img + '.cmds'
    with open(script, 'w') as f:
        f.write('\n'.join(cmds) + '\n')
    r = subprocess.run(['debugfs', '-w', '-f', script, img], capture_output=True, text=True)
    errs = [l for l in r.stderr.splitlines() if l.strip() and not l.startswith('debugfs ')]
    os.remove(script)
    return errs


def batches_for(old_root, new_root, n):
    fo, fn = files_of(old_root), files_of(new_root)
    do, dn = dirs_of(old_root), dirs_of(new_root)
    removed = sorted(set(fo) - set(fn))
    added = sorted(set(fn) - set(fo))
    changed = sorted(k for k in set(fo) & set(fn) if not same(fo[k], fn[k]))
    newdirs = sorted(dn - do, key=lambda d: d.count('/'))
    olddirs = sorted(do - dn, key=lambda d: -d.count('/'))
    # Group work by top-level directory so a batch looks like an update of one area.
    items = [('rm', k) for k in removed] + [('put', k) for k in changed + added]
    items.sort(key=lambda it: it[1])
    per = max(1, (len(items) + n - 1) // n)
    out = []
    for i in range(0, len(items), per):
        part = items[i:i + per]
        cmds = []
        for kind, k in part:
            if kind == 'rm':
                cmds.append('rm ' + q('/' + k))
            else:
                if k in fo:
                    cmds.append('rm ' + q('/' + k))
                d = os.path.dirname(k)
                # create parents first (idempotent: errors for existing dirs are ignored)
                acc = ''
                for comp in d.split('/') if d else []:
                    acc = acc + '/' + comp
                    if acc[1:] in newdirs:
                        cmds.append('mkdir ' + q(acc))
                cmds.append('cd ' + q('/' + d if d else '/'))
                ent = fn[k]
                if ent[0] == 'l':
                    cmds.append('symlink ' + q(os.path.basename(k)) + ' ' + q(ent[1]))
                else:
                    cmds.append('write ' + q(ent[3]) + ' ' + q(os.path.basename(k)))
                cmds.append('cd /')
        out.append(cmds)
    if olddirs:
        out[-1] = out[-1] + ['rmdir ' + q('/' + d) for d in olddirs]
    return out, dict(removed=len(removed), added=len(added), changed=len(changed))


def diff_runs(a, b, size):
    """4 KiB-aligned runs of b that differ from a (both regular files of the same size)."""
    runs = []
    win = 1 << 20
    with open(a, 'rb') as fa, open(b, 'rb') as fb:
        off = 0
        while off < size:
            x, y = fa.read(win), fb.read(win)
            if x != y:
                for o in range(0, len(y), BLK):
                    if x[o:o + BLK] != y[o:o + BLK]:
                        s = off + o
                        if runs and runs[-1][0] + len(runs[-1][1]) == s:
                            runs[-1][1].extend(y[o:o + BLK])
                        else:
                            runs.append([s, bytearray(y[o:o + BLK])])
            off += len(y)
    return runs


def write_trace(path, runs):
    with open(path, 'wb') as f:
        f.write(b'ZF46TRC1')
        for off, data in runs:
            f.write(struct.pack('<QI', off, len(data)))
            f.write(data)


def apply_runs(path, runs):
    with open(path, 'r+b') as f:
        for off, data in runs:
            f.seek(off)
            f.write(data)


def sha_file(path):
    h = hashlib.sha256()
    with open(path, 'rb') as f:
        while True:
            b = f.read(1 << 22)
            if not b:
                break
            h.update(b)
    return h.hexdigest()


def alloc(path):
    return os.stat(path).st_blocks * 512


def main():
    out, size_mib, nb = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
    trees = sys.argv[4:]
    os.makedirs(out, exist_ok=True)
    img, prev = os.path.join(out, 'work.img'), os.path.join(out, 'prev.img')
    for p in (img, prev):
        if os.path.exists(p):
            os.remove(p)
    subprocess.run(['mke2fs', '-q', '-F', '-t', 'ext4', '-b', '4096', '-E', 'root_owner=0:0,lazy_itable_init=0',
                    '-U', '4f46a000-0000-4000-8000-000000000046', '-d', trees[0], img, f'{size_mib}M'], check=True,
                   env=dict(os.environ, E2FSPROGS_FAKE_TIME='1766361600'))
    size = os.path.getsize(img)
    shutil.copyfile(img, os.path.join(out, 'base.raw'))
    subprocess.run(['cp', '--sparse=always', img, prev], check=True)
    os.remove(os.path.join(out, 'base.raw'))
    subprocess.run(['cp', '--sparse=always', img, os.path.join(out, 'base.raw')], check=True)
    meta = dict(kind='ext4-debugfs', size=size, block=BLK, trees=trees, gens=[dict(gen=0, sha256=sha_file(img),
                alloc=alloc(img), trace=None)])
    g = 0
    for i in range(1, len(trees)):
        batches, stat = batches_for(trees[i - 1], trees[i], nb)
        meta.setdefault('transitions', []).append(dict(src=trees[i - 1], dst=trees[i], **stat, batches=len(batches)))
        for cmds in batches:
            errs = debugfs(img, cmds)
            g += 1
            runs = diff_runs(prev, img, size)
            tp = os.path.join(out, f'g{g:04d}.trace')
            write_trace(tp, runs)
            apply_runs(prev, runs)
            meta['gens'].append(dict(gen=g, sha256=sha_file(img), runs=len(runs), bytes=sum(len(r[1]) for r in runs),
                                     debugfs_errors=len(errs), trace=os.path.basename(tp)))
            print(f'gen {g}: runs {len(runs)} bytes {meta["gens"][-1]["bytes"]} errs {len(errs)}', flush=True)
    r = subprocess.run(['e2fsck', '-fn', img], capture_output=True, text=True)
    meta['e2fsck_final'] = r.returncode
    os.remove(prev)
    os.remove(img)
    with open(os.path.join(out, 'meta.json'), 'w') as f:
        json.dump(meta, f, indent=1)


if __name__ == '__main__':
    main()
