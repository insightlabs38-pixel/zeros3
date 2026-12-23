#!/usr/bin/env python3
"""Cost of protecting a whole store: F47's candidate (8+2, 64 KiB slices) against this engine, interleaved, each on a
fresh copy, twice per round (A/A). usage: encode_ab.py F47BIN BIN TMP ROUNDS STORE..."""
import json, os, shutil, subprocess, sys, time
f47, new, tmp, rounds = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
def run(cmd):
    t = time.time(); p = subprocess.Popen(cmd, stdout=subprocess.PIPE); out = p.stdout.read()
    _, st, ru = os.wait4(p.pid, 0)
    assert os.waitstatus_to_exitcode(st) == 0, (cmd, out)
    return json.loads(out), dict(wall=round(time.time() - t, 3), cpu=round(ru.ru_utime + ru.ru_stime, 3), rss_mb=ru.ru_maxrss >> 10, write_mb=round(ru.ru_oublock * 512 / 1e6, 1))
for store in sys.argv[5:]:
    for r in range(rounds):
        for arm in ('f47', 'new', 'new', 'f47'):
            shutil.rmtree(tmp, ignore_errors=True); subprocess.check_call(['cp', '-a', store, tmp]); os.sync()
            b = f47 if arm == 'f47' else new
            run([b, 'protect', 'init', '-store', tmp] + (['-k', '8', '-m', '2'] if arm == 'f47' else []))
            rep, ru = run([b, 'protect', 'sync', '-store', tmp])
            _, idle = run([b, 'protect', 'sync', '-store', tmp])
            e = rep['encoded']
            print(json.dumps(dict(store=store.split('/')[-2], arm=arm, pack_mb=round(e['pack_bytes'] / 1e6, 1), **ru,
                  mb_per_cpu_s=round(e['pack_bytes'] / 1e6 / ru['cpu']), idle_cpu=idle['cpu'], set_mb=round(e['written_bytes'] / 1e6, 1))), flush=True)
shutil.rmtree(tmp, ignore_errors=True)
