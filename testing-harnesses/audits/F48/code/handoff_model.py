#!/usr/bin/env python3
"""F48 bounded handoff model (a design check, not a proof and not the engine): every interleaving of a few
per-actor event chains, under three contracts, scored by an oracle that knows nothing of the protocol rules:
  lost  = a write acknowledged by the source that no live writer's state contains
  dual  = two stores accept writes for the namespace (split brain) at the end
Actors: client C writes w1 before the move and w2 at some point (to whatever it still points at: the source);
operator O1 moves the store to D1; operator O2 independently moves it to D2 (a mistaken second move); the source
process may restart (R). Contracts:
  incumbent  stop S, cp -a to D, start D; a restarted S accepts writes again
  handoff    seal (capture + fence, atomic under the store lock), adopt = copy, claim at S, rename
  handoff-u  as handoff, but O2 adopts with -source-unavailable (no claim)
usage: handoff_model.py"""
import itertools

def linear_extensions(chains):
    """Yield every interleaving that keeps each chain's order."""
    idx = [0] * len(chains)
    total = sum(map(len, chains))
    out = []
    def rec():
        if len(out) == total:
            yield list(out)
            return
        for i, c in enumerate(chains):
            if idx[i] < len(c):
                out.append(c[idx[i]]); idx[i] += 1
                yield from rec()
                idx[i] -= 1; out.pop()
    yield from rec()

def run(contract, order):
    src = {'state': set(), 'up': True, 'fenced': False, 'claim': None}
    dests = {}            # name -> {'state': set, 'live': bool}
    acked = set()
    image = None
    staged = {}
    for ev in order:
        kind, who = ev
        if kind == 'w':
            if src['up'] and not src['fenced']:
                src['state'].add(who); acked.add(who)
        elif kind == 'stop':          # O stops S (incumbent) / seals it (handoff)
            src['up'] = False
            if contract != 'incumbent':
                image = set(src['state']); src['fenced'] = True; src['up'] = True  # served read-only
        elif kind == 'restart':
            src['up'] = True
        elif kind == 'copy':
            staged[who] = set(image) if contract != 'incumbent' else set(src['state'])
        elif kind == 'claim':
            if contract == 'incumbent' or (contract == 'handoff-u' and who == 'D2'):
                continue
            if src['claim'] in (None, who):
                src['claim'] = who
            else:
                staged.pop(who, None)       # refused: nothing published
        elif kind == 'start':            # rename into place / start serving
            if who in staged:
                dests[who] = {'state': staged.pop(who), 'live': True}
        elif kind == 'dw':               # the new writer accepts a write
            if who in dests:
                dests[who]['state'].add('x' + who)
    writers = [n for n, d in dests.items() if d['live']]
    if src['up'] and not src['fenced'] and ('restart', 'S') in order:
        writers.append('S')
    # oracle: the designated successor is D1; an acknowledged write it lacks is lost to it
    lost = 'D1' in dests and any(w not in dests['D1']['state'] for w in acked)
    dual = len(writers) > 1
    return lost, dual

def count(contract, chains, keep):
    n = lost = dual = 0
    for order in linear_extensions(chains):
        if not keep(order):
            continue
        n += 1
        l, d = run(contract, order)
        lost += l; dual += d
    return n, lost, dual

def main():
    client = [('w', 'w1'), ('w', 'w2')]
    op1 = [('stop', 'S'), ('copy', 'D1'), ('claim', 'D1'), ('start', 'D1'), ('dw', 'D1')]
    op2 = [('copy', 'D2'), ('claim', 'D2'), ('start', 'D2')]
    before = lambda a, b: lambda o: a not in o or b not in o or o.index(a) < o.index(b)
    after_stop = lambda o: before(('stop', 'S'), ('copy', 'D2'))(o) and before(('stop', 'S'), ('restart', 'S'))(o)
    print('scenario                         contract    orders  lost-to-D1  split-brain')
    for label, chains in (('one move, no restart', [client, op1]),
                          ('one move, source restarts', [client, op1, [('restart', 'S')]]),
                          ('two moves, no restart', [client, op1, op2]),
                          ('two moves, source restarts', [client, op1, op2, [('restart', 'S')]])):
        for contract in ('incumbent', 'handoff', 'handoff-u'):
            if contract == 'handoff-u' and 'two' not in label:
                continue
            n, l, d = count(contract, chains, after_stop)
            print(f'{label:32} {contract:10} {n:7} {l:11} {d:12}')

main()
