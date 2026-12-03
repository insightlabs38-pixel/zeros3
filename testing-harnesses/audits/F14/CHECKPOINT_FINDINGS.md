# F14 checkpoint findings (published before the synthesis closes)

## F14-001 CRITICAL CONFIRMED (reproduced, real binary + signed HTTP): remote collect deletes the only body of a live pack whose local stub and sidecar are both gone

- Source: e8e86c5 (DF27 close); `remoteCollect`, `probeRemoteStub`, `remoteRetireStub` are byte-identical at research/next 57b83ea (DF28 active).
- Same invariant as F8-001 (collect deletes an object only when no live record can need it; ambiguous local state fails closed). The DF27 fix (F8-001 patch, applied verbatim) closes unreadable stubs, damaged stubs and stubs without a sidecar, but collect still derives liveness only from the files present in `tiers/cold/packs`. A pack that the store's records reference, with no stub and no sidecar on disk, is "not live and not retired", so its body is deleted once older than grace.
- Reproduction: `code/x3_collect_lost_stub.sh one|all` (uses F8's harness). Receipt: `raw/recheck/x3_collect_lost_stub_e8e86c5.txt`.
  - one: delete one stub + its sidecar. `verify` already reports FAILED (2 missing chunks). `remote collect -apply` deletes that pack's body. Restoring the cold files from a copy afterwards: k004 unreadable ("remote object is missing"), verify -deep FAILED.
  - all: empty `tiers/cold/packs` (TIER.json and packs/ remain, so the tier-root check passes). `verify` reports missing manifests; collect deletes all 6 bodies; after restoring the cold files 0 of 6 objects read.
- Before collect the data is unreadable but recoverable (restore the cold directory, or re-derive the stub from the body); after collect it is gone. The default 15 min grace only delays this (F8 showed the same at the default grace for F8-001).
- Proposed fix: collect refuses (nothing deleted) unless the store's own reachability check passes, i.e. every live manifest and chunk is locatable; or, more narrowly, every pack id referenced by the locator is present as a stub or a verified full pack. Patch: see patches/ when published.
- DF destination: DF28 (first batch after F14; blocks qualified use of `remote collect` together with F8-002).

## Rechecks (real binary at e8e86c5)
- F8-001: ALREADY_FIXED. eacces / magic / nosidecar all refuse, 6/6 bodies kept (`raw/recheck/x1_f8-001_e8e86c5.txt`).
- F8-002: still CONFIRMED in the engine; docs-only mitigation in DF27 (`raw/recheck/x2_f8-002_e8e86c5.txt`: k000, k001 lost after restore).
