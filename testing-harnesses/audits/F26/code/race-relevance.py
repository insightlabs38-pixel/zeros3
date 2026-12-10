#!/usr/bin/env python3
"""race-relevance.py PROBE_JSONL RACE_TSV [OUT_TSV]

Reads the goroutine probe (eng-gor patch: zeros3_g1probe_test.go dump fields gor_created, gor_base, gor_runs,
gor_pauses; one line per process, root = the outermost test's -test.run) from an authority-mode -batch 0 run and
classifies every root test:
  sequential  every process of the test created no goroutine beyond one per started test (extra = created - base
              - runs <= 0) and paused no parallel test. TSAN can only report a race between two goroutines of
              one process, so such a test cannot produce a race report.
  concurrent  any process of the test created extra goroutines or paused a parallel subtest.
  unprobed    no process record (the test never reached the dump, e.g. killed from outside): fail closed, keep it.
Then prints the share of the DF64 authority-race lane's test seconds held by sequential tests (modeled saving: those
tests could leave the race build and run once in the non-race hook lane).
Limits, kept fail-closed by construction: goroutines created before the baseline (package init, TestMain before
m.Run) are invisible; the engine starts none there. The runtime cleanup goroutine (one AddCleanup that unmaps
memory) is not counted.
"""
import json, re, sys


def main():
    procs = {}
    for line in open(sys.argv[1]):
        try:
            r = json.loads(line)
        except ValueError:
            continue
        m = re.fullmatch(r'\^\((\w+)\)\$', r.get('root', ''))
        if not m:
            continue
        procs.setdefault(m.group(1), []).append(r)
    race = {}
    for line in open(sys.argv[2]):
        if line.startswith('#'):
            continue
        f = line.rstrip('\n').split('\t')
        if len(f) >= 3:
            race[f[1]] = float(f[2] or 0)
    cls, extra_of = {}, {}
    for t in race:
        ps = procs.get(t)
        if not ps:
            cls[t] = 'unprobed'
            continue
        if any('gor_created' not in p for p in ps):
            cls[t] = 'unprobed'
            continue
        extra = max(p['gor_created'] - p['gor_base'] - p['gor_runs'] for p in ps)
        pauses = sum(p.get('gor_pauses', 0) for p in ps)
        extra_of[t] = (extra, pauses, len(ps))
        cls[t] = 'sequential' if extra <= 0 and pauses == 0 else 'concurrent'
    total = sum(race.values())
    out = open(sys.argv[3], 'w') if len(sys.argv) > 3 else None
    if out:
        out.write('# test\tclass\tmax_extra_goroutines\tpaused_parallel\tprocesses\tdf64_race_seconds\n')
        for t in sorted(race):
            e = extra_of.get(t, ('-', '-', 0))
            out.write('%s\t%s\t%s\t%s\t%s\t%.2f\n' % (t, cls[t], e[0], e[1], e[2], race[t]))
    print('# class\ttests\tdf64_race_test_seconds\tshare (modeled)')
    for c in ('sequential', 'concurrent', 'unprobed'):
        ts = [t for t in race if cls[t] == c]
        s = sum(race[t] for t in ts)
        print('%s\t%d\t%.0f\t%.1f%%' % (c, len(ts), s, 100 * s / total if total else 0))


if __name__ == '__main__':
    main()
