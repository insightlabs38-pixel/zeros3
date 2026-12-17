# DF81: selected-plan regret of the candidate against the baseline (first DF81PLANNED per arm and family in ab-cold.txt)
import re, sys
seen = {}
for l in open(sys.argv[1]):
    f = l.rstrip('\n').split('\t')
    if len(f) < 4 or 'DF81PLANNED' not in l:
        continue
    d = dict(re.findall(r'(\w+):([^ }]+)', l))
    if 'Objective' in d:
        seen.setdefault((f[0], f[1]), d)
for fam in ['dev', 'holdout', 'holdout2']:
    b, c = seen[('base', fam)], seen[('cand', fam)]
    r = lambda k: '%s %+.3f%%' % (k, 100 * (float(c[k]) / float(b[k]) - 1))
    print(fam, r('Objective'), r('Bytes'), r('WholeUS'), r('SparseUS'), r('Cold4KUS'), 'forms', [(k, b[k], c[k]) for k in ('Deltas', 'LocalDeltas', 'Pins', 'CDC')])
