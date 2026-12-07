"""Finite ordering/provenance falsification, not a model of real cache coherence.

After namespace snapshot, each row has an immutable (key,digest). The symbolic
verifier response is already authoritative: a cache entry accepted by the
incumbent may produce one, or the store scheduler may read physical bytes.
The proposed projector changes neither origin nor policy for this response.
"""
from collections import Counter
from itertools import product, permutations

# (logical manifest identity, timestamp of currently live version, verified
# prior timestamp or unavailable). Namespace identity is frozen in every case.
states = (
    ("a", 110, 110),   # same currently live version
    ("a", 221, 110),   # concurrent replacement of key, prior immutable row remains
    ("a", None, 110),  # concurrent deletion, prior verified row remains
    ("a", 110, None),  # cold manifest unavailable
    ("a", 221, None),  # cold old manifest unavailable after replacement
)

def incumbent(rows):
    out = []
    for i, (_, _, verified) in enumerate(rows):
        if verified is None:
            return "error", i
        out.append(verified)
    return "ok", tuple(out)

def projected(rows, order):
    stamps = [None] * len(rows)
    for i in order:
        stamps[i] = rows[i][2]
    if None in stamps:
        return "error", stamps.index(None)
    return "ok", tuple(stamps)

def from_current_key(rows):
    return "ok", tuple(r[1] for r in rows)

def streamed(rows, order):
    writer_committed = order and rows[order[0]][2] is not None
    ans = projected(rows, order)
    if writer_committed and ans[0] == "error":
        return "partial-200", ans[1]
    return ans

def first_completion_error(rows, order):
    for i in order:
        if rows[i][2] is None:
            return "error", i
    return projected(rows, order)

print("span_rows\tpermuted_cases\tprojected_mismatch\tlive_key_mismatch\tstream_mismatch\tcompletion_order_mismatch")
for n in range(1, 6):
    tally = Counter()
    for rows in product(states, repeat=n):
        for order in permutations(range(n)):
            want = incumbent(rows)
            tally["cases"] += 1
            tally["projection"] += projected(rows, order) != want
            tally["key_now"] += from_current_key(rows) != want
            tally["prefix"] += streamed(rows, order) != want
            tally["completion_order"] += first_completion_error(rows, order) != want
    print(n, tally["cases"], tally["projection"], tally["key_now"], tally["prefix"], tally["completion_order"], sep="\t")
    assert not tally["projection"]
