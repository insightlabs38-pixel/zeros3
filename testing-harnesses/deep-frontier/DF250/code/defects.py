#!/usr/bin/env python3
"""DF250 planted defects, after DF247 code/defects.py: each changes one place of zeros3.go, is compiled apart (overlay; the tree is not
touched) and run against TestDF250 and the query tests. usage: defects.py REPO WORK FILES... (test files to build)   one line each: caught or MISSED."""
import concurrent.futures as cf, json, os, subprocess, sys
R, W, FILES = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), sys.argv[3:]
N, C, G, X, Q = 'TestDF250NearestModel', 'TestDF250Correlation', 'TestDF250GraphDoubted', 'TestDF250Refused', 'TestDF247Query|TestDF247IndexPages'
D = [
 ('an approximate answer says it is complete', '	if err == nil && found == nil {\n		found, err = r.exact(ctx)\n		r.res.Complete = true\n	}', '	if err == nil && found == nil {\n		found, err = r.exact(ctx)\n	}\n	r.res.Complete = true', f'{N}|{C}'),
 ('a row that the graph names is not judged', 'if err == nil && len(sel) < len(keys) {', 'if sel = tqAll(len(keys)); false {', f'{N}|{G}'),
 ('a node that is not selected is an answer', 'if heap.Push(&w.near, y); w.selected.has(x) {', 'if heap.Push(&w.near, y); true {', f'{N}|{C}'),
 ('a walk that ran out of links is believed', '	}\n	return false, nil\n}\n\n// =====', '	}\n	return len(w.best.l) > 0, nil\n}\n\n// =====', f'{N}|{G}'),
 ('the graph\'s own starts only', '			} else if ok {\n				seeds = append(seeds, x)\n			}', '			} else if ok && false {\n				seeds = append(seeds, x)\n			}', C),
 ('nobody goes through rows that are not selected', 'for len(lead) > 0 && got < few {', 'for false && len(lead) > 0 && got < few {', C),
 ('the list is not made longer', 'if st.Rounds > 1 && slices.Equal(top[:keep], last) {', 'if _ = last; true {', C),
 ('a walk has no budget', 'if st.Walked*nearNodePrice+st.Links*nearLinkPrice+w.g.read() >= w.budget {', 'if false {', G),
 ('the distances of the graph are the answer', '	for _, x := range l {\n		at, _ := slices.BinarySearch(keys, x.key)', '	for i, x := range l {\n		if x.d = found[i].d; true {\n			x.key = found[i].key\n		}\n		at, _ := slices.BinarySearch(keys, x.key)', f'{N}|{G}'),
 ('estimates are not read again', '				keep = min(len(top), 4*r.q.K)', '				keep = min(len(top), r.q.K)', 'TestDF250Estimates'),
 ('ties in descending keys', 'return cmp.Or(cmp.Compare(a.d, b.d), strings.Compare(a.key, b.key))', 'return cmp.Or(cmp.Compare(a.d, b.d), strings.Compare(b.key, a.key))', N),
 ('a row without a vector is at 0', '			if !ok {\n				without++\n				continue\n			}', '			if !ok {\n				without++\n			}', N),
 ('a vector of another length', '	if len(raw) != 4*len(q.v) {', '	if len(raw) < 4*len(q.v) {', X),
 ('numbers that are not finite', '		if y-y != 0 {\n			return 0, false, fmt.Errorf("number', '		if false {\n			return 0, false, fmt.Errorf("number', X),
 ('null in a vector is 0', '		if v == nil {\n			return nil, tqErr("the vector: null at %d", i)\n		}', '		if v == nil {\n			_, v = i, new(float32)\n		}', X),
 ('lanes of another order', 'return ((s[0] + s[4]) + (s[2] + s[6])) + ((s[1] + s[5]) + (s[3] + s[7]))\n}\n\n// distance is from', 'return s[0] + s[1] + s[2] + s[3] + s[4] + s[5] + s[6] + s[7]\n}\n\n// distance is from', 'TestDF250Distance'),
 ('another owner\'s index', 'for _, id := range []string{x.From.ID, x.Index, x.Graph} {', 'for _, id := range []string{x.From.ID} {', X),
 ('a graph without leave', '	if q.Approximate {\n		var why string', '	if true {\n		var why string', G),
 ('max_read on a walk', 'r.q.MaxRead > 0 && r.res.Stats.Judged > r.q.MaxRead {', 'false {', G),
 ('a link to nowhere', '		if int(x) >= w.size {', '		if false {', G),
 ('a batch keeps the fields of the one before', '	clear(b.have)\n}\n\n// tqAll', '}\n\n// tqAll', f'{N}|{Q}'),
 ('the row at a cut between parts is lost', '				x.lo = k\n			}\n		}', '				x.lo = k + string([]byte{0})\n			}\n		}', N),
 ('the last part of a range is left out', '				x.lo = k\n			}\n		}\n		out = append(out, x)\n', '				x.lo = k\n			}\n		}\n		if out == nil {\n			out = append(out, x)\n		}\n', N),
 ('what a worker keeps of the part before', '		got[w], p.ranges = nil, parts[i:i+1]', '		p.ranges = parts[i : i+1]', N),
 ('few selected rows are walked', ' || st.Matches <= int64(n)/nearSparse {', ' {', C),
 ('the price of rows is not asked', 'if w.budget <= nearExact*int64(list) || ', 'if ', C),
 ('starts at even steps', '		out = append(out, from+int(hi))', '		_ = hi; out = append(out, (from+to)/2)', 'TestDF250Estimates'),
 ('an index left open after an error is the head of another', '	fail := func(err error) (*tqPlan, *RecordsReader, func(), error) {\n		done()', '	fail := func(err error) (*tqPlan, *RecordsReader, func(), error) {\n		rd = nil\n		done()', f'{X}|{Q}'),
]
src = open(R + '/zeros3.go').read()
bad = [(n, src.count(a)) for n, a, _, _ in D if src.count(a) != 1]
if bad: sys.exit(f'not exactly once in the source: {bad}')
def one(i):
    name, a, b, tests = D[i]
    d = f'{W}/{i}'; os.makedirs(d, exist_ok=True)
    open(d + '/zeros3.go', 'w').write(src.replace(a, b)); json.dump({'Replace': {R + '/zeros3.go': d + '/zeros3.go'}}, open(d + '/o.json', 'w'))
    r = subprocess.run(['go', 'test', '-c', '-gcflags=-e -l -N', '-overlay', d + '/o.json', '-o', d + '/t', 'zeros3.go', *FILES], cwd=R, capture_output=True, text=True)
    if r.returncode: return i, 'does not compile: ' + (r.stderr + r.stdout)[:300]
    try: r = subprocess.run([d + '/t', '-test.run', f'^({tests})', '-test.timeout', '100s'], cwd=R, capture_output=True, text=True, timeout=120)
    except subprocess.TimeoutExpired: return i, 'caught\ttime'
    os.remove(d + '/t')
    if r.returncode == 0: return i, 'MISSED'
    l = [x.strip() for x in (r.stdout + r.stderr).split('\n') if '_test.go' in x or 'panic' in x]
    return i, 'caught\t' + (l[0][:170] if l else '?')
pick = [int(x) for x in os.environ.get('ONLY', '').split(',') if x] or range(len(D))
with cf.ThreadPoolExecutor(2) as ex:
    for i, x in ex.map(one, pick): print(i, D[i][0], x, sep='\t', flush=True)
