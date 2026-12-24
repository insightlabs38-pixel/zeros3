#!/usr/bin/env python3
"""E2: capture an application-state history (code/e2_appstate.py output) into ZeroS3 by each arm.
usage: e2_capture.py OUT.jsonl WORK ROUNDS PIN CAND HISTDIR
Order: s00 (import), s01..sNN as next generations, f01..fMM on a fork of the generation of the fork point, then
d01..d03 (dense random control) after sNN.
Arms: pin-write (`volume write -offset 0` of each whole raw image through stdin; fork with `volume fork`), pin-aa (the
same, A/A), pin-new (`volume import` of each raw image as a new volume: no lineage), cand-raw (`import -format raw
-into VOL -expect GEN`), cand-ovl (`import -format qcow2 -into VOL -expect GEN` of the qcow2 overlay of the step).
Rounds interleave and rotate the arms. Round 1 also checks every generation's SHA-256 against the manifest, settles the
store (repack -recompress, gc) and times a whole read (volume digest) of the last generation."""
import json, os, shutil, subprocess, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from meas import timed, du

OUT, WORK, ROUNDS, PIN, CAND, H = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4], sys.argv[5], sys.argv[6]
ENV = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
man = json.load(open(os.path.join(H, 'manifest.json')))
main = sorted(k for k in man if k.startswith('s'))
fork = sorted(k for k in man if k.startswith('f'))
dense = sorted(k for k in man if k.startswith('d'))
forkat = man[fork[0]]['base'] if fork else None
log = open(OUT, 'a')
os.makedirs(WORK, exist_ok=True)

def emit(d):
    d['t'] = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()); log.write(json.dumps(d) + '\n'); log.flush()

def js(cmd):
    r = subprocess.run(cmd, capture_output=True, text=True, env=ENV, check=True)
    return json.loads(r.stdout)

def arm(name, rnd):
    st = os.path.join(WORK, 'st-' + name)
    shutil.rmtree(st, ignore_errors=True)
    bin = CAND if name.startswith('cand') else PIN
    heads = {}   # chain name -> (volume, generation)
    gens = []    # (volume, generation, step) for the exactness check
    before = 0
    seq = [('main', k) for k in main] + [('fork', k) for k in fork] + [('main', k) for k in dense]
    for chain, k in seq:
        raw = os.path.join(H, k + '.raw')
        rec = dict(arm=name, round=rnd, step=k, chain=chain)
        if chain == 'fork' and 'fork' not in heads:
            v, g = heads['forkpoint']
            if name != 'pin-new':
                f = js([bin, 'volume', 'fork', '-store', st, '-gen', str(g), v])
                heads['fork'] = (f['volume'], f['generation'])
        if k == 's00' or name == 'pin-new':
            r = timed([bin, 'volume', 'import', '-store', st, raw], env=ENV)
        else:
            v, g = heads[chain]
            if name.startswith('pin'):
                with open(raw, 'rb') as f:
                    r = timed([bin, 'volume', 'write', '-store', st, '-offset', '0', '-expect', str(g), v], stdin=f, env=ENV)
            elif name == 'cand-raw':
                r = timed([bin, 'volume', 'import', '-store', st, '-format', 'raw', '-into', v, '-expect', str(g), raw], env=ENV)
            else:
                r = timed([bin, 'volume', 'import', '-store', st, '-format', 'qcow2', '-into', v, '-expect', str(g), os.path.join(H, k + '.qcow2')], env=ENV)
        if r['rc'] != 0:
            rec['error'] = r['err']; emit(rec); return
        o = json.loads(r['out'])
        root = o.get('root', o)
        heads[chain] = (root['volume'], root['generation'])
        if k == forkat:
            heads['forkpoint'] = heads[chain]
        rec.update(wall=r['wall'], cpu=r['cpu'], rss_mb=r['rss_mb'], written=r['written'], generation=root['generation'],
                   commit=o.get('commit'), unchanged=o.get('unchanged'))
        gens.append((root['volume'], root['generation'], k))
        after = du(st); rec['store_bytes'], rec['added'] = after, after - before; before = after
        emit(rec)
    if rnd == 1:
        bad = []
        for v, g, k in gens:
            d = js([bin, 'volume', 'digest', '-store', st, '-gen', str(g), v])['sha256']
            if d != man[k]['sha256']: bad.append(k)
        v, g, k = gens[-1]
        rd = timed([bin, 'volume', 'digest', '-store', st, '-gen', str(g), v], env=ENV)
        s = timed([bin, 'repack', '-store', st, '-apply', '-recompress'], env=ENV)
        gc = timed([bin, 'gc', '-store', st], env=ENV)
        emit(dict(arm=name, round=rnd, what='final', exact_all=not bad, bad=bad, whole_read_wall=rd['wall'], whole_read_cpu=rd['cpu'],
                  settle_wall=s['wall'] + gc['wall'], settle_cpu=s['cpu'] + gc['cpu'], settled_bytes=du(st)))

ARMS = ['pin-write', 'cand-raw', 'cand-ovl', 'pin-aa', 'pin-new']
for rnd in range(1, ROUNDS + 1):
    order = ARMS[rnd - 1:] + ARMS[:rnd - 1]
    for a in order:
        if a == 'pin-new' and rnd > 1:
            continue  # storage comparator, once
        arm(a, rnd)
# conventional comparators (no timing): sparse raw copies and the qcow2 overlay chain
raw_alloc = sum(du_f for du_f in (os.lstat(os.path.join(H, k + '.raw')).st_blocks * 512 for k in man))
ovl = sum(os.path.getsize(os.path.join(H, k + '.qcow2')) for k in man if man[k] and man[k].get('base'))
emit(dict(arm='conventional', raw_copies_allocated=raw_alloc, qcow2_chain=ovl + os.lstat(os.path.join(H, 's00.raw')).st_blocks * 512,
          overlays_only=ovl))
