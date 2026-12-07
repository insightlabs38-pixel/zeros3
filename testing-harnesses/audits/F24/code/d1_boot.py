#!/usr/bin/env python3
"""Domain 1: tail handling across a simulated host restart, and journal and
history corruption. A host restart is simulated by running the engine in a
private mount namespace where /proc/sys/kernel/random/boot_id is bind-mounted
over with a fixed fake ID (the host's own file is untouched; verified). The
torn tail is crafted after a SIGKILL: half of a valid frame appended to the
journal, which is exactly what an interrupted pwrite leaves."""
import os, sys, shutil, json, struct, subprocess
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d1b')
FAKE = os.path.join(W, 'fake_boot_id')
NS = ['unshare', '-m', '--propagation', 'private', 'sh', '-c',
      'mount --bind "$F24FAKE" /proc/sys/kernel/random/boot_id && exec "$0" "$@"']
OUT = os.path.join(W, 'boot.matrix.jsonl')

def frames(path):
    """Parse ZSJ1 frames: (offset, length) list, header 20 + payload + crc 4."""
    b = open(path, 'rb').read()
    off, out = 0, []
    while off + 20 <= len(b) and b[off:off+4] == b'ZSJ1':
        n = struct.unpack('>I', b[off+16:off+20])[0]
        end = off + 20 + n + 4
        if end > len(b):
            break
        out.append((off, end - off))
        off = end
    return b, out, off

def crash_with_workload(name, env=None, seed=7):
    st = os.path.join(W, name + '.store')
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(BASE, st, symlinks=True)
    led = os.path.join(W, name + '.ledger')
    if os.path.exists(led):
        os.remove(led)
    s = L.Serve(ZBIN, st, W, env=env)
    assert s.up
    L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', '6', '-keys', '24', '-workers', '4',
          '-idbase', '9000000', '-prior', BLED, timeout=600)
    s.kill9()   # process crash: page cache intact, same boot
    return st, led

def try_open(st, env=None, fake=False):
    e = dict(env or {})
    pre = ()
    if fake:
        e['F24FAKE'] = FAKE
        pre = NS
    s = L.Serve(ZBIN, st, W, env=e, prefix=pre)
    if s.up:
        s.term()
        return 'opened', ''
    rc = s.wait(10)
    tail = open(os.path.join(W, 'serve.log'), errors='replace').read().splitlines()[-2:]
    return f'refused rc={rc}', ' | '.join(t[-300:] for t in tail)

def inspect(st, fake=False, env=None):
    e = dict(os.environ); e.update(env or {})
    args = [ZBIN, 'journal', 'inspect', '-store', st, '-json']
    if fake:
        e['F24FAKE'] = FAKE
        args = [*NS, *args]
    r = subprocess.run(args, capture_output=True, text=True, env=e, timeout=120)
    try:
        j = json.loads(r.stdout)
        return {k: j.get(k) for k in ('watermark_status', 'watermark_same_boot', 'verdict', 'damage_class', 'tail_verdict') if k in j} or r.stdout[:300]
    except Exception:
        return (r.stdout + r.stderr)[-300:]

def row(**kw):
    L.matrix_row(OUT, kw)
    print(json.dumps(kw)[:600], flush=True)

