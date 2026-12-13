# MA2554 draft: extend first-read slots to sparse retained reuse

Run only after MA2552 native race tests and the LR748 retained-slot
profile. Keep the first-read ring but copy the few repeated results
into scheduler-owned entries when first consumed. Keep exactly the
declared remaining uses, then drop the entry. Retain the original
dense path for small plans and at more than one eighth of fresh reads
reused. Use native sparse replicas with exact proof and actual
late removal of a shared chunk, in serial and parallel. No new
read scheduling or retention policy.

Native: four focus groups and two race groups passed. The real 791-read plan reused seven reads and used one or six result slots at one or three workers. A shared chunk removed after planning produced the same four issues as stock at both worker counts; healthy proof matched with no issues. Dense reuse takes the original path. This is a bounded metadata change, not a measured speedup.
