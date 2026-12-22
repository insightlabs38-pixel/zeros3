#!/usr/bin/env python3
"""Lifecycle of per-pack protection sets over a history built with protection on (life-* outputs) against the
copy baseline (every newly born pack copied once to another domain: DF119 -base capture / peer copy).
I/O is counted from the engine's own protect reports (encode reads = verify + encode = 2x pack bytes)."""
import gzip, json, os, sys
for d in sys.argv[1:]:
    steps = [json.loads(l) for l in open(os.path.join(d, 'build.jsonl'))]
    enc_packs = enc_bytes = written = retired = kept_max = deferred = 0
    bad = 0
    for st in steps:
        for p in st.get('Protect') or []:
            e = p['encoded']
            enc_packs += e['packs']; enc_bytes += e['pack_bytes']; written += e['written_bytes']
            retired += p['retired_bytes']; kept_max = max(kept_max, p['orphan_sets_kept'])
            deferred += 1 if p.get('deferred') else 0
            bad += len(p.get('bad') or [])
    invd = os.path.join(d, 'inv')
    invs = [json.load(gzip.open(os.path.join(invd, f))) for f in sorted(os.listdir(invd))]
    seen, born = set(), 0
    for inv in invs:
        for p in inv['packs']:
            if p['id'] not in seen:
                seen.add(p['id']); born += p['size']
    final = sum(p['size'] for p in invs[-1]['packs'])
    reads = 2 * enc_bytes
    row = {'store': os.path.basename(d), 'steps': len(steps), 'final_pack_bytes': final, 'born_pack_bytes': born,
           'churn': round(born / final, 2), 'encoded_pack_bytes': enc_bytes, 'encoded_over_born': round(enc_bytes / born, 3),
           'set_bytes_written': written, 'set_bytes_retired': retired, 'max_orphans_kept': kept_max, 'deferred_passes': deferred, 'bad': bad,
           'protect_io_per_final_byte': round((reads + written) / final, 2), 'protect_writes_per_final_byte': round(written / final, 3),
           'copy_io_per_final_byte': round(born / final, 2)}
    print(json.dumps(row))
