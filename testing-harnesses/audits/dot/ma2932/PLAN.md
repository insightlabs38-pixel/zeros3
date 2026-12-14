# MA2932 · Test a zero-current-frame fast path after complete victim scan

LR823 found that offset projections can save point tests but cost a
full visibility walk, a bad trade for many unrelated winners.
Sealed groups already track exact deciding-frame bytes, including
tombs. Test the narrow alternative: after the ordinary full
validating scan, if the same sealed group is still indexed under the
existing maintenance ownership and live bytes are zero, skip
unused record/tomb decisions. Preserve checksums, damage handling,
outside-history cleanup, file order, sync and write locks.

Compare exact MA2923 against the experimental arm on real repeated
ext4 generations, with a genuinely retired subset, 7 paired restores,
unchanged physical trees and reports, and exact signed survivors.
Keep point checks for every nonzero-live victim and do not claim
physical read savings. Qualify cross-process/reclaim assumptions
before any clean production selection.
