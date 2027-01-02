#!/usr/bin/env python3
"""An independent reading of RFC 6901, 6902, 7396 and 8785, and cases for the engine to agree with (DF270).

oracle.py cases N SEED     lines {"doc","patch"|"merge","want"}: want is the canonical result, or null if the patch has to fail
oracle.py suite FILE...    the same lines from files of json-patch-test-suite
oracle.py apply            lines {"doc","patch"} in, the canonical result out (or null)
With jsonpatch and rfc8785 installed (PyPI), cases are compared with them too where they claim the same rules.
"""
import json, random, sys
from decimal import Decimal, Context
CTX = Context(prec=4000)
class Bad(Exception): pass
class Num:  # a number by its exact decimal value
    def __init__(s, t): s.v = CTX.create_decimal(t)
def pairs(l):
    d = {}
    for k, v in l:
        if k in d: raise Bad('name twice')
        d[k] = v
    return d
def no(x): raise Bad(x)
def load(t): return json.loads(t, object_pairs_hook=pairs, parse_int=Num, parse_float=Num, parse_constant=no)
def number(v):
    if v == 0: return '0'
    sign, digits, exp = v.as_tuple()
    d = ''.join(map(str, digits)).lstrip('0'); k = len(d); d = d.rstrip('0'); exp += k - len(d); k = len(d); n = k + exp
    if k <= n <= 21: t = d + '0' * (n - k)
    elif 0 < n <= 21: t = d[:n] + '.' + d[n:]
    elif -6 < n <= 0: t = '0.' + '0' * -n + d
    else: t = d[0] + ('.' + d[1:] if k > 1 else '') + 'e' + ('+' if n > 0 else '') + str(n - 1)
    return ('-' if sign else '') + t
ESC = {'"': '\\"', '\\': '\\\\', '\b': '\\b', '\t': '\\t', '\n': '\\n', '\f': '\\f', '\r': '\\r'}
def text(s):
    s.encode('utf-8')
    return '"' + ''.join(ESC.get(c) or ('\\u%04x' % ord(c) if c < ' ' else c) for c in s) + '"'
def canon(v):
    if v is None: return 'null'
    if v is True: return 'true'
    if v is False: return 'false'
    if isinstance(v, Num): return number(v.v)
    if isinstance(v, str): return text(v)
    if isinstance(v, list): return '[' + ','.join(map(canon, v)) + ']'
    return '{' + ','.join(text(k) + ':' + canon(v[k]) for k in sorted(v, key=lambda k: k.encode('utf-16-be'))) + '}'
def steps(p):
    if p == '': return []
    if p[0] != '/': raise Bad('pointer')
    out = []
    for s in p[1:].split('/'):
        i, r = 0, ''
        while i < len(s):
            if s[i] == '~':
                if s[i+1:i+2] not in ('0', '1'): raise Bad('pointer')
                r += '~/'[int(s[i+1])]; i += 2
            else: r += s[i]; i += 1
        out.append(r)
    return out
def index(s, n):
    if not s.isascii() or not s.isdigit() or len(s) > 1 and s[0] == '0' or int(s) > n: raise Bad('index')
    return int(s)
def copy(v):
    if isinstance(v, list): return [copy(x) for x in v]
    if isinstance(v, dict): return {k: copy(x) for k, x in v.items()}
    return v
def at(doc, l):
    for s in l:
        if isinstance(doc, list): doc = doc[index(s, len(doc) - 1)] if doc else no('empty')
        elif isinstance(doc, dict):
            if s not in doc: raise Bad('member')
            doc = doc[s]
        else: raise Bad('scalar')
    return doc
def add(doc, l, v):
    if not l: return v
    p = at(doc, l[:-1])
    if isinstance(p, list): p.insert(len(p) if l[-1] == '-' else index(l[-1], len(p)), v)
    elif isinstance(p, dict): p[l[-1]] = v
    else: raise Bad('scalar')
    return doc
