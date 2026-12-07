#!/usr/bin/env python3
"""Domain 2: damage to a live manifest while a server runs maintenance.

The DF48 memo and DF49 live graph let a *scheduled* pass reuse closures it
verified earlier, re-reading only one rotation slice of the live manifests per
mark (markMemoRotation = 8). An *explicit* pass (POST /_zeros3/v1/maintenance)
reads every manifest. This lane damages one live manifest in place (injected
fault: an in-place edit of a disposable store), then makes unrelated garbage
(deletes other objects, history pruned to keep 0) and records, pass by pass
from the server's own pass log:
  - how many passes ran before one reported the damage (detection latency),
  - what those passes deleted meanwhile (unrelated dead data only?),
  - that the damaged object's chunks survived (restore the manifest bytes and
    read the object back exactly), and that every other live object reads back
    exactly (bytes the driver wrote itself, an independent oracle),
then verify -deep after a clean stop.
Cases: scheduled|explicit x flip (a hex digit inside the manifest: still
parses) | trunc (half the file) | gone (file removed)."""
import os, sys, json, random, shutil, subprocess, time, hashlib, glob, re
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d2d')
NL, ND = int(os.environ.get('NL', '64')), int(os.environ.get('ND', '32'))


def passes_from_log(logp, off):
    out = []
    with open(logp, 'rb') as f:
        f.seek(off)
        for line in f.read().decode(errors='replace').splitlines():
            m = re.search(r'maintenance pass(?: failed)?: (\{.*\})$', line)
            if m:
                try:
                    out.append(json.loads(m.group(1)))
                except ValueError:
                    pass
    return out


def summary(r):
    return {k: r.get(k) for k in ('pass', 'live_set_ok', 'damage', 'damaged_chunks', 'chunks_deleted', 'manifests_deleted',
                                 'bytes_reclaimed', 'packs_retired', 'graph_mark', 'graph_manifest_reads', 'mark_reused',
                                 'tmp_files_deleted', 'deferred')} | {'issues': len(r.get('issues') or [])}


def find_manifest(store, etag):
    """The loose manifest file that carries this object's ETag (driver-side lookup: the
    manifest is binary ZMF2 and names the object's MD5 in hex)."""
    hits = []
    for p in glob.glob(os.path.join(store, 'manifests', '**', '*'), recursive=True):
        if os.path.isfile(p):
            try:
                b = open(p, 'rb').read()
            except OSError:
                continue
            if etag.encode() in b:
                hits.append(p)
    return hits


def get_exact(W, key, want):
    out = os.path.join(W, 'get.tmp')
    if os.path.exists(out):
        os.remove(out)
    r = L.c24(W, 'raw', '-m', 'GET', '-p', f'/f24/{key}', '-o', out, timeout=60)
    st = r.stdout.split()[0] if r.stdout else r.stderr[:80]
    ok = st == 'status=200' and os.path.exists(out) and hashlib.sha256(open(out, 'rb').read()).hexdigest() == want
    return ok, st


