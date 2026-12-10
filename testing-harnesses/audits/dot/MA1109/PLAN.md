# MA1109: does wrapper charge, not capacity, keep the wide wrappers out? (staged)

Use MA1107's exact projected serving experiment at the identical 2 MiB shared budget. Compare stock generic charge with a conservative explicit capacity-derived charge for Parquet wrappers only; unrelated formats keep stock. Count separate wrapper and typed hits, verify actual retained charges and signed reads under race, and cross-check against LR418's live-heap survey. No broad cache-accounting or default change.
