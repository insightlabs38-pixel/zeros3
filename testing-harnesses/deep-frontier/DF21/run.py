#!/usr/bin/env python3
"""Run one DF21 command and append its resource receipt.

usage: run.py RECEIPTS.jsonl LOG -- COMMAND...

The command's stdout and stderr go to LOG. The receipt records the exact
command, the engine revision, wall and CPU seconds, peak RSS of the child
and the exit status (PASS, FAIL or TIMEOUT when the test binary reports a
panic: test timed out).
"""
import hashlib, json, os, resource, subprocess, sys, time


def main():
    receipts, log = sys.argv[1], sys.argv[2]
    cmd = sys.argv[sys.argv.index('--') + 1:]
    rev = subprocess.run(['git', '-C', os.path.dirname(os.path.abspath(__file__)), 'rev-parse', 'HEAD'],
                         capture_output=True, text=True).stdout.strip()
    dirty = subprocess.run(['git', '-C', os.path.dirname(os.path.abspath(__file__)), 'status', '--porcelain', '--untracked-files=no'],
                           capture_output=True, text=True).stdout.strip() != ''
    top = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../..'))
    # Exact source fingerprint: the revision plus hashes of the engine and DF20 and DF21 harnesses as run.
    src = {f: hashlib.sha256(open(os.path.join(top, f), 'rb').read()).hexdigest()[:16]
           for f in ('zeros3.go', 'zeros3_df20_linux_test.go', 'zeros3_df21_layout_linux_test.go', 'zeros3_df21_scale_linux_test.go', 'zeros3_df21_locator_linux_test.go') if os.path.exists(os.path.join(top, f))}
    t0 = time.time()
    with open(log, 'wb') as out:
        rc = subprocess.run(cmd, stdout=out, stderr=subprocess.STDOUT).returncode
    wall = time.time() - t0
    ru = resource.getrusage(resource.RUSAGE_CHILDREN)
    text = open(log, 'rb').read()
    status = 'PASS' if rc == 0 else ('TIMEOUT' if b'test timed out' in text else 'FAIL')
    if rc == 0 and b'--- SKIP' in text and b'--- PASS' not in text:
        status = 'SKIP'
    rec = {'command': cmd, 'env': {k: v for k, v in os.environ.items() if k.startswith(('ZEROS3_', 'GOMAXPROCS'))},
           'revision': rev, 'dirty': dirty, 'source': src, 'log': log, 'status': status, 'exit': rc, 'wall_s': round(wall, 2),
           'cpu_s': round(ru.ru_utime + ru.ru_stime, 2), 'peak_rss_mib': ru.ru_maxrss // 1024, 'finished': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}
    with open(receipts, 'a') as f:
        f.write(json.dumps(rec) + '\n')
    print(json.dumps(rec))
    sys.exit(rc)


if __name__ == '__main__':
    main()
