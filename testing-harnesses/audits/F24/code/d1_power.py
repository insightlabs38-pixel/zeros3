#!/usr/bin/env python3
"""Domain 1: power-loss persistence model (ALICE-lite, conservative subset).

serve runs under strace (pwrite/write/fsync/truncate/rename/unlink with fd
paths) while the f24c workload runs; it is SIGKILLed at a random moment. From
the trace we derive, per append-only file (journal, segments), the size made
durable by its last completed fsync. Power-loss images are then built from the
crashed store:
  A  every unsynced byte of the journal and segments lost; ack watermark back
     to its last fsynced content (owner open, lazy mode)
  B  as A, plus half of the first unsynced journal frame persisted (torn)
  C  journal and segments as A, watermark at its newest content
Each image is opened under a fake new boot ID (a power loss is a restart),
then, if refused, on the operator path (journal salvage at the reported
cut) and checked against the ledger: no acknowledged op may be lost or
altered. Renames and unlinks are audited separately (each rename into a live
name must be followed by a fsync of its directory before the next journal
fsync); that audit is printed per run."""
import os, sys, re, shutil, json, random, subprocess, signal, time, struct
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d1p')
FAKE = os.path.join(W, 'fake_boot_id')
NS = ['unshare', '-m', '--propagation', 'private', 'sh', '-c', 'mount --bind "$F24FAKE" /proc/sys/kernel/random/boot_id && exec "$0" "$@"']
OUT = os.path.join(W, 'power.matrix.jsonl')
RX = re.compile(r'^(\d+)\s+(?:\d\d:\d\d:\d\d\.\d+\s+)?(\w+)\((.*)\)\s+=\s+(-?\d+)')
FDP = re.compile(r'(-?\d+)<([^>]*)>')

def parse_trace(path, store):
    """Return synced sizes per relative path and the rename audit."""
    written = {}   # rel -> max end offset written so far
    synced = {}    # rel -> size durable at last fsync
    pend = {}
    audit = []     # renames into live names not yet covered by a dir fsync
    dir_synced_after = []
    ops = []
    for line in open(path, errors='replace'):
        if '<unfinished' in line or 'resumed>' in line:
            # strace -f may split calls; we only trust complete lines
            if 'resumed>' not in line:
                tid = line.split()[0]
                pend[tid] = line.split('<unfinished')[0]
                continue
            tid = line.split()[0]
            head = pend.pop(tid, None)
            if head is None:
                continue
            line = head + line.split('resumed>', 1)[1]
        m = RX.match(line.strip())
        if not m:
            continue
        tid, name, args, ret = m.group(1), m.group(2), m.group(3), int(m.group(4))
        if ret < 0:
            continue
        fds = FDP.findall(args)
        p = fds[0][1] if fds else ''
        rel = p.replace(store + '/', '') if p.startswith(store) else None
        if rel is None:
            continue
        if name == 'pwrite64':
            parts = args.rsplit(',', 2)
            n, off = int(parts[1]), int(parts[2])
            written[rel] = max(written.get(rel, 0), off + ret)
        elif name in ('fsync', 'fdatasync'):
            if rel in written:
                synced[rel] = written[rel]
            ops.append(('fsync', rel))
        elif name == 'ftruncate':
            sz = int(args.rsplit(',', 1)[1])
            written[rel] = sz
        elif name in ('renameat', 'renameat2', 'linkat'):
            paths = re.findall(r'"([^"]*)"', args)
            ops.append((name, rel, paths))
    return written, synced, ops

def frames_end(b, start):
    off = start
    while off + 20 <= len(b) and b[off:off + 4] == b'ZSJ1':
        n = struct.unpack('>I', b[off + 16:off + 20])[0]
        if off + 24 + n > len(b):
            break
        off += 24 + n
    return off

def try_open(st, fake):
    e = {}
    pre = ()
    if fake:
        e['F24FAKE'] = FAKE
        pre = NS
    s = L.Serve(ZBIN, st, W, env=e, prefix=pre)
    if s.up:
        s.term()
        return 'opened', ''
    s.wait(10)
    t = open(os.path.join(W, 'serve.log'), errors='replace').read().splitlines()[-1:]
    return 'refused', ' | '.join(x[-260:] for x in t)

def salvage(st):
    r = subprocess.run([ZBIN, 'journal', 'inspect', '-store', st, '-json'], capture_output=True, text=True)
    try:
        j = json.loads(r.stdout)
    except Exception:
        return 'inspect failed: ' + (r.stdout + r.stderr)[-200:]
    cut = None
    for k in ('valid_end', 'valid_prefix_bytes', 'salvage_cut', 'suggested_cut'):
        if isinstance(j.get(k), int):
            cut = j[k]; break
    if cut is None:
        vp = j.get('valid_prefix') or {}
        cut = vp.get('bytes') if isinstance(vp, dict) else None
    if cut is None:
        return 'no cut in inspect: ' + ','.join(sorted(j.keys()))[:300]
    r = subprocess.run([ZBIN, 'journal', 'salvage', '-store', st, '-cut', str(cut), '-i-understand-data-loss'], capture_output=True, text=True)
    return f'salvage cut={cut} rc={r.returncode} ' + (r.stdout + r.stderr).strip().replace('\n', ' ')[-200:]

