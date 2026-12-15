# MA3812: fast wide executable path and guarded trailing checks
MA3786's shortened decode ran faster for early short clips but the
prototype slowed untouched wide PE restores. Keep the full original
restore loop and row step unchanged. Use a separate small-clip helper
only when the last native read window actually has at least 1 KiB of
unreturned suffix. For that helper validate all fetched geometry, but
pass a no-op cell callback for the irrelevant rows.
Test actual Go ELF/PE, including single-checkpoint Windows .pdata
instead of dropping it, at early/late/whole windows. Keep correctness
and price separate; candidate conditions must exercise both branches.