def case(mode, dmg, seed):
    name = f'{mode}-{dmg}-{seed}'
    work = os.path.join(W, name)
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    st = os.path.join(work, 'store')
    logp = os.path.join(work, 'serve.log')
    extra = ['-maintenance', 'gc', '-maintenance-keep-versions', '0',
             '-maintenance-interval', '1s' if mode == 'scheduled' else '0']
    s = L.Serve(ZBIN, st, W, extra=extra, env={'ZEROS3_SMALL_OBJECT_STORAGE': 'loose'}, log=logp)
    assert s.up, 'serve did not start'
    rnd = random.Random(seed)
    L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24', check=False)
    want, md5 = {}, {}
    for i in range(NL + ND):
        key = (f'L{i:03d}' if i < NL else f'D{i - NL:03d}')
        n = rnd.choice([3000, 20000, 70000, 300000])
        body = rnd.randbytes(n)
        bf = os.path.join(work, 'body.tmp')
        open(bf, 'wb').write(body)
        r = L.c24(W, 'raw', '-m', 'PUT', '-p', f'/f24/{key}', '-body', bf, timeout=60)
        assert r.stdout.startswith('status=200'), r.stdout[:200]
        want[key] = hashlib.sha256(body).hexdigest()
        md5[key] = hashlib.md5(body).hexdigest()

    def kick():
        L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=60)

    sbody = os.path.join(work, 'scratch.tmp')

    def step():
        """One write that makes a pass due: a scheduled pass runs only after a change (dirty gate)."""
        open(sbody, 'wb').write(rnd.randbytes(5000))
        L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24/S000', '-body', sbody, timeout=60)
        if mode == 'explicit':
            kick()
        time.sleep(1.2)

    for _ in range(40):
        if len(passes_from_log(logp, 0)) >= 3:
            break
        step()
    victim = f'L{rnd.randrange(NL):03d}'
    mf = find_manifest(st, md5[victim])
    row = {'case': name, 'mode': mode, 'damage': dmg, 'victim': victim, 'manifest_files': len(mf)}
    if len(mf) != 1:
        row['error'] = 'manifest not found uniquely'
        s.term()
        return row
    mf = mf[0]
    orig = open(mf, 'rb').read()
    off0 = os.path.getsize(logp)
    before = len(passes_from_log(logp, 0))
    # injected fault: in-place damage of the victim's manifest
    if dmg == 'flip':
        # one hex digit of the ETag the manifest carries: the file still decodes, but no longer hashes to its key
        b = bytearray(orig)
        j = orig.index(md5[victim].encode()) + 5
        b[j] = ord('0') if b[j] != ord('0') else ord('1')
        open(mf, 'r+b').write(bytes(b))
    elif dmg == 'tail':
        b = bytearray(orig)
        b[-1] ^= 0x01
        open(mf, 'r+b').write(bytes(b))
    elif dmg == 'trunc':
        os.truncate(mf, len(orig) // 2)
    elif dmg == 'gone':
        os.rename(mf, mf + '.f24-moved')
    row['damage_at'] = time.time()
    # unrelated garbage, one change per step so each scheduled pass is a delta mark: delete a D object
    # (history pruned to keep 0 by every pass), else overwrite the scratch object S000
    seen, det, i = [], None, 0
    while i < 40:
        if i < ND:
            L.c24(W, 'raw', '-m', 'DELETE', '-p', f'/f24/D{i:03d}', timeout=60)
            if mode == 'explicit':
                kick()
            time.sleep(1.2)
        else:
            step()
        i += 1
        seen = passes_from_log(logp, off0)
        if det is None:
            for k, r in enumerate(seen):
                if r.get('issues') or r.get('damage') or not r.get('live_set_ok', True):
                    det = k + 1
                    break
        if det is not None and len(seen) >= det + 2:
            break
    row['steps'] = i
    row['passes_after_damage'] = [summary(r) for r in seen]
    row['passes_to_detect'] = det
    row['deleted_before_detect'] = {
        'chunks': sum(r.get('chunks_deleted', 0) for r in seen[:(det - 1) if det else len(seen)]),
        'manifests': sum(r.get('manifests_deleted', 0) for r in seen[:(det - 1) if det else len(seen)]),
        'bytes': sum(r.get('bytes_reclaimed', 0) for r in seen[:(det - 1) if det else len(seen)])}
    row['detect_pass'] = summary(seen[det - 1]) if det else None
    if det:
        row['detect_issue'] = (seen[det - 1].get('issues') or [{}])[0]
    # one more explicit pass with the damage still present, after a fresh garbage change: must refuse deletion
    off1 = os.path.getsize(logp)
    step()
    kick()
    time.sleep(1.5)
    ex = passes_from_log(logp, off1)
    row['explicit_with_damage'] = [summary(r) for r in ex[:2]]
    # victim GET while damaged
    row['victim_get_damaged'] = get_exact(W, victim, want[victim])[1]
    # repair: put the original bytes back, then every live object must read exactly
    if dmg == 'gone':
        os.rename(mf + '.f24-moved', mf)
    else:
        open(mf, 'wb').write(orig)
    off2 = os.path.getsize(logp)
    kick()
    time.sleep(1.5)
    row['explicit_after_repair'] = [summary(r) for r in passes_from_log(logp, off2)[:2]]
    bad = []
    for i in range(NL):
        key = f'L{i:03d}'
        ok, stt = get_exact(W, key, want[key])
        if not ok:
            bad.append(f'{key}:{stt}')
    row['live_exact'] = NL - len(bad)
    row['live_bad'] = bad
    dgone = sum(1 for i in range(ND) if L.c24(W, 'raw', '-m', 'HEAD', '-p', f'/f24/D{i:03d}').stdout.startswith('status=404'))
    row['dead_absent'] = dgone
    row['term'] = s.term()
    v = L.run([ZBIN, 'verify', '-store', st, '-deep', '-json'], timeout=600)
    try:
        vj = json.loads(v.stdout)
        row['verify'] = {k: vj.get(k) for k in ('ok', 'missing', 'corrupt', 'invalid') if k in vj} | {'rc': v.returncode}
    except ValueError:
        row['verify'] = {'rc': v.returncode, 'out': (v.stdout + v.stderr)[-300:]}
    return row


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    cases = sys.argv[1:] or ['scheduled-flip', 'explicit-flip']
    seeds = [int(x) for x in os.environ.get('SEEDS', '1').split(',')]
    with open(os.path.join(W, 'damage.matrix.jsonl'), 'a') as out:
        for c in cases:
            mode, dmg = c.split('-')
            for sd in seeds:
                r = case(mode, dmg, sd)
                out.write(json.dumps(r) + '\n')
                out.flush()
                print(json.dumps({k: r.get(k) for k in ('case', 'victim', 'passes_to_detect', 'deleted_before_detect', 'live_exact',
                                                        'live_bad', 'dead_absent', 'victim_get_damaged', 'verify', 'error')}), flush=True)