def remove(doc, l):
    if not l: raise Bad('root')
    at(doc, l); p = at(doc, l[:-1]); del p[int(l[-1]) if isinstance(p, list) else l[-1]]
    return doc
def need(o, k):
    if not isinstance(o.get(k), str): raise Bad(k)
    return o[k]
def apply(doc, patch):
    if not isinstance(patch, list): raise Bad('patch')
    for o in patch:
        if not isinstance(o, dict): raise Bad('operation')
        op, l = need(o, 'op'), steps(need(o, 'path'))
        if op in ('add', 'replace', 'test') and 'value' not in o: raise Bad('value')
        if op == 'add': doc = add(doc, l, copy(o['value']))
        elif op == 'remove': doc = remove(doc, l)
        elif op == 'replace':
            at(doc, l)
            if not l: doc = copy(o['value'])
            else:
                p = at(doc, l[:-1]); p[int(l[-1]) if isinstance(p, list) else l[-1]] = copy(o['value'])
        elif op == 'test':
            if canon(at(doc, l)) != canon(o['value']): raise Bad('test')
        elif op in ('move', 'copy'):
            f = steps(need(o, 'from')); v = at(doc, f)
            if op == 'copy': doc = add(doc, l, copy(v))
            elif f != l:
                if l[:len(f)] == f: raise Bad('into itself')
                doc = add(remove(doc, f), l, v)
        else: raise Bad('op')
    return doc
def merge(t, p):  # RFC 7396, section 2
    if not isinstance(p, dict): return p
    t = dict(t) if isinstance(t, dict) else {}
    for k, v in p.items():
        if v is None: t.pop(k, None)
        else: t[k] = merge(t.get(k), v)
    return t
def result(doc, patch, how=apply):
    try: return canon(how(copy(doc), patch))
    except Bad: return None
NAMES = ['', 'a', 'b', 'a/b', 'm~n', '~1', 'é', '\U0001F600', '\uffee', 'x"y', '0', '1', '-', 'k' * 70, 'k' * 71, 'line\n']
def gen(r, d, big):
    k = r.random()
    if d and k < .35: return {(r.choice(NAMES) if r.random() < .5 else 'm%d' % r.randrange(40)): gen(r, d - 1, big) for _ in range(r.randrange(big))}
    if d and k < .7: return [gen(r, d - 1, big) for _ in range(r.randrange(big))]
    return r.choice([None, True, False, Num(r.choice(['0', '-0', '1', '1.0', '10e-1', '-1.50', '1e21', '1E22', '1e-7', '0.000001', '123456789012345678901234567890', '0.1', '5e-324', '1.7976931348623157e308', str(r.randrange(10**6))])),
                     '', 'text', 'é\u0001"\\/', '\U0001F600' * r.randrange(5), 'long ' * r.randrange(300)])
def paths(v, l=()):
    yield l
    for k, x in (v.items() if isinstance(v, dict) else enumerate(v) if isinstance(v, list) else ()): yield from paths(x, l + (str(k),))
def ptr(l): return ''.join('/' + s.replace('~', '~0').replace('/', '~1') for s in l)
def loose(v, r):  # other bytes that mean the same
    sp = lambda: r.choice(['', '', ' ', '\n\t'])
    if isinstance(v, Num): return r.choice([number(v.v), str(v.v)])
    if isinstance(v, str):
        return '"' + ''.join('\\u%04x' % ord(c) if ord(c) < 0xffff and r.random() < .1 else text(c)[1:-1] for c in v) + '"'
    if isinstance(v, list): return '[' + sp() + (sp() + ',' + sp()).join(loose(x, r) for x in v) + sp() + ']'
    if isinstance(v, dict):
        l = list(v.items()); r.shuffle(l)
        return '{' + sp() + (sp() + ',' + sp()).join(loose(k, r) + sp() + ':' + sp() + loose(x, r) for k, x in l) + sp() + '}'
    return canon(v)
