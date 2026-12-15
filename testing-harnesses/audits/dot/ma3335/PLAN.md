# MA3335: Check the loose-packing wake on the read-only DF103 owner

In DF101's loose-packing loop, the last qualifying but not-yet-due
prefix replaces the earliest unpaid prefix's deadline unconditionally.
A later, younger cohort can therefore postpone the reported one-shot
wake even when an older sub-batch would pay earlier. A recurring pass,
a new wake or unrelated work can mask the effect. This does not skip
eligible chunks when a pass runs, and affects no durability rule.

Use real files, identical digest order, physical allocation, controlled
age and clock. Compare stock versus the earliest-prefix rule, then force
a pass just after the earlier time and verify exactly eight old objects
can be packed and dropped, with exact readback. No default before the
ordinary/race and real wake-policy outputs are checked.

Separately, maintWakeAt updates the previous idle snapshot, while
maintainPass later publishes a new snapshot containing only the
temporary-file deadline. Measure reported and saved deadlines as
independent facts. Preserve their minimum on the new idle snapshot
only in an independent lab arm. The normal 24-hour recheck caps
quiet skipping; a 90-hour reported difference is not a 90-hour SlO claim.
