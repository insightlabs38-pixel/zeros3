#!/usr/bin/env python3
"""Exhaustive ordering model for replacing local immutable metadata packs.

This is a write-back/rename abstraction for reasoning about crash fences.
It is not a kernel crash test or a pageable storage implementation.
"""
from collections import deque
from itertools import product

events = (
    "replace_closed", "new_file_sync", "new_pack_rename", "new_pack_dir_sync",
    "verify_complete", "write_catalog", "catalog_file_sync", "catalog_rename",
    "catalog_dir_sync", "lease_drain", "unlink_old", "old_dir_sync",
)
n = {k: 1 << i for i, k in enumerate(events)}

BASE = {
    "replace_closed": (),
    "new_file_sync": ("replace_closed",),
    "new_pack_rename": ("replace_closed",),
    "new_pack_dir_sync": ("new_pack_rename",),
    "verify_complete": ("new_pack_rename",),
    "write_catalog": ("verify_complete",),
    "catalog_file_sync": ("write_catalog",),
    "catalog_rename": ("write_catalog", "catalog_file_sync", "new_file_sync", "new_pack_dir_sync"),
    "catalog_dir_sync": ("catalog_rename",),
    "lease_drain": ("catalog_rename",),
    "unlink_old": ("catalog_dir_sync", "lease_drain"),
    "old_dir_sync": ("unlink_old",),
}

def masks(deps):
    return {k: sum(n[x] for x in xs) for k, xs in deps.items()}

def reads_possible(s, bad_replacement):
    has = lambda k: bool(s & n[k])
    # An old open reader may resolve a second child via its old captured root.
    if has("unlink_old") and not has("lease_drain"):
        return ("old reader lost its original generation",)
    if has("catalog_rename") and (not has("new_pack_rename") or bad_replacement):
        return ("live reader exposed to unavailable replacement",)
    return ()

def crash_outcomes(s, bad_replacement):
    has = lambda k: bool(s & n[k])
    # A rename without a directory fence may or may not survive. Catalog
    # rename is atomic in this model: generation is old or new, never mixed.
    loc = ((True,) if has("new_pack_dir_sync") else (False, True)) if has("new_pack_rename") else (False,)
    cat = ((True,) if has("catalog_dir_sync") else (False, True)) if has("catalog_rename") else (False,)
    old = ((False,) if has("old_dir_sync") else (False, True)) if has("unlink_old") else (True,)
    data = ((True,) if has("new_file_sync") else (False, True)) if has("replace_closed") else (False,)
    cat_data = ((True,) if has("catalog_file_sync") else (False, True)) if has("write_catalog") else (False,)
    for new_named, new_catalog, old_exists, new_bytes, cat_bytes in product(loc, cat, old, data, cat_data):
        # No optimistic fallback after a new catalog is durable: old packs
        # can be a retirement candidate only once the new generation is ready.
        if new_catalog and (not cat_bytes or not new_named or not new_bytes or bad_replacement):
            yield "crash exposes bad or missing replacement", (new_named, new_catalog, old_exists, new_bytes, cat_bytes)
        elif not new_catalog and not old_exists:
            yield "crash exposes old catalog with retired pack", (new_named, new_catalog, old_exists, new_bytes, cat_bytes)
        else:
            yield None, None

def run(deps, *, bad_replacement=False, bypass_verification=False):
    d = masks(deps)
    queued = deque([(0, ())])
    seen = {0}
    counts = {"prefixes": 0, "crash_outcomes": 0}
    witnesses = {}
    while queued:
        s, trace = queued.popleft()
        counts["prefixes"] += 1
        for error in reads_possible(s, bad_replacement):
            witnesses.setdefault(error, (trace, None))
        for error, receipt in crash_outcomes(s, bad_replacement):
            counts["crash_outcomes"] += 1
            if error is not None:
                witnesses.setdefault(error, (trace, receipt))
        for k in events:
            if k == "verify_complete" and bad_replacement and not bypass_verification:
                continue
            if s & n[k] or s & d[k] != d[k]:
                continue
            u = s | n[k]
            if u not in seen:
                seen.add(u)
                queued.append((u, trace+(k,)))
    return counts, witnesses

def drop(deps, where, event):
    return {k: tuple(y for y in xs if k != where or y != event) for k,xs in deps.items()}

cases = (
 ("guarded", BASE, {}),
 ("replacement_failed_full_proof", BASE, {"bad_replacement":True}),
 ("missing_pack_file_fence", drop(BASE,"catalog_rename","new_file_sync"), {}),
 ("missing_pack_dir_fence", drop(BASE,"catalog_rename","new_pack_dir_sync"), {}),
 ("missing_catalog_file_fence", drop(BASE,"catalog_rename","catalog_file_sync"), {}),
 ("premature_retirement", drop(BASE,"unlink_old","catalog_dir_sync"), {}),
 ("early_retirement_during_read", drop(BASE,"unlink_old","lease_drain"), {}),
 ("bad_pack_no_full_verification", BASE, {"bad_replacement":True,"bypass_verification":True}),
)

if __name__ == '__main__':
    for name,deps,kw in cases:
        counts, failure=run(deps,**kw)
        assert bool(failure) == (name not in ("guarded","replacement_failed_full_proof")), (name,failure)
        print(name,counts,"distinct_failures",len(failure))
        for err,(trace,receipt) in sorted(failure.items()):
            print("  ",err, "prefix",','.join(trace), "receipt",receipt)