def cases(n, seed):
    r = random.Random(seed)
    try: import jsonpatch, rfc8785
    except ImportError: jsonpatch = None
    checked = 0
    for i in range(n):
        doc = gen(r, *r.choice([(1, 25), (2, 12), (3, 8), (5, 4)]))
        if r.random() < .2:
            p = gen(r, 3, 6); want = result(doc, p, merge)
            print(json.dumps({'doc': loose(doc, r), 'merge': loose(p, r), 'want': want})); continue
        cur, patch = copy(doc), []
        for _ in range(r.randrange(1, 9)):
            l = list(r.choice(list(paths(cur)) or [()]))
            op = r.choice(['add', 'add', 'remove', 'replace', 'move', 'copy', 'test'])
            if op in ('add', 'move', 'copy') and r.random() < .8:
                t = at(cur, l)
                l += [r.choice(['-', str(r.randrange(len(t) + 1))])] if isinstance(t, list) else [r.choice(NAMES)] if isinstance(t, dict) else []
            if r.random() < .03: l += [r.choice(['x', '01', '-', '99', '+1'])]
            o = {'op': op, 'path': ptr(l)}
            if op in ('add', 'replace'): o['value'] = gen(r, 2, 4)
            if op == 'test':
                try: o['value'] = copy(at(cur, l)) if r.random() < .97 else gen(r, 1, 3)
                except Bad: o['value'] = None
            if op in ('move', 'copy'): o['from'] = ptr(r.choice(list(paths(cur))))
            if r.random() < .01: o.pop(r.choice(list(o)))
            try: nxt = apply(copy(cur), [o])
            except Bad:
                if r.random() < .9: continue  # most patches are to work
                patch.append(o); break
            if len(canon(nxt)) > 50000: break
            cur = nxt; patch.append(o)
        want = result(doc, patch)
        print(json.dumps({'doc': loose(doc, r), 'patch': loose(patch, r), 'want': want}))
        if jsonpatch and want is not None and not any(o['path'] == '' or o.get('from') == '' for o in patch):
            try: got = jsonpatch.apply_patch(json.loads(canon(doc)), json.loads(canon(patch)))
            except (jsonpatch.JsonPatchException, jsonpatch.JsonPointerException) as e: sys.exit('jsonpatch refuses %s on %s: %s' % (canon(patch), canon(doc), e))
            try: exact = rfc8785.dumps(got).decode()
            except Exception: continue  # a number that is no double
            if exact != canon(load(json.dumps(got))) or json.loads(want) != got: sys.exit('jsonpatch differs: ' + canon(patch))
            checked += 1
    print('%d cases, %d equal to jsonpatch and rfc8785 as well' % (n, checked), file=sys.stderr)
def suite(files):
    n = 0
    for f in files:
        for c in json.load(open(f), object_pairs_hook=lambda l: l and dict(l) or {}):
            if c.get('disabled') or 'patch' not in c: continue
            want = canon(load(json.dumps(c['expected']))) if 'expected' in c else None if 'error' in c else canon(load(json.dumps(c['doc'])))
            mine = result(load(json.dumps(c['doc'])), load(json.dumps(c['patch'])))
            if mine != want: print('the oracle itself differs from the suite:', c, file=sys.stderr)
            print(json.dumps({'doc': json.dumps(c['doc']), 'patch': json.dumps(c['patch']), 'want': want, 'note': c.get('comment', c.get('error', ''))})); n += 1
    print('%d cases of the suite' % n, file=sys.stderr)
if __name__ == '__main__':
    sys.setrecursionlimit(20000)
    if sys.argv[1] == 'cases': cases(int(sys.argv[2]), int(sys.argv[3]))
    elif sys.argv[1] == 'suite': suite(sys.argv[2:])
    else:
        for line in sys.stdin:
            c = json.loads(line); print(json.dumps(result(load(c['doc']), load(c['patch']))))
