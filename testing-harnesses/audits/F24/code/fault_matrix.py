#!/usr/bin/env python3
"""Build FAULT_MATRIX.tsv from the matrix receipts under raw/ (one row per receipt row).

usage: fault_matrix.py RAW_DIR OUT_TSV   (prints per-file and total counts)
Columns: source, cut, operation, reached, acknowledged set, expected/actual, integrity/refusal, resume outcome,
evidence. 'unsafe' is the receipt's own verdict (its 'unsafe' or 'bad' field, else oracle violations or a verify
failure). Receipts under raw/superseded and files named *superseded* are listed with status superseded."""
import os, sys, json, glob

RAW, OUT = sys.argv[1], sys.argv[2]
SKIP = ('proxy', 'ctrace/', 'smoke/', 'd2probe/', 'cost.jsonl', 'deep.jsonl', 'points.jsonl')


def s(v, n=120):
    t = v if isinstance(v, str) else json.dumps(v, sort_keys=True)
    return ' '.join(str(t).split())[:n].replace('\t', ' ')


def verdict(r):
    if 'unsafe' in r:
        return bool(r['unsafe'])
    if 'bad' in r:
        return bool(r['bad'])
    for k in ('violations', 'after_violations'):
        if r.get(k):
            return True
    if r.get('verify_bad') or r.get('after_verify_bad') or r.get('live_bad'):
        return True
    return False


SUPERSEDED_BY = {
    'd2t/': 'reader v1 trial (stale-ledger false positive), superseded by d2t3 and d2b',
    'd2t2/': 'reader v1 trial (stale-ledger false positive), superseded by d2t3 and d2b',
}


def override(rel, r):
    """Harness-defect rows whose receipt verdict is not an engine outcome (each one explained in DECISIONS.md)."""
    for pre, why in SUPERSEDED_BY.items():
        if rel.startswith(pre):
            return 'superseded: ' + why
    if rel.startswith('d3f/') and str(r.get('case', '')).startswith('mpu-k'):
        return 'superseded: mpu v1 (harness PUT zz-big counted as invented; cuts never reached the multipart pack), see mpu2 rows'
    if rel.startswith('holdout/h3/') and r.get('case') == 'b-remote':
        return 'superseded: end-of-run restores refused for host scratch disk full, see b-remote-recheck row'
    if rel.startswith('d1s-kill-fresh/') and r.get('phase') == 'startup' and 'no such file' in str(r.get('check')) \
            and r.get('open') == 'ok' and not r.get('verify_bad'):
        return 'safe: killed while creating the store, before any request; reopen and verify -deep ok, nothing acknowledged (ledger check not applicable)'
    return None


def row(path, i, r):
    rel = os.path.relpath(path, RAW)
    sup = 'superseded' in rel
    ov = override(rel, r)
    if ov and ov.startswith('superseded'):
        sup = True
    src = os.environ.get('F24_SOURCE_LABEL', 'a43758fb DF49')
    if rel.startswith('holdout/h6/'):
        src = 'mutant ' + rel.split('/')[2] + ' of a43758fb'
    elif 'old' in r or rel.startswith('holdout/h5'):
        src = 'a43758fb DF49 + older readers'
    cut = r.get('cut') or r.get('k') or r.get('k1') or r.get('pos') or r.get('case') or r.get('run')
    if isinstance(cut, dict):
        cut = cut.get('k') or cut.get('reached') or cut
    op = r.get('lane') or r.get('op') or r.get('cmd') or r.get('case') or r.get('mode') or ''
    if r.get('case') and r.get('lane') and r.get('case') != r.get('lane'):
        op = f"{r['lane']}:{r['case']}"
    if r.get('image'):
        op = f"{op} image {r['image']}"
    reached = r.get('reached') or r.get('final') or (r.get('cut1') or {}).get('reached') if isinstance(r.get('cut1'), dict) else r.get('reached') or r.get('final')
    acked = r.get('acked') or ''
    chk = r.get('check') or r.get('after_check') or (r.get('oracle') or {}).get('check') if isinstance(r.get('oracle'), dict) else r.get('check') or r.get('after_check')
    exp_act = f"expected: no acknowledged op lost, no invented or wrong content, no unsafe deletion; actual: {s(chk or r.get('violations') or r.get('deleted_payload') or '', 90)}"
    integ = []
    if r.get('open') is not None:
        integ.append(f"open={s(r['open'], 30)}")
    if r.get('msg') or r.get('msg1'):
        integ.append('msg=' + s(r.get('msg') or r.get('msg1'), 90))
    if r.get('rc') is not None:
        integ.append(f"rc={r['rc']}")
    if r.get('out'):
        integ.append('out=' + s(r['out'], 90))
    resume = r.get('resume') or r.get('after_rerun') or r.get('rerun_rc') or r.get('same_boot_retry') or r.get('salvage') or ''
    v = verdict(r)
    status = 'superseded (harness defect, see DECISIONS)' if sup else ('UNSAFE' if v else 'safe')
    if ov:
        status, v = ov, False
    if rel.startswith('holdout/h6/'):
        d = r.get('deleted_before_detect') or {}
        hit = v or r.get('detected') or (rel.startswith('holdout/h6/m5') and any(d.values()))
        status = ('mutant detected' if hit else 'mutant not flagged by this row') + ' (a mutant row; see HOLDOUT.md results)'
    return [src, s(cut, 40), s(op, 60), s(reached, 80), s(acked, 30), exp_act, s('; '.join(integ), 200),
            s(resume, 120), f"raw/{rel}:{i + 1} [{status}]"], v, sup


out, tot, uns = [], 0, 0
per = []
for p in sorted(glob.glob(os.path.join(RAW, '**', '*.jsonl'), recursive=True)):
    rel = os.path.relpath(p, RAW)
    if any(x in rel for x in SKIP):
        continue
    n = u = 0
    for i, l in enumerate(open(p)):
        try:
            r = json.loads(l)
        except ValueError:
            continue
        if r.get('summary'):
            continue
        cols, v, sup = row(p, i, r)
        out.append(cols)
        n += 1
        if not sup and not rel.startswith('holdout/h6/'):
            tot += 1
            u += v
    uns += u
    per.append((rel, n, u))
with open(OUT, 'w') as f:
    f.write('\t'.join(['source', 'cut', 'operation', 'reached', 'acknowledged_set', 'expected_actual', 'integrity_refusal',
                       'resume_outcome', 'evidence']) + '\n')
    for c in out:
        f.write('\t'.join(c) + '\n')
for rel, n, u in per:
    print(f'{rel}\t{n}\t{u}')
print(f'TOTAL non-superseded non-mutant rows {tot}, unsafe {uns}; all rows {len(out)}')
