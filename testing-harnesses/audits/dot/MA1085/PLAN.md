# MA1085: qualify portable typed Parquet replay portfolio (staged)

Port MA863 typed range/leaf expansion atop clean MA1081 from integrated DF65/66. Apply prior functional hunks with zero fuzz, regenerate only the engine source stamp, and independently verify recipes, ordered leaves, fetch stats, signed whole/range reads after reclaim/reopen, and race. Benchmark old serialized versus typed range adapters on the same bulk-read baseline with same-file A/A, cumulative process CPU and allocation. No claim before runner receipts.
