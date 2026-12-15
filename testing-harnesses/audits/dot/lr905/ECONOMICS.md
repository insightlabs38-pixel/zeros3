# LR905: Attribute sealed transaction-unit bytes

All four [native receipts](README.md) fit the same accounting
identity: measured sealed unit-record bytes = duplicated frame
payload + 181 bytes per unit. In these fixtures every predecessor
was 32 bytes. The unit envelope plus predecessor was 113 bytes;
the observed record header and index entry added 68. The identical
160 roots generated 16,800 frame bytes in both serial and grouped
lanes. Grouping changed unit count, not that payload.

Serial left 45,760 B of attributable payload and framing after
seal (9.01% of allocated regular-file bytes in this fixture).
Grouped ordinary and race left 26,031 B and 23,135 B (5.34% and
4.79%). The grouping difference was an observed scheduler effect,
not a fixed throughput ratio. All units were then ineligible for
redo yet physically present; all pre-seal modeled suffix losses
were recovered byte-identically.

This is a sealed-state upper bound on directly attributable
regular-file bytes, not space automatically freed by deleting that
many logical bytes. Ext4 allocation, shared pack framing and live
records carried into a rewrite determine net reclaim and write
amplification. The default 50%-live reclaim condition is not
itself a prediction: recompression and consolidation can independently
select packs. Leave the normal lifecycle experiment to DF101;
no policy change or retirement rule follows from this baseline.
