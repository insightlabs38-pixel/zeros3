# DF194 state

- Status: ACTIVE. Contributor slot 3; DF195 integrates, qualifies and publishes.
- Owner token: df194-830e7610bedc. Lease expires 2026-12-25T20:21:13Z.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188-DF191 complete and integrated, all leases released; its authority gate had one known failure, TestDF152ArchivePlan, which its own pin has too), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF190: READY, released, integrated at the pin. No recovery needed.
- Scope: **pack references with an anchor page and units** (section 4b4). In a settled store 93% of the sampled reads meet records that are relative to their pack's reference, and a cold 4 KiB read of one decodes 150-470 KB of 64 KiB
  pages to rebuild 10-70 KB: 0.7 ms CPU against 0.05 (chunk lists), 2.2 against 0.45 (deltas). Page 0 becomes an anchor of what the others share; the others are 8 KiB units coded against it, each with a digest.
- Baseline: 64 KiB pages of the pin; controls: a larger page cache, a higher page floor, plain smaller pages. Invariant: every record still proves its SHA-256, every cached unit its own digest; old packs read as before.
- **Reserved: pack codec 16, store feature `packref3`.** No section, flag or command. Seam: `packRefs`, `choosePackReference`, `decodeRefRecord`; DF193: a form for records themselves does not meet this, one for reference pages would.
- Engine and tests are written (first complete candidate); next: held-out run by code/HOLDOUT.md, targeted regression, report.
- Screened and rejected: reordering the reference by common use (bisection): +7% bytes, more units a read; plain 8 and 16 KiB pages: +13% bytes.
