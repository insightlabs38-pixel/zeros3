#!/usr/bin/env python3
"""External comparators on the same workload (research oracles, not ZeroS3 code):
  qcow2[:CLUSTER[:extl2]] one qcow2 image, writes with qemu-io (write -s), one internal snapshot per generation
  rawcp                   a sparse raw image, one `cp --sparse=always` copy per generation (the naive file baseline)
Writes one JSON line: per-generation wall time (process spawn included for qemu tools), final allocated bytes,
and exactness of sampled generations against the independent digests.
usage: ext_arms.py WORKLOAD ARM SCRATCH OUT [MAXGENS]
"""
import hashlib, json, os, shutil, struct, subprocess, sys, time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from mk_ext4_history import sha_file  # noqa: E402


def read_trace(p):
    b = open(p, 'rb').read()
    assert b[:8] == b'ZF46TRC1'
    out, i = [], 8
    while i < len(b):
        off, n = struct.unpack_from('<QI', b, i)
        out.append((off, b[i + 12:i + 12 + n]))
        i += 12 + n
    return out


def alloc_tree(p):
    if os.path.isfile(p):
        return os.stat(p).st_blocks * 512
    t = 0
    for dp, _, fns in os.walk(p):
        for f in fns:
            t += os.stat(os.path.join(dp, f)).st_blocks * 512
    return t


def pct(xs, p):
    s = sorted(xs)
    return s[int(p * (len(s) - 1))] if s else 0


def main():
    wl, arm, scratch, outp = sys.argv[1:5]
    maxgens = int(sys.argv[5]) if len(sys.argv) > 5 else 0
    meta = json.load(open(os.path.join(wl, 'meta.json')))
    gens = meta['gens'][:maxgens] if maxgens else meta['gens']
    shutil.rmtree(scratch, ignore_errors=True)
    os.makedirs(scratch)
    base = os.path.join(wl, 'base.raw')
    res = dict(arm=arm, workload=os.path.basename(wl.rstrip('/')), gens=len(gens))
    walls, cpus = [], []
    exact = {}
    if arm.startswith('qcow2'):
        parts = arm.split(':')
        cl = parts[1] if len(parts) > 1 else '65536'
        opts = f'cluster_size={cl}' + (',extended_l2=on' if 'extl2' in parts else '')
        img = os.path.join(scratch, 'vol.qcow2')
        t0 = time.time()
        subprocess.run(['qemu-img', 'convert', '-O', 'qcow2', '-o', opts, base, img], check=True)
        subprocess.run(['qemu-img', 'snapshot', '-c', 'g0', img], check=True)
        res['import_wall_ms'] = int((time.time() - t0) * 1000)
        tmp = os.path.join(scratch, 'runs')
        os.makedirs(tmp)
        for g in gens[1:]:
            runs = read_trace(os.path.join(wl, g['trace']))
            cmds = []
            for i, (off, data) in enumerate(runs):
                p = os.path.join(tmp, f'r{i}')
                with open(p, 'wb') as f:
                    f.write(data)
                cmds += ['-c', f'write -q -s {p} {off} {len(data)}']
            t0 = time.time()
            c0 = os.times()
            for k in range(0, len(cmds), 2000):
                subprocess.run(['qemu-io', '-f', 'qcow2', '-c', 'open -n', img] if False else ['qemu-io', '-f', 'qcow2', img] + cmds[k:k + 2000] + ['-c', 'flush'], check=True, stdout=subprocess.DEVNULL)
            subprocess.run(['qemu-img', 'snapshot', '-c', f'g{g["gen"]}', img], check=True)
            c1 = os.times()
            walls.append((time.time() - t0) * 1000)
            cpus.append((c1.children_user + c1.children_system - c0.children_user - c0.children_system) * 1000)
            for f in os.listdir(tmp):
                os.remove(os.path.join(tmp, f))
        res['end_alloc'] = alloc_tree(img)
        sample = sorted({0, len(gens) // 2, len(gens) - 1})
        for i in sample:
            out = os.path.join(scratch, 'check.raw')
            subprocess.run(['qemu-img', 'convert', '-l', f'snapshot.name=g{gens[i]["gen"]}', '-O', 'raw', img, out], check=True)
            exact[gens[i]['gen']] = sha_file(out) == gens[i]['sha256']
            os.remove(out)
    elif arm == 'rawcp':
        cur = os.path.join(scratch, 'cur.raw')
        subprocess.run(['cp', '--sparse=always', base, cur], check=True)
        keep = os.path.join(scratch, 'gens')
        os.makedirs(keep)
        t0 = time.time()
        subprocess.run(['cp', '--sparse=always', cur, os.path.join(keep, 'g0')], check=True)
        res['import_wall_ms'] = int((time.time() - t0) * 1000)
        with open(cur, 'r+b') as f:
            for g in gens[1:]:
                for off, data in read_trace(os.path.join(wl, g['trace'])):
                    f.seek(off)
                    f.write(data)
                f.flush()
                os.fsync(f.fileno())
                t0 = time.time()
                c0 = os.times()
                subprocess.run(['cp', '--sparse=always', cur, os.path.join(keep, f'g{g["gen"]}')], check=True)
                subprocess.run(['sync', '-f', keep], check=True)
                c1 = os.times()
                walls.append((time.time() - t0) * 1000)
                cpus.append((c1.children_user + c1.children_system - c0.children_user - c0.children_system) * 1000)
        res['end_alloc'] = alloc_tree(keep)
        for i in sorted({0, len(gens) // 2, len(gens) - 1}):
            exact[gens[i]['gen']] = sha_file(os.path.join(keep, f'g{gens[i]["gen"]}')) == gens[i]['sha256']
    res['commit_wall_ms_total'] = int(sum(walls))
    res['commit_cpu_ms_total'] = int(sum(cpus))
    res['commit_wall_ms_p50'], res['commit_wall_ms_p95'] = pct(walls, .5), pct(walls, .95)
    res['exact_sampled'] = exact
    shutil.rmtree(scratch, ignore_errors=True)
    with open(outp, 'a') as f:
        f.write(json.dumps(res) + '\n')
    print(json.dumps(res))


if __name__ == '__main__':
    main()
