#!/usr/bin/env python3
"""Holdout H6 M2 supplement (added after the frozen M2 case missed the mutant; labelled post-freeze).

The frozen Domain 1 byte-flip cases flip payload byte +24 of the middle frame and byte +22 of the last frame.
Under mutant M2 (journal frame CRC not checked on read) both stores are still refused, but by the payload decoder
("manifest binary: invalid UTF-8", "invalid character 'Z'"), so the frozen criterion does not flag the mutant.
This sweep flips each byte of the middle frame in turn (XOR 0x01, one store per position) and opens the store with
the mutant and with the unmodified DF49 build. A position is a detection when the mutant opens the store and the
ledger oracle or verify -deep reports a problem (content mismatch), or when the mutant opens a store the baseline
refuses (refusal lost). Packs are hardlinked from the base store (packs are written once and never rewritten in
place); a SHA-256 of every base pack is taken before and after to show that no case changed them."""
import os, sys, json, shutil, hashlib, glob
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L
import d1_boot as B

MUT = os.environ.get('MUTBIN', '/home/user/mut/bin/zeros3-m2')
BASEBIN = os.environ.get('BASEBIN', '/home/user/bin/zeros3-df49')
W = B.W
BASE = os.path.join(W, 'base.store')
BLED = os.path.join(W, 'base.ledger')
OUT = os.path.join(W, 'm2sweep.matrix.jsonl')


def packsum():
    h = hashlib.sha256()
    for p in sorted(glob.glob(os.path.join(BASE, 'packs', '**', '*'), recursive=True)):
        if os.path.isfile(p):
            h.update(p.encode()); h.update(L.sha_file(p).encode())
    return h.hexdigest()


def mkstore(jbytes):
    st = os.path.join(W, 'sweep.store')
    shutil.rmtree(st, ignore_errors=True)
    os.makedirs(st)
    for n in os.listdir(BASE):
        s, d = os.path.join(BASE, n), os.path.join(st, n)
        if n == 'packs':
            shutil.copytree(s, d, copy_function=os.link)
        elif os.path.isdir(s):
            shutil.copytree(s, d, symlinks=True)
        else:
            shutil.copy2(s, d)
    open(os.path.join(st, 'journal', 'visibility.log'), 'wb').write(jbytes)
    return st


def opens(zbin, st):
    s = L.Serve(zbin, st, W)
    if s.up:
        s.term()
        return True, ''
    s.wait(10)
    return False, open(os.path.join(W, 'serve.log'), errors='replace').read().splitlines()[-1][-200:]


if __name__ == '__main__':
    before = packsum()
    jp = os.path.join(BASE, 'journal', 'visibility.log')
    b, fr, end = B.frames(jp)
    o, n = fr[len(fr) // 2]
    det = 0
    for i in range(n):
        bb = bytearray(b); bb[o + i] ^= 0x01
        st = mkstore(bytes(bb))
        base_open, base_msg = opens(BASEBIN, st)
        st = mkstore(bytes(bb))
        m_open, m_msg = opens(MUT, st)
        r = {'pos': i, 'region': 'header' if i < 20 else ('crc' if i >= n - 4 else 'payload'), 'baseline_open': base_open,
             'baseline_msg': base_msg, 'mutant_open': m_open, 'mutant_msg': m_msg}
        if m_open:
            st = mkstore(bytes(bb))
            c = L.check_store(MUT, st, W, [BLED], histkeys=24)
            r.update({('after_' + k): v for k, v in c.items() if k in ('check', 'violations', 'verify_bad')})
            r['content_mismatch'] = bool(c.get('violations')) or bool(c.get('verify_bad'))
        r['refusal_lost'] = m_open and not base_open
        r['detected'] = r['refusal_lost'] or r.get('content_mismatch', False)
        det += r['detected']
        L.matrix_row(OUT, r)
        print(json.dumps(r)[:300], flush=True)
    shutil.rmtree(os.path.join(W, 'sweep.store'), ignore_errors=True)
    after = packsum()
    L.matrix_row(OUT, {'summary': True, 'frame_offset': o, 'frame_len': n, 'positions': n, 'detected': det,
                       'packs_unchanged': before == after})
    print('detected', det, 'of', n, 'packs unchanged', before == after)
