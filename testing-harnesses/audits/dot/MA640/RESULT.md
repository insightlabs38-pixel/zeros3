# MA640: physical report snapshots scale with offload groups

At closed DF51 plus MA637, measured native offline signed loopback offload with non-bundled 8/24 cold packs and 96/768 tracked page files already resident in the local disk cache. Dry run touched no cache snapshot; actual 16 arms checked exact uploaded/readback SHA and equal bytes, preserved current logical objects, and charged actual physical disk consumption. The first loose fixture had no cold group and was rejected; exact rerun in the production layout is retained.

- Each actual offload made **one initial + one per-group** full physical usage scan; the 24-group/768-file arm visited 19,200 entries.
- With 96 files, scanning was 0.45–0.72% of timed offload across all arms. With 768 files, scanning was **5.85–7.74%**. Those are upper bounds before charging any final report, mandatory allocator proofs or remote work.
- No patch yet. The cache status snapshot mutates reconciliation bookkeeping even in an operation that otherwise uses streaming verified remote reads. Moving a snapshot might change concurrent capacity accounting or partial-return reports. [MA642](../MA642/PLAN.md) measures the same operation at larger actual cache populations before deciding whether a restricted optimization is worth its proof.
