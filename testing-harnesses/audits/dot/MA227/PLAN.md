# MA227 active: native paged portable proof under actual GC

Base: selected MA226 88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0.
Follow [LR147](../LR147/README.md) without changing SHA, CRC, JSON or
the output format. Check page eligibility before proof generation, so
an unrepresentable page record emits the original flat bytes with one
encode, not an extra digest round. Existing imported frames are unchanged.

Native initial comparison: 120 durably published snapshot cases;
all physical frames and an independent full-SHA portable reconstruction
match. Unshared and reused 8,192-row page writes, warm 65,536 rows,
long header fallback, flat-tail fallback and time encoding error.
Large warm forced-GC pool-cold heap is 127.28 to 110.58 MB; wall 1.115×
against 1.027× A/A in the initial five blocks. This is not enough to
select. Compare actual production GC/encoder-pool dynamics, including
default-GC continuous warm snapshots. Record counterexamples and keep
preview unless the tradeoff is defensible.
