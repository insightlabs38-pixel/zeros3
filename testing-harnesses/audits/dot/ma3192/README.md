# MA3192 · Guarded repeat opens share only freshly proved indexes

Standalone patch for the exact DF95/96 owner `e2a62797`, source
`f116e8fe`; candidate `001a2e3a71c33aaff5bbaecae794394cd9084089`.
Use it independently, not by stacking it over MA3186 or MA3187's
generated producer stamp.

A repeat open can share immutable index arrays from a live token
in the same table only for a paged snapshot of >=1,024 rows whose
proof contains 1–4,096 pages. It rereads and hashes the exact
descriptor and every page; changing a proof, a missing page or a
different file falls back to the original full decoder. Each lease
still pays the old charge, gets its own token and expires separately.
Small and legacy opens and disk/wire formats are unchanged. The
4,096 limit caps per-index digest *payload* at 128 KiB, not RSS.
There is no cross-snapshot cache and no saved success verdict.

MA3188 and MA3189 established the allocation case: about 75% less
held Go heap and 65–71% less allocated across repeated opens on
three namespaces after compact index changes. This standalone
qualification is not a new benchmark or a point lookup claim.

13 ordinary and 13 race top-level groups passed, including three
concurrent reproofs, 48 exact signed replies per lane, old-server
behavior, missing-page refusal, separate expiry and close,
different IDs, and the fifth-session cap. Portable golden bytes
and both Linux builds passed. Exact forward and inverse patches
were verified; no other branch or default was modified.
