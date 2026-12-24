# DF166 lab plan (fixed before the held-out history was run)

- Arms: `pin` (0ab0dc7f), `cand` (this branch), `skip` (cand that never cleans an object any backup names).
- Work: this repository's first-parent commits as object versions (DF118 gen_hist.py), keep-last-3, everything cold and
  offloaded, one commit per 3 virtual days, then 20 idle steps. dev = pin~660..pin~600; **held-out = pin~460..pin~400**.
  `synth`: generated, shared halves, skewed overwrites and deletes. `still`: generated, never changed (nothing to reclaim).
- Backups: none; roll4 (weekly, newest 4 kept, older released); all (weekly, none released); unmanaged (no owner, no backup).
- Counted at the loopback endpoint: requests, bytes, byte-days of every object under the prefix (backup-only ones included),
  and byte-days billed with a 90-day minimum. Modeled: those times list prices (sum.py). No provider, no bill.
- Exactness: every current body read back; every registered backup restored as a reader and verified deep.
- Expected: roll4 and all: cand's bucket byte-days at most pin's; none: equal within bundling noise; unmanaged: fewer bytes;
  still: the same bytes; skip worse than cand only where objects outlive the retention.