def torn_tail(st):
    jp = os.path.join(st, 'journal', 'visibility.log')
    b, fr, end = frames(jp)
    o, n = fr[-1]
    half = b[o:o + n // 2]
    with open(jp, 'ab') as f:
        f.write(half)
    return len(half)

def tail_cases():
    for mode in ('lazy', 'sync', 'off'):
        env = {} if mode == 'lazy' else {'ZEROS3_JOURNAL_WATERMARK': mode}
        for boot in ('same', 'new'):
            name = f'tail-{mode}-{boot}'
            st, led = crash_with_workload(name, env=env)
            nb = torn_tail(st)
            insp = inspect(st, fake=(boot == 'new'), env=env)
            res, msg = try_open(st, env=env, fake=(boot == 'new'))
            q = L.leftovers(st)
            r = {'lane': 'boot-tail', 'case': name, 'mode': mode, 'boot': boot, 'torn_bytes': nb, 'open': res, 'msg': msg, 'inspect': insp, 'quarantine': q}
            if res == 'opened':
                r.update({('after_' + k): v for k, v in L.check_store(ZBIN, st, W, [BLED, led], histkeys=24).items() if k in ('open', 'check', 'violations', 'verify_bad')})
            else:
                # operator path: the same store opened on the real boot afterwards
                res2, msg2 = try_open(st, env=env)
                r['same_boot_retry'] = res2
                r['same_boot_retry_msg'] = msg2[:300]
                if res2 == 'opened':
                    r.update({('after_' + k): v for k, v in L.check_store(ZBIN, st, W, [BLED, led], histkeys=24).items() if k in ('open', 'check', 'violations', 'verify_bad')})
            row(**r)

def corrupt_cases():
    import random
    rnd = random.Random(24)
    cases = []
    def mk(name):
        st = os.path.join(W, name + '.store')
        shutil.rmtree(st, ignore_errors=True)
        shutil.copytree(BASE, st, symlinks=True)
        return st, os.path.join(st, 'journal', 'visibility.log')
    # 1 flip a payload byte in a middle (acknowledged) frame
    st, jp = mk('flip-mid'); b, fr, end = frames(jp); o, n = fr[len(fr) // 2]
    bb = bytearray(b); bb[o + 24] ^= 0x40; open(jp, 'wb').write(bb); cases.append(('flip-mid', st, f'frame {len(fr)//2}/{len(fr)} byte +24'))
    # 2 flip a byte in the last frame (acknowledged, at the watermark)
    st, jp = mk('flip-last'); b, fr, end = frames(jp); o, n = fr[-1]
    bb = bytearray(b); bb[o + 22] ^= 0x01; open(jp, 'wb').write(bb); cases.append(('flip-last', st, 'last frame byte +22'))
    # 3 truncate at a frame boundary below the watermark (cut acknowledged tail)
    st, jp = mk('cut-boundary'); b, fr, end = frames(jp); o, n = fr[-3]
    open(jp, 'wb').write(b[:o]); cases.append(('cut-boundary', st, f'cut at frame {len(fr)-3}'))
    # 4 truncate inside the last frame
    st, jp = mk('cut-inside-last'); b, fr, end = frames(jp); o, n = fr[-1]
    open(jp, 'wb').write(b[:o + n - 3]); cases.append(('cut-inside-last', st, 'last frame minus 3 bytes'))
    # 5 duplicate the last frame
    st, jp = mk('dup-last'); b, fr, end = frames(jp); o, n = fr[-1]
    open(jp, 'wb').write(b + b[o:o + n]); cases.append(('dup-last', st, 'last frame appended twice'))
    # 6 swap two middle frames (out of order)
    st, jp = mk('swap'); b, fr, end = frames(jp); i = len(fr) // 2; (o1, n1), (o2, n2) = fr[i], fr[i + 1]
    nb = b[:o1] + b[o2:o2 + n2] + b[o1:o1 + n1] + b[o2 + n2:]; open(jp, 'wb').write(nb); cases.append(('swap', st, f'frames {i},{i+1} swapped'))
    # 7 zero a 4 KiB page in the middle (lost write)
    st, jp = mk('zero-page'); b, fr, end = frames(jp); p = (len(b) // 2) & ~4095
    bb = bytearray(b); bb[p:p + 4096] = bytes(min(4096, len(b) - p)); open(jp, 'wb').write(bb); cases.append(('zero-page', st, f'page at {p} zeroed'))
    # 8 watermark file deleted
    st, jp = mk('wm-deleted'); os.remove(os.path.join(st, 'journal', 'visibility.ack')); cases.append(('wm-deleted', st, 'visibility.ack removed'))
    # 9 watermark slots corrupted (both)
    st, jp = mk('wm-garbage'); wp = os.path.join(st, 'journal', 'visibility.ack'); wb = bytearray(open(wp, 'rb').read())
    for s0 in (0, 4096):
        if len(wb) > s0 + 40: wb[s0 + 30] ^= 0xff
    open(wp, 'wb').write(wb); cases.append(('wm-garbage', st, 'both watermark slots flipped'))
    # 10 stale watermark: older ack file restored over the current one (rollback of the slot)
    for name, st, what in cases:
        res, msg = try_open(st)
        insp = inspect(st)
        r = {'lane': 'corrupt', 'case': name, 'what': what, 'open': res, 'msg': msg, 'inspect': insp}
        if res == 'opened':
            c = L.check_store(ZBIN, st, W, [BLED], histkeys=24)
            r.update({('after_' + k): v for k, v in c.items() if k in ('check', 'violations', 'verify_bad', 'verify')})
        row(**r)

def sealed_cases():
    """History corruption on a sealed store: missing/damaged segment, missing descriptor."""
    base = os.path.join(W, 'sealedbase.store')
    if not os.path.exists(base + '.done'):
        shutil.rmtree(base, ignore_errors=True)
        shutil.copytree(BASE, base, symlinks=True)
        r = subprocess.run([ZBIN, 'journal', 'seal', '-upgrade', '-store', base], capture_output=True, text=True)
        assert r.returncode == 0, r.stderr
        open(base + '.done', 'w').write('ok\n')
    def mk(name):
        st = os.path.join(W, name + '.store'); shutil.rmtree(st, ignore_errors=True); shutil.copytree(base, st, symlinks=True)
        return st
    import glob
    cases = []
    st = mk('hist-seg-missing'); segs = sorted(glob.glob(os.path.join(st, 'journal/history/seg-*.zjh'))); os.remove(segs[0]); cases.append(('hist-seg-missing', st, os.path.basename(segs[0]) + ' removed'))
    st = mk('hist-seg-flip'); segs = sorted(glob.glob(os.path.join(st, 'journal/history/seg-*.zjh'))); bb = bytearray(open(segs[0], 'rb').read()); bb[len(bb) // 2] ^= 0x10; open(segs[0], 'wb').write(bb); cases.append(('hist-seg-flip', st, 'byte flipped mid segment'))
    st = mk('hist-seg-trunc'); segs = sorted(glob.glob(os.path.join(st, 'journal/history/seg-*.zjh'))); bb = open(segs[0], 'rb').read(); open(segs[0], 'wb').write(bb[:len(bb) - 100]); cases.append(('hist-seg-trunc', st, 'segment minus 100 bytes'))
    st = mk('hist-desc-missing'); os.remove(os.path.join(st, 'journal/history.zjm')); cases.append(('hist-desc-missing', st, 'history.zjm removed'))
    st = mk('hist-desc-flip'); p = os.path.join(st, 'journal/history.zjm'); bb = bytearray(open(p, 'rb').read()); bb[len(bb) // 2] ^= 0x01; open(p, 'wb').write(bb); cases.append(('hist-desc-flip', st, 'descriptor byte flipped'))
    st = mk('hist-dir-missing'); shutil.rmtree(os.path.join(st, 'journal/history')); cases.append(('hist-dir-missing', st, 'journal/history removed'))
    for name, st, what in cases:
        res, msg = try_open(st)
        r = {'lane': 'corrupt-sealed', 'case': name, 'what': what, 'open': res, 'msg': msg}
        v = subprocess.run([ZBIN, 'verify', '-store', st, '-deep', '-json'], capture_output=True, text=True, timeout=600)
        r['verify_rc'] = v.returncode
        r['verify_tail'] = (v.stdout[-200:] + v.stderr[-300:]).strip()
        if res == 'opened':
            c = L.check_store(ZBIN, st, W, [BLED], histkeys=24)
            r.update({('after_' + k): v for k, v in c.items() if k in ('check', 'violations', 'verify_bad')})
        row(**r)

if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    open(FAKE, 'w').write('00000000-0000-4000-8000-00000000f24b\n')
    BASE, BLED = L.prep_base(ZBIN, W, 'base', 2403, ops=30, nkeys=24, workers=4)
    which = sys.argv[1:] or ['tail', 'corrupt', 'sealed']
    if 'tail' in which: tail_cases()
    if 'corrupt' in which: corrupt_cases()
    if 'sealed' in which: sealed_cases()
    print('host boot_id still', open('/proc/sys/kernel/random/boot_id').read().strip())
