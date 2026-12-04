# LR21 holdout freeze

Freeze the **overlap** patch from tested DF37 before inspecting any held-out tree, closures, or native outcomes. Compare stock vs overlap on the exact Redis public Git pin ff28c55fcc15a84016b2e5571713406d09b8fc01; select up to 24 equally spaced distinct first-parent trees from the last 130 commits using code/prepare.py, skip 0. Include direct SHA-256 as a no-owning-section control. An external Git fetch confirmed the pin only; no holdout fixtures or native results were generated before this checkpoint.

Development: on the 24 authentic ZeroS3 development revisions, overlap was byte-identical to stock for all ownership and retention measures. On seeded rotation after real GC, representation-reachable bytes fell 434,392→252,206 and stale target bytes fell 191,102→47,386, but whole-store allocation fell only 49,152 B. Balanced weighted stale rows regressed the steady case; force-full rollover raised the real survivor closure 1,121,232→1,254,733. Preserve these as rejected controls, not as new defaults.

Frozen gates from METHOD: exact output, full reach, ordinary prune/GC and restart (mandatory); at least 5% lower retained representation reachable bytes including its root metadata on the authentic last-one case; no more than 15% median paired put overhead; independently report actual total blocks and intermediate kept sets. If Redis never rolls over or never changes section choice, call it capacity evidence under the observed gate, not a general theorem. If bytes are identical, the broad storage claim fails even when synthetic churn wins. No format/durability changes or adjustments after holdout.

Patch SHA-256: 9c65d0097266408cd088028fc13dab86ce704195047ae1a477094ebc7c0426f2.
