# MA3716: one-pass dense receipts under constrained page cache

MA3688/MA3704 exact capacity reservation reduced dense
allocation but reread almost every checked page under
0–1 MiB page cache. Try a one-pass segmented plan result:
keep existing projection and row validation, retain output
in bounded chunks after 512 selected versions, then flatten
exact once. Compare 1,024/4,096-row chunks, two existing
streaming controls and the exact two-pass reserve. No
changes to apply, replay, durability or output format.

Use the prior immutable 65,536-row seed and exact sibling.
Verify the same ordered plan and journal. Record checked
page calls, elapsed and Go allocation, and optional live
checkpoint residency after an eviction hint before using
process read_bytes as possible device evidence. A hint
alone and standalone positive controls cannot classify the
engine read as cold.