def run_one(i, base, bled, rnd):
    st = os.path.join(W, f'r{i}.store'); shutil.rmtree(st, ignore_errors=True); shutil.copytree(base, st)
    st = os.path.realpath(st)
    tr = os.path.join(W, f'r{i}.strace')
    led = os.path.join(W, f'r{i}.ledger')
    if os.path.exists(led): os.remove(led)
    pre = ['strace', '-f', '-qq', '-y', '-s', '0', '-o', tr, '-e', 'trace=pwrite64,write,fsync,fdatasync,ftruncate,renameat,renameat2,linkat,unlinkat']
    s = L.Serve(ZBIN, st, W, prefix=pre, cut=None)
    # Serve thinks the engine is our child; with strace in front the child is strace: find the engine
    assert s.up
    ack_open = open(os.path.join(st, 'journal', 'visibility.ack'), 'rb').read()   # fsynced at owner open
    wk = subprocess.Popen([L.F24C, '-endpoint', L.EP, '-ak', s.ak, '-sk', s.sk, 'work', '-b', 'f24', '-ledger', led, '-seed', str(7000 + i),
                           '-ops', '300', '-keys', '24', '-workers', '4', '-idbase', str(7000000 + i * 10000), '-prior', bled],
                          stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(rnd.uniform(0.4, 3.0))
    # SIGKILL the engine (strace's child) mid-workload
    kids = open(f'/proc/{s.p.pid}/task/{s.p.pid}/children').read().split()
    eng = int(kids[0])
    os.kill(eng, signal.SIGKILL)
    s.p.wait()
    wk.wait()
    s._waitfree()
    written, synced, ops = parse_trace(tr, st)
    crash = os.path.join(W, f'r{i}.crash'); shutil.rmtree(crash, ignore_errors=True); shutil.copytree(st, crash)
    res = {'lane': 'power', 'run': i, 'unsynced': {k: written[k] - synced.get(k, 0) for k in written if written[k] != synced.get(k, 0)}}
    # rename audit: a rename into a live name followed by a journal fsync before its directory's fsync
    viol = []
    pending = {}
    for op in ops:
        if op[0] in ('renameat', 'renameat2', 'linkat'):
            paths = op[2]
            dst = paths[-1] if paths else ''
            d = os.path.dirname(dst.replace(st + '/', '')) if dst.startswith(st) else None
            if d is not None and '/tmp' not in '/' + d:
                pending[d] = dst
        elif op[0] == 'fsync':
            rel = op[1]
            if rel in pending:
                pending.pop(rel)
            if rel == 'journal/visibility.log' and pending:
                viol.append(sorted(pending.keys()))
                pending = {}
    res['rename_audit'] = viol[:5]
    for img in ('A', 'B', 'C'):
        x = os.path.join(W, f'r{i}{img}.store'); shutil.rmtree(x, ignore_errors=True); shutil.copytree(crash, x)
        for rel, sz in synced.items():
            if rel.startswith('segments/') or rel == 'journal/visibility.log':
                p = os.path.join(x, rel)
                if os.path.exists(p) and os.path.getsize(p) > sz:
                    if img == 'B' and rel == 'journal/visibility.log':
                        b = open(p, 'rb').read()
                        end = frames_end(b, sz)
                        keep = sz + max(1, (end - sz) // 2) if end > sz else sz
                        os.truncate(p, keep)
                    else:
                        os.truncate(p, sz)
        if img == 'B':
            # a write in flight at the power loss, partly persisted: half of a frame past the durable end
            p = os.path.join(x, 'journal', 'visibility.log')
            b = open(p, 'rb').read()
            fr = []
            off = 0
            while off + 20 <= len(b) and b[off:off + 4] == b'ZSJ1':
                n = struct.unpack('>I', b[off + 16:off + 20])[0]
                if off + 24 + n > len(b): break
                fr.append((off, 24 + n)); off += 24 + n
            if os.path.getsize(p) == off and fr:
                o, n = fr[-1]
                with open(p, 'ab') as f:
                    f.write(b[o:o + n // 2])
        if img in ('A', 'B'):
            open(os.path.join(x, 'journal', 'visibility.ack'), 'wb').write(ack_open)
        o, msg = try_open(x, fake=True)
        r = dict(res, image=img, open_newboot=o, msg=msg[-260:])
        if o != 'opened':
            r['salvage'] = salvage(x)
        c = L.check_store(ZBIN, x, W, [bled, led], histkeys=24)
        r.update({k: c.get(k) for k in ('open', 'open_msg', 'check', 'violations', 'verify_bad')})
        L.matrix_row(OUT, r)
        print(json.dumps({k: r.get(k) for k in ('run', 'image', 'unsynced', 'rename_audit', 'open_newboot', 'msg', 'salvage', 'open', 'violations', 'verify_bad', 'check')})[:900], flush=True)
        if not r.get('violations') and not r.get('verify_bad') and r.get('open') == 'ok':
            shutil.rmtree(x, ignore_errors=True)
    shutil.rmtree(st, ignore_errors=True)

if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    open(FAKE, 'w').write('00000000-0000-4000-8000-00000000f24c\n')
    base, bled = L.prep_base(ZBIN, W, 'base', 2407, ops=30, nkeys=24, workers=4)
    rnd = random.Random(int(os.environ.get('RSEED', '77')))
    for i in range(int(os.environ.get('RUNS', '10'))):
        run_one(i, base, bled, rnd)
