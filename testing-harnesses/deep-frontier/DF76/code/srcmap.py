# srcmap.py OLD NEW: rewrite NEW's "Source map" line numbers: each entry's old line text is found in NEW.
import sys, re
old = open(sys.argv[1]).read().split('\n'); new = open(sys.argv[2]).read().split('\n')
out = []; changed = 0
for idx, line in enumerate(new):
    m = re.match(r'^//\s+(\d+)    (\S.*)$', line)
    if m and idx < 400 and int(m.group(1)) > 1:
        n = int(m.group(1)); text = old[n-1]
        hits = [i for i, l in enumerate(new) if l == text]
        if len(hits) != 1:
            sys.exit('ambiguous or missing section header for map line %r (%d hits)' % (line, len(hits)))
        nn = hits[0] + 1
        if nn != n:
            line = line.replace('%*d' % (len(m.group(1)), n), '%*d' % (len(m.group(1)), nn), 1); changed += 1
    out.append(line)
open(sys.argv[2], 'w').write('\n'.join(out)); print('updated', changed)
